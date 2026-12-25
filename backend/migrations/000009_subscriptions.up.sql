-- An empty limit means "no limit", and an empty price means "on request".
CREATE TABLE subscription_plans (
    id                   uuid PRIMARY KEY DEFAULT uuidv7(),
    name                 jsonb NOT NULL,
    description          jsonb NOT NULL DEFAULT '{}',
    price_millimes       bigint CHECK (price_millimes >= 0),
    max_published_events integer CHECK (max_published_events > 0),
    max_members          integer CHECK (max_members > 0),
    max_registrations    integer CHECK (max_registrations > 0),
    max_storage_mb       integer CHECK (max_storage_mb > 0),
    custom_branding      boolean NOT NULL DEFAULT false,
    analytics            boolean NOT NULL DEFAULT false,
    position             integer NOT NULL DEFAULT 0,
    active               boolean NOT NULL DEFAULT true,
    is_default           boolean NOT NULL DEFAULT false,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now()
);
-- The default plan applies to every organization without a running subscription.
CREATE UNIQUE INDEX subscription_plans_default_key ON subscription_plans (is_default) WHERE is_default;

CREATE TABLE subscriptions (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    plan_id         uuid NOT NULL REFERENCES subscription_plans (id),
    ends_at         timestamptz,
    ended_at        timestamptz,
    note            text NOT NULL DEFAULT '',
    activated_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX subscriptions_current_key ON subscriptions (organization_id) WHERE ended_at IS NULL;
CREATE INDEX subscriptions_organization_idx ON subscriptions (organization_id, created_at DESC);

CREATE TABLE subscription_requests (
    id              uuid PRIMARY KEY,
    organization_id uuid NOT NULL REFERENCES organizations (id) ON DELETE CASCADE,
    plan_id         uuid NOT NULL REFERENCES subscription_plans (id),
    message         text NOT NULL DEFAULT '',
    status          text NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'accepted', 'declined', 'withdrawn')),
    requested_by    uuid REFERENCES users (id) ON DELETE SET NULL,
    decided_by      uuid REFERENCES users (id) ON DELETE SET NULL,
    decided_at      timestamptz,
    created_at      timestamptz NOT NULL DEFAULT now()
);
CREATE UNIQUE INDEX subscription_requests_pending_key ON subscription_requests (organization_id) WHERE status = 'pending';

CREATE TABLE platform_settings (
    id                 boolean PRIMARY KEY DEFAULT true CHECK (id),
    support_email      text NOT NULL DEFAULT '',
    registrations_open boolean NOT NULL DEFAULT true,
    announcement       jsonb NOT NULL DEFAULT '{}',
    updated_at         timestamptz NOT NULL DEFAULT now()
);
INSERT INTO platform_settings DEFAULT VALUES;

-- Starting values. Super Admins change them in the administration, without a new release.
INSERT INTO subscription_plans (position, is_default, price_millimes, name, description, max_published_events, max_members, max_registrations, max_storage_mb, custom_branding, analytics) VALUES
(1, true, 0, '{"en": "Free", "fr": "Gratuit", "ar": "مجانية"}',
 '{"en": "To try Instant Event with a first event.", "fr": "Pour essayer Instant Event avec un premier événement.", "ar": "لتجربة Instant Event مع أول فعالية."}',
 1, 3, 100, 100, false, false),
(2, false, NULL, '{"en": "Pro", "fr": "Pro", "ar": "برو"}',
 '{"en": "For organizations that run events all year.", "fr": "Pour les organisations actives toute l’année.", "ar": "للمؤسسات التي تنظم فعاليات على مدار السنة."}',
 10, 15, 1000, 2000, true, true),
(3, false, NULL, '{"en": "Business", "fr": "Business", "ar": "بزنس"}',
 '{"en": "For large teams and large audiences.", "fr": "Pour les grandes équipes et les grands publics.", "ar": "للفرق الكبيرة والجمهور الواسع."}',
 NULL, NULL, 10000, 20000, true, true);

INSERT INTO permissions (key, description) VALUES
    ('subscription.view', 'View the subscription'),
    ('subscription.manage', 'Ask for another plan');
INSERT INTO role_permissions (role_id, permission_key)
SELECT r.id, p.key FROM roles r CROSS JOIN (VALUES ('subscription.view'), ('subscription.manage')) AS p (key)
WHERE r.key = 'organization_admin';
