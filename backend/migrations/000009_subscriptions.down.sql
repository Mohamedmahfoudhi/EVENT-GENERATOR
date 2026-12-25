DELETE FROM permissions WHERE key IN ('subscription.view', 'subscription.manage');
DROP TABLE platform_settings;
DROP TABLE subscription_requests;
DROP TABLE subscriptions;
DROP TABLE subscription_plans;
