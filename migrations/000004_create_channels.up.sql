CREATE TABLE IF NOT EXISTS channels (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    tenant_id  UUID        NOT NULL REFERENCES tenants(id) ON DELETE CASCADE,
    type       TEXT        NOT NULL CHECK (type IN ('email', 'sms', 'whatsapp')),
    active     BOOLEAN     NOT NULL DEFAULT true,
    created_at TIMESTAMP   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_channels_tenant_id ON channels(tenant_id);
