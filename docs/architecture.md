# Architecture

Instant Event lets organizations in Tunisia publish event websites from templates and manage
registrations, tickets and check-in. This document records the structure of the system and the
decisions behind it. The data model is in [database.md](database.md) and the HTTP rules are in
[api-conventions.md](api-conventions.md).

## Scope of version 1

| Phase | Content | Version 1 |
|---|---|---|
| 1 | Foundation: auth, users, organizations, roles, infrastructure | **Implemented** |
| 2 | Events, lifecycle, slugs, public URLs | **Implemented** |
| 3 | Template engine | **Implemented** |
| 4 | Free reservations | **Implemented** |
| 5 | Check-in, notifications, exports, statistics | **Implemented** |
| 6 | **Paid reservations** | **No, moved to the next version** |
| 7 | SaaS subscriptions, platform administration | **Implemented**, see the note below |
| 8 | Production readiness: monitoring, backups, deployment, security review | **Implemented**, see [production.md](production.md) |

Moving Phase 6 out has two consequences:

- Ticket types are free only in version 1. The constraint `ticket_types_free_only` enforces a price of 0 in
  the database, and the next version lifts it in a migration.
- **Decided:** in version 1 a Super Admin activates subscriptions by hand, for example after a bank
  transfer. Online subscription payment arrives together with Phase 6.

## Overview

```mermaid
flowchart LR
    B[Browser] -->|HTML| W[Next.js]
    B -->|/api/v1/*| W
    W -->|proxied to| A[Go API]
    A --> P[(PostgreSQL)]
    A --> R[(Redis)]
    A --> S[(S3 storage)]
    A -->|enqueue| R
    R -->|consume| K[Go worker]
    K --> P
    K -->|SMTP| M[Mail server]
```

The backend is a **modular monolith**: one Go module and one database, built into three small
binaries.

| Binary | Role |
|---|---|
| `cmd/api` | Serves the REST API |
| `cmd/worker` | Runs Asynq jobs: emails, notifications of bookings, reminders, the daily purge of expired data and unused images, completion of ended events |
| `cmd/cli` | Runs migrations, creates Super Admins, copies the stored files for backups |

The browser only talks to one origin. Next.js forwards `/api/*` to the Go API, so the session cookie
is first-party and CORS is not needed. In production, Caddy sends `/api/*` directly to Go. How that runs is in
[production.md](production.md).

## Folder structure

```
backend/
  cmd/{api,worker,cli}/       entry points
  internal/
    app/                      wiring: builds modules and the router
    platform/                 technical code with no business rules
      config database httpx i18n identity images logging mailer metrics ratelimit security storage xlsx
    modules/                  business modules
      auth users organizations members rbac audit notifications admin events files templates website tickets bookings checkin reports
                              subscriptions settings
    testutil/                 throwaway databases and fakes for tests
  migrations/                 SQL migrations, embedded in the binaries
  docs/                       generated OpenAPI document
frontend/
  src/app/                    routes only
  src/features/               auth, organizations, members, account, events, bookings, checkin, reports, subscriptions,
                              design (editor), site (public pages), admin
  src/components/ui/          reusable UI components
  src/components/layout/      application shell
  src/lib/                    API client, formatting, helpers
  src/i18n/  messages/        locale handling and en, fr, ar translations
  e2e/                        Playwright tests
docs/                         this documentation
deploy/                       Caddy, Prometheus and its alerts
scripts/                      secrets, production commands, backup and restore
.github/workflows/            the checks that run on every pull request
```

`payments` comes next to these modules with Phase 6.

### Inside a module

| File | Responsibility |
|---|---|
| `handler.go` | HTTP only: decode, call one service method, encode |
| `service.go` | Business rules and transactions |
| `repository.go` | SQL through GORM |
| `model.go` | Database models |
| `dto.go` | Request and response types, with validation tags |

A module never queries another module's tables to change them. It calls the other module's service or
repository. When two modules need each other, the consumer declares a small interface and
`internal/app` connects them. For example, `organizations` declares `Memberships`, and `members`
implements it.

Transactions travel in `context.Context`. A service calls `tx.WithinTx(ctx, fn)` and every repository
called inside `fn` joins that transaction, including the audit log.

## Authentication

**Decision: opaque server-side sessions in a cookie, not JWT.**

