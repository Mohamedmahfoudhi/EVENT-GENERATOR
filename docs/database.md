# Database

PostgreSQL 18. The schema only changes through the SQL files in `backend/migrations`.

- Tables of **phases 1 to 5** exist today.
- **Planned** tables show the intended design. Each one is finalized and migrated in its own phase.

## Phase 1

```mermaid
erDiagram
    users ||--o{ sessions : opens
    users ||--o{ user_tokens : receives
    users ||--o{ organization_members : "belongs through"
    organizations ||--o{ organization_members : has
    organizations ||--o{ organization_invitations : sends
    roles ||--o{ organization_members : grants
    roles ||--o{ organization_invitations : proposes
    roles ||--o{ role_permissions : contains
    permissions ||--o{ role_permissions : "granted by"
    organizations |o--o{ audit_logs : concerns
    users |o--o{ audit_logs : performs

    users {
        uuid id PK
        text email UK "unique on lower(email)"
        text password_hash
        text full_name
        text locale "en, fr, ar"
        text status "active, disabled"
        bool is_super_admin
        timestamptz email_verified_at
        timestamptz last_login_at
    }
    sessions {
        uuid id PK
        uuid user_id FK
        bytea token_hash UK
        text ip
        text user_agent
        timestamptz last_seen_at
        timestamptz expires_at
    }
    user_tokens {
        uuid id PK
        uuid user_id FK
        text purpose "email_verification, password_reset"
        bytea token_hash UK
        timestamptz expires_at
        timestamptz used_at
    }
    roles {
        uuid id PK
        text key UK
    }
    permissions {
        text key PK
    }
    role_permissions {
        uuid role_id PK, FK
        text permission_key PK, FK
    }
    organizations {
        uuid id PK
        text name
        text type
        text description
        text email
        text phone
        text website
        text address_line
        text city
        text postal_code
        text country
        text logo_key
        text status "active, suspended"
        uuid created_by FK
    }
    organization_members {
        uuid id PK
        uuid organization_id FK "unique with user_id"
        uuid user_id FK
        uuid role_id FK
    }
    organization_invitations {
        uuid id PK
        uuid organization_id FK
        text email "one pending per organization"
        uuid role_id FK
        bytea token_hash UK
        uuid invited_by FK
        timestamptz expires_at
        timestamptz accepted_at
        timestamptz revoked_at
    }
    audit_logs {
        uuid id PK
        uuid organization_id FK
        uuid actor_id FK
        text action
        text target_type
        uuid target_id
        jsonb metadata
        text ip
    }
```

## Phase 2: events

```mermaid
erDiagram
    organizations ||--o{ events : owns
    events ||--|{ event_translations : "is written in"
    events ||--|{ event_slugs : "is or was reachable at"
    events ||--o{ event_assignments : "is staffed by"
    organization_members ||--o{ event_assignments : receives
    events ||--o{ event_images : uses
    events ||--o{ event_speakers : presents
    events ||--o{ event_sessions : schedules
    events ||--o{ event_sponsors : thanks
    event_sessions ||--o{ event_session_speakers : has
    event_speakers ||--o{ event_session_speakers : "speaks in"

    events {
        uuid id PK
        uuid organization_id FK
        text slug UK "format checked by the database"
        text status "draft, published, closed, completed, cancelled"
        text visibility "public, unlisted, private"
        text access_key "opens a private page"
        text category
        text default_locale
        text venue_type "in_person, online, hybrid"
        timestamptz starts_at
        timestamptz ends_at "after starts_at"
        text time_zone
        int capacity "empty: no limit"
        uuid cover_image_id FK
        timestamptz published_at
    }
    event_translations {
        uuid event_id PK, FK
        text locale PK
        text title
        text summary
        text description
        text seo_title
        text seo_description
    }
    event_slugs {
        text slug PK "current and old slugs"
        uuid event_id FK
    }
    event_images {
        uuid id PK
        uuid event_id FK
        text key UK
        bigint size_bytes
    }
    event_sessions {
        uuid id PK
        int position
        jsonb title "one text per language"
        text room
    }
```

## Phase 3: templates

