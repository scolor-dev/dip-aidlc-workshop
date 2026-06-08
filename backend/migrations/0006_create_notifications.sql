-- Notification: an event-driven notification addressed to an account.
-- See aidlc-docs/construction/backend-api/functional-design/domain-entities.md §6

CREATE TABLE notifications (
    id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    target_user_id  UUID NOT NULL REFERENCES accounts (id),
    event_type      TEXT NOT NULL,
    context         JSONB NOT NULL DEFAULT '{}'::jsonb,
    is_read         BOOLEAN NOT NULL DEFAULT false,
    created_at      TIMESTAMPTZ NOT NULL DEFAULT now()
);

-- Supports listing a user's notifications and filtering unread ones,
-- and the "is_read transitions only unread -> read" invariant lookup.
CREATE INDEX idx_notifications_target_user_id ON notifications (target_user_id);
CREATE INDEX idx_notifications_target_user_unread ON notifications (target_user_id) WHERE NOT is_read;
