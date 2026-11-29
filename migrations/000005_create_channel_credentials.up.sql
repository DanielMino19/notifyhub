CREATE TABLE IF NOT EXISTS channel_credentials (
    id         UUID  PRIMARY KEY DEFAULT uuid_generate_v4(),
    channel_id UUID  NOT NULL REFERENCES channels(id) ON DELETE CASCADE,
    key        TEXT  NOT NULL,
    value      TEXT  NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_channel_credentials_channel_id ON channel_credentials(channel_id);
