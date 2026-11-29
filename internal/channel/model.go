package channel

import "time"

const (
	TypeEmail    = "email"
	TypeSMS      = "sms"
	TypeWhatsApp = "whatsapp"
)

// Channel is a tenant-owned sending channel (email account, SMS number, WhatsApp number).
type Channel struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Type      string    `json:"type"`
	Active    bool      `json:"active"`
	CreatedAt time.Time `json:"created_at"`
}

// ChannelCredential stores an encrypted key/value pair for a channel.
type ChannelCredential struct {
	ID        string `json:"id"`
	ChannelID string `json:"channel_id"`
	Key       string `json:"key"`
	Value     string `json:"value,omitempty"` // omitted in list responses for security
}

// CreateChannelRequest is the request body for creating a channel.
type CreateChannelRequest struct {
	Type string `json:"type" example:"email"`
}

// CreateCredentialRequest is the request body for adding a credential to a channel.
type CreateCredentialRequest struct {
	Key   string `json:"key"   example:"smtp_password"`
	Value string `json:"value" example:"s3cr3t"`
}

// PaginatedChannels wraps a list of channels with pagination metadata.
type PaginatedChannels struct {
	Data   []Channel `json:"data"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}
