DELETE FROM permissions WHERE key LIKE 'events.%';
ALTER TABLE events DROP CONSTRAINT events_cover_image_fk;
DROP TABLE event_sponsors, event_session_speakers, event_sessions, event_speakers, event_assignments,
    event_images, event_slugs, event_translations, events;
