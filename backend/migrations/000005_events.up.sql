CREATE TABLE events (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    slug            text NOT NULL UNIQUE CHECK (slug ~ '^[a-z0-9]+(-[a-z0-9]+)*$' AND char_length(slug) BETWEEN 3 AND 80),
    status          text NOT NULL DEFAULT 'draft' CHECK (status IN ('draft', 'published', 'closed', 'completed', 'cancelled')),
    visibility      text NOT NULL DEFAULT 'public' CHECK (visibility IN ('public', 'unlisted', 'private')),
    access_key      text NOT NULL,
    category        text NOT NULL CHECK (category IN
                        ('seminar', 'conference', 'training', 'workshop', 'networking', 'corporate', 'public', 'forum')),
    default_locale  text NOT NULL CHECK (default_locale IN ('en', 'fr', 'ar')),
    venue_type      text NOT NULL DEFAULT 'in_person' CHECK (venue_type IN ('in_person', 'online', 'hybrid')),
    venue_name      text NOT NULL DEFAULT '',
    venue_address   text NOT NULL DEFAULT '',
    venue_city      text NOT NULL DEFAULT '',
    online_url      text NOT NULL DEFAULT '',
    starts_at       timestamptz NOT NULL,
    ends_at         timestamptz NOT NULL,
    time_zone       text NOT NULL DEFAULT 'Africa/Tunis',
    capacity        integer CHECK (capacity > 0),
    cover_image_id  uuid,
    published_at    timestamptz,
    created_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now(),
    updated_at      timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT events_dates_check CHECK (ends_at > starts_at)
);
CREATE INDEX events_organization_idx ON events (organization_id, starts_at DESC);
CREATE INDEX events_listing_idx ON events (starts_at) WHERE status = 'published' AND visibility = 'public';
CREATE INDEX events_open_idx ON events (ends_at) WHERE status IN ('published', 'closed');

CREATE TABLE event_translations (
    event_id        uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    locale          text NOT NULL CHECK (locale IN ('en', 'fr', 'ar')),
    title           text NOT NULL CHECK (char_length(title) BETWEEN 1 AND 160),
    summary         text NOT NULL DEFAULT '',
    description     text NOT NULL DEFAULT '',
    seo_title       text NOT NULL DEFAULT '',
    seo_description text NOT NULL DEFAULT '',
    PRIMARY KEY (event_id, locale)
);

-- Every slug an event has ever had, including the current one. The primary key guarantees that
-- a new event can never take over the old address of another event.
CREATE TABLE event_slugs (
    slug       text PRIMARY KEY,
    event_id   uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX event_slugs_event_idx ON event_slugs (event_id);

CREATE TABLE event_images (
    id              uuid PRIMARY KEY DEFAULT uuidv7(),
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    event_id        uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    key             text NOT NULL UNIQUE,
    size_bytes      bigint NOT NULL CHECK (size_bytes > 0),
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX event_images_event_idx ON event_images (event_id);
CREATE INDEX event_images_organization_idx ON event_images (organization_id);
ALTER TABLE events ADD CONSTRAINT events_cover_image_fk
    FOREIGN KEY (cover_image_id) REFERENCES event_images (id) ON DELETE SET NULL;

CREATE TABLE event_assignments (
    event_id   uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    member_id  uuid NOT NULL REFERENCES organization_members (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    PRIMARY KEY (event_id, member_id)
);
CREATE INDEX event_assignments_member_idx ON event_assignments (member_id);

-- Localized texts of the program are JSON objects such as {"fr": "...", "ar": "..."}.
CREATE TABLE event_speakers (
    id       uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    position smallint NOT NULL,
    name     text NOT NULL,
    headline jsonb NOT NULL DEFAULT '{}',
    bio      jsonb NOT NULL DEFAULT '{}',
    photo_id uuid REFERENCES event_images (id) ON DELETE SET NULL,
    UNIQUE (event_id, position)
);

CREATE TABLE event_sessions (
    id          uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id    uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    position    smallint NOT NULL,
    starts_at   timestamptz NOT NULL,
    ends_at     timestamptz NOT NULL,
    title       jsonb NOT NULL,
    description jsonb NOT NULL DEFAULT '{}',
    room        text NOT NULL DEFAULT '',
    UNIQUE (event_id, position),
    CHECK (ends_at > starts_at)
);

CREATE TABLE event_session_speakers (
    session_id uuid NOT NULL REFERENCES event_sessions (id) ON DELETE CASCADE,
    speaker_id uuid NOT NULL REFERENCES event_speakers (id) ON DELETE CASCADE,
    PRIMARY KEY (session_id, speaker_id)
);

CREATE TABLE event_sponsors (
    id       uuid PRIMARY KEY DEFAULT uuidv7(),
    event_id uuid NOT NULL REFERENCES events (id) ON DELETE CASCADE,
    position smallint NOT NULL,
    name     text NOT NULL,
    website  text NOT NULL DEFAULT '',
    logo_id  uuid REFERENCES event_images (id) ON DELETE SET NULL,
    UNIQUE (event_id, position)
);

INSERT INTO permissions (key, description) VALUES
    ('events.view',    'View events'),
    ('events.all',     'Access every event of the organization, not only assigned ones'),
    ('events.create',  'Create events'),
    ('events.update',  'Edit events'),
    ('events.publish', 'Publish, close, reopen, complete and cancel events'),
    ('events.slug',    'Change the public address of an event'),
    ('events.delete',  'Delete draft events'),
    ('events.assign',  'Choose who works on an event');

INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, g.permission_key
FROM (VALUES
    ('organization_admin', 'events.view'),   ('organization_admin', 'events.all'),
    ('organization_admin', 'events.create'), ('organization_admin', 'events.update'),
    ('organization_admin', 'events.publish'),('organization_admin', 'events.slug'),
    ('organization_admin', 'events.delete'), ('organization_admin', 'events.assign'),
    ('event_manager', 'events.view'),   ('event_manager', 'events.create'),
    ('event_manager', 'events.update'), ('event_manager', 'events.publish'),
    ('event_manager', 'events.delete'),
    ('event_staff', 'events.view')
) AS g (role_key, permission_key)
JOIN roles r ON r.key = g.role_key;
