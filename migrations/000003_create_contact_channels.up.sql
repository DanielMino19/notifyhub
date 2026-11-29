CREATE TABLE IF NOT EXISTS contact_channels (
    id         UUID        PRIMARY KEY DEFAULT uuid_generate_v4(),
    contact_id UUID        NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    type       TEXT        NOT NULL CHECK (type IN ('email', 'sms', 'whatsapp')),
    value      TEXT        NOT NULL,
    confirmed  BOOLEAN     NOT NULL DEFAULT false,
    created_at TIMESTAMP   NOT NULL DEFAULT now()
);

CREATE INDEX IF NOT EXISTS idx_contact_channels_contact_id ON contact_channels(contact_id);
