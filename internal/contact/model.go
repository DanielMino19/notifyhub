package contact

import "time"

const (
	ChannelTypeEmail    = "email"
	ChannelTypeSMS      = "sms"
	ChannelTypeWhatsApp = "whatsapp"
)

// Contact represents a person belonging to a tenant.
type Contact struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"created_at"`
}

// ContactChannel is a communication endpoint for a contact.
type ContactChannel struct {
	ID        string    `json:"id"`
	ContactID string    `json:"contact_id"`
	Type      string    `json:"type"`
	Value     string    `json:"value"`
	Confirmed bool      `json:"confirmed"`
	CreatedAt time.Time `json:"created_at"`
}

// CreateContactRequest is the request body for creating a contact.
type CreateContactRequest struct {
	Name string `json:"name" example:"John Doe"`
}

// CreateContactChannelRequest is the request body for adding a channel to a contact.
type CreateContactChannelRequest struct {
	Type  string `json:"type"  example:"email"`
	Value string `json:"value" example:"john@example.com"`
}

// PaginatedContacts wraps a list of contacts with pagination metadata.
type PaginatedContacts struct {
	Data   []Contact `json:"data"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}
