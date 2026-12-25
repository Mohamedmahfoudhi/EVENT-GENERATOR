-- Seats taken over all ticket types. It only changes while the event row is locked, and the
-- constraint makes overselling impossible even if the code were wrong.
ALTER TABLE events ADD COLUMN seats_reserved integer NOT NULL DEFAULT 0 CHECK (seats_reserved >= 0);
ALTER TABLE events ADD CONSTRAINT events_seats_within_capacity CHECK (capacity IS NULL OR seats_reserved <= capacity);

CREATE TABLE ticket_types (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id        uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    category        text NOT NULL CHECK (category IN ('standard', 'vip', 'early_bird', 'invitation')),
    name            jsonb NOT NULL,
    description     jsonb NOT NULL DEFAULT '{}',
    -- Paid tickets come with the next version, which will lift this constraint.
    price_millimes  bigint NOT NULL DEFAULT 0 CONSTRAINT ticket_types_free_only CHECK (price_millimes = 0),
    quantity        integer NOT NULL CHECK (quantity > 0),
    reserved        integer NOT NULL DEFAULT 0,
    max_per_booking integer NOT NULL DEFAULT 5 CHECK (max_per_booking BETWEEN 1 AND 50),
    sales_start_at  timestamptz,
    sales_end_at    timestamptz,
    -- Invitation tickets only appear with this code in the link.
    access_code     text NOT NULL DEFAULT '',
    active          boolean NOT NULL DEFAULT true,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT ticket_types_stock_check CHECK (reserved BETWEEN 0 AND quantity),
    CHECK (sales_end_at > sales_start_at),
    CHECK (category <> 'invitation' OR access_code <> '')
);
CREATE INDEX ticket_types_event_idx ON ticket_types (event_id);

CREATE TABLE bookings (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL REFERENCES organizations (id),
    event_id        uuid NOT NULL REFERENCES events (id),
    reference       text NOT NULL CONSTRAINT bookings_reference_key UNIQUE,
    status          text NOT NULL DEFAULT 'confirmed' CHECK (status IN ('confirmed', 'cancelled')),
    full_name       text NOT NULL,
    email           text NOT NULL,
    phone           text NOT NULL DEFAULT '',
    locale          text NOT NULL CHECK (locale IN ('en', 'fr', 'ar')),
    idempotency_key text NOT NULL,
    request_hash    bytea NOT NULL,
    cancelled_at    timestamptz,
    cancelled_by    text CHECK (cancelled_by IN ('participant', 'organizer')),
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT bookings_idempotency_key UNIQUE (event_id, idempotency_key),
    CHECK ((status = 'cancelled') = (cancelled_at IS NOT NULL))
);
CREATE INDEX bookings_event_idx ON bookings (event_id, created_at DESC);
CREATE INDEX bookings_organization_idx ON bookings (organization_id, created_at DESC);

CREATE TABLE tickets (
    id             uuid PRIMARY KEY DEFAULT uuidv7(),
    booking_id     uuid NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    event_id       uuid NOT NULL REFERENCES events (id),
    ticket_type_id uuid NOT NULL REFERENCES ticket_types (id),
    holder_name    text NOT NULL,
    status         text NOT NULL DEFAULT 'valid' CHECK (status IN ('valid', 'cancelled')),
    created_at     timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX tickets_booking_idx ON tickets (booking_id);
CREATE INDEX tickets_event_idx ON tickets (event_id, status);
CREATE INDEX tickets_type_idx ON tickets (ticket_type_id);

-- Emails about bookings, written in the same transaction as the change they announce.
CREATE TABLE notifications (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    booking_id      uuid NOT NULL REFERENCES bookings (id) ON DELETE CASCADE,
    kind            text NOT NULL,
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'skipped', 'failed')),
    attempts        integer NOT NULL DEFAULT 0,
    next_attempt_at timestamptz NOT NULL DEFAULT now(),
    sent_at         timestamptz,
    last_error      text NOT NULL DEFAULT '',
    created_at      timestamptz NOT NULL DEFAULT now(),
    UNIQUE (booking_id, kind)
);
CREATE INDEX notifications_pending_idx ON notifications (next_attempt_at) WHERE status = 'pending';

INSERT INTO permissions (key, description) VALUES
    ('tickets.manage',  'Create and edit the tickets of an event'),
    ('bookings.view',   'View the registrations of an event'),
    ('bookings.manage', 'Cancel registrations and send confirmations again');
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key FROM roles r CROSS JOIN (VALUES ('tickets.manage'), ('bookings.view'), ('bookings.manage')) AS p (key)
WHERE r.key IN ('organization_admin', 'event_manager');