- The cookie holds 256 random bits. PostgreSQL stores only their SHA-256 hash, so a database leak
  does not expose usable sessions.
- Logout, password change, password reset and account suspension take effect on the next request. A
  JWT would stay valid until it expires, or need a denylist that amounts to a session store.
- The cookie is `HttpOnly`, `SameSite=Lax` and, over HTTPS, `Secure` with the `__Host-` prefix.
- A session ends after 7 days without activity, and after 30 days in all cases. Both are configurable.

Other rules:

- **Passwords** are hashed with Argon2id. The minimum length is 10 characters.
- **Email verification** is required before the first login.
- **Account discovery:** registration, resend and forgotten password give the same answer whether or
  not the address exists. Login runs a hash comparison even for unknown addresses.
- **One-time tokens** (verification, reset, invitation) are stored hashed, expire, and are consumed
  atomically.
- **CSRF:** state-changing requests from another origin are rejected with Go's
  `http.CrossOriginProtection`, on top of `SameSite=Lax`.
- **Rate limits** are kept in Redis. If Redis is down, authentication endpoints refuse requests, while
  the general limit lets them through.

### Protection of pages and addresses

- **Content Security Policy.** `proxy.ts` gives every page a new random nonce, and the browser only runs scripts that
  carry it. Text that somebody manages to inject cannot run. Inline styles stay allowed, because the colors of
  event pages use them. Answers of the API allow nothing at all.
- **An edge proxy must set `X-Forwarded-For`** and be the only public entry point. Next.js forwards the header it
  receives, so if it were exposed directly, a client could invent an address and escape the limits per IP. The
  Caddyfile does this, and it was tested.
- `TRUSTED_PROXIES` must list only the addresses of your own proxies.

## Authorization

Access is decided per organization, in this order, on every request:

1. The session identifies the user.
2. The organization ID in the URL is only a claim. The API looks up the user's membership for it.
   Without a membership the answer is `404`, so IDs cannot be probed.
3. The role of that membership gives a set of permissions, and the route requires one of them.
   A missing permission gives `403`.
4. Repositories also filter by organization ID, so an ID from another tenant finds nothing.

Suspended organizations become read-only.

Handlers check **permissions**, never role names. The mapping lives in the database:

| Permission | Organization Admin | Event Manager | Event Staff |
|---|---|---|---|
| `organization.view` | ✓ | ✓ | ✓ |
| `organization.update` | ✓ | | |
| `members.view` | ✓ | ✓ | |
| `members.manage` | ✓ | | |
| `events.view` | ✓ | ✓ | ✓ |
| `events.all` (events that are not assigned) | ✓ | | |
| `events.create`, `events.update`, `events.publish`, `events.delete` | ✓ | ✓ | |
| `events.slug`, `events.assign` | ✓ | | |
| `tickets.manage`, `bookings.view`, `bookings.manage` | ✓ | ✓ | |
| `checkin.scan` | ✓ | ✓ | ✓ |
| `checkin.undo`, `reports.view` | ✓ | ✓ | |
| `subscription.view`, `subscription.manage` | ✓ | | |

Each phase adds its own permissions in its own migration.

Routes under `/events/{eventId}` go through one more check. Without `events.all`, the event must be
assigned to the member, otherwise it answers `404`. People who create an event are assigned to it. One
test calls every event route as a stranger, as an unassigned member and with each role, and fails when a
new route is not in its list.

**Super Admin** is a flag on the user, not an organization role. It opens `/api/v1/admin/*` only. A
Super Admin does not silently get access to the contents of every organization. The flag can only be
set from the CLI.

**Participants** have no account in version 1.

An organization always keeps at least one active admin. Role changes lock the organization row, so
two admins cannot demote each other at the same time.

## Events and public addresses

**Life cycle.** `PATCH /events/{id}/status` is the only way to change a status:

```mermaid
stateDiagram-v2
    [*] --> draft
    draft --> published
    published --> closed
    closed --> published
    published --> completed
    closed --> completed
    published --> cancelled
    closed --> cancelled
```

- Publishing requires a title, future dates and a venue or an online link. The API lists what is missing
  in `missing`, and the dashboard shows that list. A published event cannot be edited into an incomplete one.
- The worker completes events after their end. Completed and cancelled events cannot be edited.
- Only drafts can be deleted.

