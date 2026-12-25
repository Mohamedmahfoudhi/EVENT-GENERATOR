-- Monitoring counts the emails that were given up. There are few, among many that were sent.
CREATE INDEX notifications_failed_idx ON notifications (created_at) WHERE status = 'failed';
