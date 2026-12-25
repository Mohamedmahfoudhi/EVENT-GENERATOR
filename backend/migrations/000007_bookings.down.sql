DELETE FROM permissions WHERE key IN ('tickets.manage', 'bookings.view', 'bookings.manage');
DROP TABLE notifications, tickets, bookings, ticket_types;
ALTER TABLE events DROP CONSTRAINT events_seats_within_capacity, DROP COLUMN seats_reserved;
