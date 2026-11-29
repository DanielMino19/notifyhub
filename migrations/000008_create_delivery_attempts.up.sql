CREATE TABLE IF NOT EXISTS delivery_attempts (
    id                UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    message_target_id UUID        NOT NULL REFERENCES message_targets(id) ON DELETE CASCADE,
    attempt           INT         NOT NULL DEFAULT 1,
    status            TEXT        NOT NULL CHECK (status IN ('success', 'failed')),
    response          TEXT,
    created_at        TIMESTAMP   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_delivery_attempts_target_id ON delivery_attempts(message_target_id);
CREATE INDEX IF NOT EXISTS idx_delivery_attempts_created_at ON delivery_attempts(message_target_id, created_at DESC);