**Addresses.** The slug is made in Go from the title: accents are removed, Arabic is transliterated, and a
random suffix is added on collision. `event_slugs` keeps every slug an event has ever had, and its primary
key guarantees that a new event never takes the old address of another one. An old address redirects
permanently to the current one.

**Visibility.** A page that may not be seen answers `404`, without saying why.

| | Listed on `/events` | Search engines | Opens with |
|---|---|---|---|
| Draft | | | Preview, for the team |
| Public | ✓ | ✓ | The address |
| Unlisted | | | The address |
| Private | | | The address and its secret key |

Cancelled events stay reachable with a notice, so that people who have the link learn about it. The pages
of a suspended organization go offline. The online meeting link is never in the public data.

**Languages.** Each event has its own texts in one to three languages. The page uses `?lang=`, then the
choice of the visitor, then the browser, and falls back to the main language of the event.

## Templates and page design

A design is **data, never code**: a theme (four colors, a typeface, corners), a layout, and ten known
sections with a style, an order, a visibility, and optional texts and images. There is one way to turn it
into a page, the React component `EventSite`. It draws the public page, the preview, the editor and the
small pictures of the template picker, so they cannot disagree.

- `templates.Config.Check` in Go accepts only known sections, styles and typefaces. The header stays first
  and the footer last. Texts are plain text, limited in length, and React escapes them.
- Colors must be readable: at least 7:1 for text and 4.5:1 for the main color, both on the background.
- An event owns a **full copy** of its design. Changing or hiding a template never changes a page. Applying
  another template to an event keeps the texts and images its team has added.
- The renderer adapts to the width of its container, not of the window. This is what lets the editor show a
  phone and a computer without an iframe.

To add a section type: add it to `variants` in Go and to `renderers` and `variants` in the frontend, and
add it to existing designs in a migration, because a design must contain every type.

## Reservations and tickets

**No overselling.** A booking locks the row of its event first. All bookings, cancellations and changes of
ticket types of one event therefore run one after the other, and two events never wait for each other. The
stock of each ticket type and the capacity of the event are checked and changed under that lock. `CHECK`
constraints on both counters are a second barrier: if the code were wrong, the transaction would fail
instead of selling a place twice. A test makes 40 visitors compete for the last places.

*Why one lock instead of one conditional update per ticket type:* a booking can contain several types and
also uses the capacity of the event. One lock gives every transaction the same order, so there are no
deadlocks, and the rules read like plain code. The cost is that bookings of a single event are serial, each
for a few milliseconds.

**Idempotency.** The client sends an `Idempotency-Key`. The same key with the same content returns the first
booking, and with another content it answers `409`. The page keeps its key when it repeats a request after a
lost answer.

**Links and QR codes are signed, not stored.** `APP_SECRET` signs the ID of a booking (its private link) and
of a ticket (its QR code) with HMAC-SHA256, each for its own purpose. Nothing secret is in the database, a
leak of it does not give working tickets, and an email can be composed again at any time. Changing
`APP_SECRET` invalidates every link and ticket already sent.

**Participants have no account.** The link in the confirmation email opens the booking, where people see,
download, print and cancel their tickets. They can cancel until the event starts, organizers until it ends.
The page is not indexed and sends no `Referer`. The online meeting link only appears there and in the emails.

**Invitation tickets** only appear, and can only be booked, with the code of their invitation link.

**Emails that must not be lost** use an outbox. The row in `notifications` is written in the transaction of
the booking, so there is never a booking without its email or the reverse. The worker is woken up at once
and also looks every minute. It skips rows that another worker holds, retries for about a day, and composes
each email from current data: a booking cancelled in the meantime gets no confirmation. If the worker stops
between sending an email and recording it, that email can be sent twice.

## Check-in, exports and statistics

**One entry per ticket.** `check_ins` has the ticket as its primary key, so the database decides which of two
devices was first. A scan always answers `200` with a result (`accepted`, `already`, `cancelled`,
`wrong_event`, `unknown`), because each one is something the person at the door must see. Check-in and
cancellation lock the same ticket rows: a person cannot enter with a ticket that is being cancelled, and a
booking that somebody has used cannot be cancelled.

**Staff see little.** They find people by name, email or reference, but only see names, ticket types and
references. Managers can undo a check-in, which is recorded in the audit log.