```mermaid
erDiagram
    templates |o--o{ event_pages : "was the start of"
    events ||--|| event_pages : "is drawn with"

    templates {
        uuid id PK
        text key UK
        text category "proposed for events of this category"
        jsonb name "one text per language"
        jsonb config "theme, layout, sections"
        bool active "offered for new events"
    }
    event_pages {
        uuid event_id PK, FK
        uuid template_id FK "information only"
        jsonb config "full copy, owned by the event"
    }
```

## Phase 4: reservations

```mermaid
erDiagram
    events ||--o{ ticket_types : offers
    events ||--o{ bookings : receives
    organizations ||--o{ bookings : owns
    bookings ||--|{ tickets : contains
    ticket_types ||--o{ tickets : "is issued as"
    bookings ||--o{ notifications : announces

    events {
        uuid id PK
        int seats_reserved "at most capacity"
    }
    ticket_types {
        uuid id PK
        uuid event_id FK
        text category "standard, vip, early_bird, invitation"
        jsonb name "one text per language"
        bigint price_millimes "must be 0 in version 1"
        int quantity
        int reserved "between 0 and quantity"
        int max_per_booking
        timestamptz sales_start_at
        timestamptz sales_end_at
        text access_code "opens an invitation ticket"
        bool active
    }
    bookings {
        uuid id PK
        uuid organization_id FK
        uuid event_id FK
        text reference UK
        text status "confirmed, cancelled"
        text full_name
        text email
        text phone
        text idempotency_key "unique with event_id"
        bytea request_hash
        timestamptz cancelled_at
        text cancelled_by "participant, organizer"
    }
    tickets {
        uuid id PK
        uuid booking_id FK
        uuid event_id FK
        uuid ticket_type_id FK
        text holder_name
        text status "valid, cancelled"
    }
    notifications {
        uuid id PK
        uuid booking_id FK "unique with kind"
        text kind
        text status "pending, sent, skipped, failed"
        int attempts
        timestamptz next_attempt_at
    }
```

Two tables of the first design were dropped because they had nothing of their own to say. The contact of a
booking is on `bookings` and the name of each person on `tickets`, so there is no `participants` table. The
lines of a booking are its tickets, so there is no `booking_items` table.

## Phase 5: check-in

```mermaid
erDiagram
    tickets ||--o| check_ins : "is used in"
    users |o--o{ check_ins : performs

    check_ins {
        uuid ticket_id PK, FK "one entry per ticket"
        uuid checked_in_by FK
        timestamptz created_at
    }
```

## Phase 7: subscriptions

```mermaid
erDiagram
    organizations ||--o{ subscriptions : "has had"
    subscription_plans ||--o{ subscriptions : defines
    organizations ||--o{ subscription_requests : makes
    subscription_plans ||--o{ subscription_requests : "is asked in"

    subscription_plans {
        uuid id PK
        jsonb name "one text per language"
        bigint price_millimes "per month, empty: on request"
        int max_published_events "empty limits: none"
        int max_members
        int max_registrations "tickets of one event"
        int max_storage_mb
        bool custom_branding
        bool analytics
        bool active "offered to organizations"
        bool is_default "exactly one"
    }
    subscriptions {
        uuid id PK
        uuid organization_id FK "one open at a time"
        uuid plan_id FK
        timestamptz ends_at "empty: no end"
        timestamptz ended_at "set when another plan replaces it"
        text note "only for Super Admins"
        uuid activated_by FK
    }
    subscription_requests {
        uuid id PK
        uuid organization_id FK "one pending at a time"
        uuid plan_id FK
        text message
        text status "pending, accepted, declined, withdrawn"
        uuid requested_by FK
        uuid decided_by FK
    }
    platform_settings {
        bool id PK "a single row"
        text support_email
        bool registrations_open
        jsonb announcement "one text per language"
    }
```

## Planned

```mermaid
erDiagram
    bookings ||--o{ payments : "is paid by"

    payments {
        uuid id PK
        uuid booking_id FK
        text provider
        text provider_reference
        bigint amount_millimes
        text status
    }
```

**`payments`** is created with Phase 6. SaaS subscription payments will use a separate table, so the
two financial flows never mix.

## Rules for migrations

- One numbered pair of `up` and `down` files per change. Never edit a migration that has shipped.
- Reference data that the code depends on, such as roles and permissions, is part of a migration.
- Every organization-owned table has `organization_id`, a foreign key and an index that starts with it.
