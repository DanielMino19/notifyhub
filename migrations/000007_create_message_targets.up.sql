CREATE TABLE IF NOT EXISTS message_targets (
    id         UUID  PRIMARY KEY DEFAULT uuid_generate_v4(),
    message_id UUID  NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    contact_id UUID  NOT NULL REFERENCES contacts(id) ON DELETE CASCADE,
    channel_id UUID  NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    status     TEXT  NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'sent', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_message_targets_message_id ON message_targets(message_id);
CREATE INDEX IF NOT EXISTS idx_message_targets_contact_id ON message_targets(contact_id);