**The scanner** reads the camera in the browser with `jsqr`, which works the same way on every phone. Browsers
only give the camera to pages served over HTTPS, or on `localhost`. It needs a connection: there is no offline
mode, because an offline device cannot know that a ticket was already used.

**The export is an Excel file**, not CSV. Every cell is text, so a participant called `=1+1` cannot run a
formula, and accents, Arabic and separators need no settings. Rows are streamed in pages.

**Statistics are computed on demand** from the tables, without counters to keep in step. Days follow the time
zone of the event, and `Africa/Tunis` for an organization. Members without `events.all` only get the numbers
of their assigned events.

**Reminders** are planned every ten minutes for events that start within 24 hours. People who registered
during those last 24 hours get none, because they have just received their tickets.

## Subscriptions

**Plans are data.** Limits, features, names and prices are rows of `subscription_plans`, edited by a Super
Admin under `/admin/plans`. The three seeded plans are starting values, not commercial decisions. An empty
limit means there is none. An empty price reads "Price on request".

**Nobody needs a subscription to exist.** An organization without a running one has the default plan. When a
subscription reaches its end date, the default plan applies from that moment, without a job that could fail
or run late.

**A Super Admin activates by hand.** An organization admin asks for a plan, the support address receives an
email, and a Super Admin activates it, with an optional end and an internal note such as a payment reference.
Activating a plan answers the pending request for that plan. The history of an organization keeps every plan.

**Where limits apply.** `subscriptions/limits.go` has every rule:

| Limit | Checked when | Counts |
|---|---|---|
| Published events | A draft is published | Published and closed events that are not over |
| Team members | Someone is invited, and again when they accept | Members, and invitations that still work |
| Tickets per event | A visitor books | Valid tickets of the event. The page shows "sold out" at the limit |
| Image storage | An event image is uploaded | Event images. Logos are small, there is one each, and they do not count |
| Statistics | They are requested | |
| Pages without the Instant Event line | A page is shown | |

- The first two and the storage check lock the organization row, so parallel requests cannot pass a limit. The
  booking already holds the lock of its event.
- Limits only stop **new** usage. After a change to a smaller plan, events stay online, members stay in the
  team and tickets stay valid.
- The end of a plan is announced on the overview of the organization for 14 days. No email is sent for it.

**Platform settings** hold the support address, whether anyone can create an account, and an announcement for
signed-in users. Invited people can create an account even when sign-ups are closed.

## Monitoring

The API and the worker serve numbers for Prometheus on `METRICS_ADDR`, a port of their own that Caddy never exposes:
duration of requests by route, jobs, database connections, and the state of the outbox of emails. Route patterns are
used as labels, never addresses with IDs. `deploy/alerts.yml` has the rules, and production.md says what to do for
each.

**Dates are written with the same spaces everywhere.** Node.js and browsers disagree on the spaces inside dates and
numbers. React would then throw away the page of the server and draw it again, so `useFormat` makes them equal. The
browser tests fail on any such difference.

## Other decisions

| Decision | Reason |
|---|---|
| UUIDv7 primary keys | Not guessable in sequence, and ordered by time for good index locality |
| Money will be stored as integer millimes | The dinar has three decimals, so floats and "cents" are both wrong |
| Timestamps in UTC (`timestamptz`) | Each event will carry its own time zone for display |
| Migrations with golang-migrate, no GORM `AutoMigrate` | Every schema change is reviewed SQL with a rollback |
| Uploaded images are decoded, resized and encoded again | Removes metadata and any hidden payload. SVG is refused because it can carry scripts |
| Files are served through the API | The bucket stays private and any S3-compatible provider works |
| SeaweedFS for local storage | MinIO no longer publishes images on Docker Hub |
| Locale in a cookie, not in the URL | Public event URLs must stay `/e/{slug}` |

## Versions

Exact versions are pinned in `backend/go.mod`, `frontend/package-lock.json` and
`docker-compose.yml`.

| Component | Version |
|---|---|
| Go / Gin / GORM | 1.26 / 1.12 / 1.31 |
| Asynq / go-redis | 0.26 / 9.24 |
| Next.js / React | 16.5 / 19.3 |
| Tailwind CSS / TypeScript | 4.3 / 5 |
| PostgreSQL / Redis | 18 / 8 |
| Caddy / Prometheus | 2.11 / 3.17 |
