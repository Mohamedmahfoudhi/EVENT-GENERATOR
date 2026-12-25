CREATE TABLE roles (
    id       uuid PRIMARY KEY DEFAULT uuidv7(),
    key      text NOT NULL UNIQUE,
    position smallint NOT NULL
);

CREATE TABLE permissions (
    key         text PRIMARY KEY,
    description text NOT NULL
);

CREATE TABLE role_permissions (
    role_id        uuid NOT NULL REFERENCES roles (id) ON DELETE CASCADE,
    permission_key text NOT NULL REFERENCES permissions (key) ON DELETE CASCADE,
    PRIMARY KEY (role_id, permission_key)
);

INSERT INTO roles (key, position) VALUES
    ('organization_admin', 1),
    ('event_manager', 2),
    ('event_staff', 3);

INSERT INTO permissions (key, description) VALUES
    ('organization.view',   'View the organization profile'),
    ('organization.update', 'Edit the organization profile and logo'),
    ('members.view',        'View team members'),
    ('members.manage',      'Invite and remove team members and change their roles');

INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, g.permission_key
FROM (VALUES
    ('organization_admin', 'organization.view'),
    ('organization_admin', 'organization.update'),
    ('organization_admin', 'members.view'),
    ('organization_admin', 'members.manage'),
    ('event_manager',      'organization.view'),
    ('event_manager',      'members.view'),
    ('event_staff',        'organization.view')
) AS g (role_key, permission_key)
JOIN roles r ON r.key = g.role_key;
