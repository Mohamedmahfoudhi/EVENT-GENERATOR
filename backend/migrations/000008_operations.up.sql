-- One row per ticket that entered. The primary key is what makes a second entry impossible.
-- There is no event_id: a foreign key to the event would wait for the lock of a booking, while a
-- cancellation waits for the ticket.
CREATE TABLE check_ins (
    ticket_id     uuid PRIMARY KEY REFERENCES tickets (id) ON DELETE CASCADE,
    checked_in_by uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at    timestamptz NOT NULL DEFAULT now()
);

CREATE INDEX events_starts_at_idx ON events (starts_at) WHERE status IN ('published', 'closed');

INSERT INTO permissions (key, description) VALUES
    ('checkin.scan', 'Check participants in'),
    ('checkin.undo', 'Undo a check-in'),
    ('reports.view', 'View statistics');
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key
FROM roles r JOIN (VALUES
    ('organization_admin', 'checkin.scan'), ('event_manager', 'checkin.scan'), ('event_staff', 'checkin.scan'),
    ('organization_admin', 'checkin.undo'), ('event_manager', 'checkin.undo'),
    ('organization_admin', 'reports.view'), ('event_manager', 'reports.view')
) AS p (role, key) ON p.role = r.key;
