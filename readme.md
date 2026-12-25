# Instant Event

A SaaS platform for organizations in Tunisia to publish event websites from templates and manage
registrations, tickets and check-in. The interface is available in Arabic, French and English.

**Status:** version 1 is implemented: accounts, organizations, teams, events, templates, public pages, free
reservations with QR tickets, check-in, exports, statistics, subscriptions, platform administration and production
readiness. Paid reservations (Phase 6) are planned for the next version. It has not been deployed yet: the
[checklist](docs/production.md#checklist) says what is left to do.

- [Architecture and decisions](docs/architecture.md)
- [Database and entity relationship diagram](docs/database.md)
- [API conventions](docs/api-conventions.md)
- [Production: deployment, backups, monitoring](docs/production.md)

## Run it

You need Docker with Compose, and `make`.

```sh
make env   # creates .env with random secrets, or adds the variables that a new version needs
make up    # builds and starts everything
```

| Address | What |
|---|---|
| http://localhost:3100 | Web application |
| http://localhost:8025 | Mailpit, which receives every email sent in development |
| http://localhost:8090/swagger/index.html | API documentation |

Create an account, then open Mailpit to confirm the address. To become a Super Admin, register first and
then run `make superadmin EMAIL=you@example.tn`. This needs Go on your machine. Without it, use
`docker compose run --rm api /app/cli superadmin grant you@example.tn`.

Ports are set in `.env`.

## Develop

You also need Go 1.26 and Node.js 22.12 or later. If the full stack is running, stop it first with
`make down`, because it uses the same ports.

```sh
make infra      # PostgreSQL, Redis, storage and Mailpit
make install    # frontend dependencies
make migrate

make api        # these three each need a terminal
make worker
make web
```

`make` lists every command.

## Test

```sh
make lint
make test       # backend and frontend, needs `make infra`
make test-e2e   # browser tests, needs the application running
```

Backend integration tests create their own databases and delete them afterwards. The browser tests need
Chromium once: `cd frontend && npx playwright install chromium`. They write test accounts to the
development database and run `make superadmin`, which needs Go.

`.github/workflows/ci.yml` runs all of this on pull requests, and looks for known vulnerabilities every week.

After changing a route or its comments, run `make docs`. A test fails when the OpenAPI document and the
routes disagree.

## Change the database

Add a numbered pair of files to `backend/migrations`, for example `000005_events.up.sql` and
`000005_events.down.sql`, then run `make migrate`. `make migrate-down` rolls back one step.
