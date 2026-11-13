-- +goose Up
ALTER TABLE business_profiles ADD COLUMN trade_license_number text NULL;

ALTER TABLE admin_permissions DROP CONSTRAINT admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check CHECK (permission = ANY (ARRAY['catalog.manage','inventory.adjust','orders.manage','payments.manage','promotions.manage','drops.manage','drops.activate','drops.cancel','drops.finalize','drops.production.manage','drops.minimum.override','drops.promise.change','drops.ready_stock.restore','refunds.manage','subscribers.manage','support.manage']));

CREATE TABLE storefront_announcements (
 id uuid PRIMARY KEY, message text NOT NULL, action_label text NULL, action_url text NULL,
 enabled boolean NOT NULL DEFAULT true, starts_at timestamptz NULL, ends_at timestamptz NULL,
 sort_order integer NOT NULL DEFAULT 0, created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT storefront_announcements_message_check CHECK (length(btrim(message)) BETWEEN 1 AND 240),
 CONSTRAINT storefront_announcements_action_check CHECK ((action_label IS NULL AND action_url IS NULL) OR (length(btrim(action_label)) BETWEEN 1 AND 80 AND length(btrim(action_url)) BETWEEN 1 AND 2048)),
 CONSTRAINT storefront_announcements_schedule_check CHECK (ends_at IS NULL OR starts_at IS NULL OR ends_at > starts_at),
 CONSTRAINT storefront_announcements_sort_check CHECK (sort_order >= 0)
);
CREATE INDEX storefront_announcements_public ON storefront_announcements(enabled, starts_at, ends_at, sort_order);

CREATE TABLE business_social_links (
 id uuid PRIMARY KEY, business_profile_id uuid NOT NULL REFERENCES business_profiles(id) ON DELETE CASCADE,
 platform text NOT NULL, url text NOT NULL, enabled boolean NOT NULL DEFAULT true, sort_order integer NOT NULL DEFAULT 0,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT business_social_links_platform_check CHECK (platform = ANY (ARRAY['facebook','instagram','tiktok','youtube','whatsapp'])),
 CONSTRAINT business_social_links_url_check CHECK (length(btrim(url)) BETWEEN 1 AND 2048),
 CONSTRAINT business_social_links_sort_check CHECK (sort_order >= 0),
 UNIQUE (business_profile_id, platform)
);

CREATE TABLE email_subscriptions (
 id uuid PRIMARY KEY, email text NOT NULL, status text NOT NULL DEFAULT 'active', unsubscribe_token_hash text NOT NULL,
 source text NOT NULL DEFAULT 'footer', consented_at timestamptz NOT NULL, unsubscribed_at timestamptz NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT email_subscriptions_email_check CHECK (length(btrim(email)) BETWEEN 3 AND 320),
 CONSTRAINT email_subscriptions_status_check CHECK (status = ANY (ARRAY['active','unsubscribed'])),
 UNIQUE (email), UNIQUE (unsubscribe_token_hash)
);
CREATE TABLE email_subscription_events (
 id uuid PRIMARY KEY, subscription_id uuid NOT NULL REFERENCES email_subscriptions(id) ON DELETE RESTRICT,
 event_type text NOT NULL, source text NOT NULL, actor_type text NOT NULL, actor_id uuid NULL REFERENCES users(id) ON DELETE SET NULL,
 occurred_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT email_subscription_events_type_check CHECK (event_type = ANY (ARRAY['subscribed','unsubscribed','reactivated'])),
 CONSTRAINT email_subscription_events_actor_check CHECK (actor_type = ANY (ARRAY['public','admin','system']))
);
CREATE INDEX email_subscription_events_timeline ON email_subscription_events(subscription_id, occurred_at);

