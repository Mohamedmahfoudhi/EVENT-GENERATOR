DELETE FROM permissions WHERE key IN ('checkin.scan', 'checkin.undo', 'reports.view');
DROP INDEX events_starts_at_idx;
DROP TABLE check_ins;