CREATE TABLE support_request_counters (request_year integer PRIMARY KEY, last_value bigint NOT NULL CHECK (last_value > 0));
CREATE TABLE support_requests (
 id uuid PRIMARY KEY, reference_number text NOT NULL UNIQUE, customer_id uuid NULL REFERENCES customers(id) ON DELETE SET NULL,
 order_id uuid NULL REFERENCES orders(id) ON DELETE RESTRICT, claimed_order_number text NULL,
 name text NOT NULL, email text NOT NULL, phone_raw text NOT NULL, phone_normalized text NOT NULL,
 category text NOT NULL, message text NOT NULL, status text NOT NULL DEFAULT 'open', priority text NOT NULL DEFAULT 'normal',
 rejection_disposition text NULL, assigned_user_id uuid NULL REFERENCES users(id) ON DELETE SET NULL, next_follow_up_at timestamptz NULL,
 created_at timestamptz NOT NULL DEFAULT now(), updated_at timestamptz NOT NULL DEFAULT now(), resolved_at timestamptz NULL, closed_at timestamptz NULL,
 CONSTRAINT support_requests_category_check CHECK (category = ANY (ARRAY['general','account','order','payment','delivery','return'])),
 CONSTRAINT support_requests_status_check CHECK (status = ANY (ARRAY['open','in_progress','waiting_for_customer','resolved','closed','rejected'])),
 CONSTRAINT support_requests_priority_check CHECK (priority = ANY (ARRAY['low','normal','high','urgent'])),
 CONSTRAINT support_requests_rejection_check CHECK ((status = 'rejected' AND rejection_disposition = ANY (ARRAY['spam','duplicate','out_of_scope','abusive'])) OR (status <> 'rejected' AND rejection_disposition IS NULL)),
 CONSTRAINT support_requests_name_check CHECK (length(btrim(name)) BETWEEN 1 AND 120),
 CONSTRAINT support_requests_message_check CHECK (length(btrim(message)) BETWEEN 1 AND 4000)
);
CREATE INDEX support_requests_queue ON support_requests(status, priority, next_follow_up_at, created_at);
CREATE INDEX support_requests_customer ON support_requests(customer_id, created_at DESC);
CREATE TABLE support_request_entries (
 id uuid PRIMARY KEY, support_request_id uuid NOT NULL REFERENCES support_requests(id) ON DELETE RESTRICT,
 entry_type text NOT NULL, body text NOT NULL, channel text NULL, outcome text NULL, created_by uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 created_at timestamptz NOT NULL DEFAULT now(),
 CONSTRAINT support_request_entries_type_check CHECK (entry_type = ANY (ARRAY['internal_note','contact_event'])),
 CONSTRAINT support_request_entries_contact_check CHECK ((entry_type = 'internal_note' AND channel IS NULL AND outcome IS NULL) OR (entry_type = 'contact_event' AND channel = ANY (ARRAY['phone','email','whatsapp','social','other']))),
 CONSTRAINT support_request_entries_body_check CHECK (length(btrim(body)) BETWEEN 1 AND 2000)
);
CREATE INDEX support_request_entries_timeline ON support_request_entries(support_request_id, created_at);
CREATE TABLE admin_audit_events (
 id uuid PRIMARY KEY, actor_user_id uuid NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 action text NOT NULL, resource_type text NOT NULL, resource_id text NULL, metadata jsonb NOT NULL DEFAULT '{}'::jsonb,
 occurred_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX admin_audit_events_timeline ON admin_audit_events(actor_user_id, occurred_at DESC);

-- +goose Down
DROP TABLE admin_audit_events;
DROP TABLE support_request_entries;
DROP TABLE support_requests;
DROP TABLE support_request_counters;
DROP TABLE email_subscription_events;
DROP TABLE email_subscriptions;
DROP TABLE business_social_links;
DROP TABLE storefront_announcements;
ALTER TABLE admin_permissions DROP CONSTRAINT admin_permissions_permission_check;
ALTER TABLE admin_permissions ADD CONSTRAINT admin_permissions_permission_check CHECK (permission = ANY (ARRAY['catalog.manage','inventory.adjust','orders.manage','payments.manage','promotions.manage','drops.manage','drops.activate','drops.cancel','drops.finalize','drops.production.manage','drops.minimum.override','drops.promise.change','drops.ready_stock.restore','refunds.manage']));
ALTER TABLE business_profiles DROP COLUMN trade_license_number;
