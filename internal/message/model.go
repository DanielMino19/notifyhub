package message

import "time"

const (
	StatusPending = "pending"
	StatusSent    = "sent"
	StatusFailed  = "failed"

	AttemptStatusSuccess = "success"
	AttemptStatusFailed  = "failed"
)

// Message is a tenant-owned outbound message.
type Message struct {
	ID        string    `json:"id"`
	TenantID  string    `json:"tenant_id"`
	Content   string    `json:"content"`
	Status    string    `json:"status"`
	CreatedAt time.Time `json:"created_at"`
}

// MessageTarget links a message to a specific contact+channel pair.
type MessageTarget struct {
	ID        string `json:"id"`
	MessageID string `json:"message_id"`
	ContactID string `json:"contact_id"`
	ChannelID string `json:"channel_id"`
	Status    string `json:"status"`
}

// DeliveryAttempt records a single dispatch attempt for a message target.
type DeliveryAttempt struct {
	ID              string    `json:"id"`
	MessageTargetID string    `json:"message_target_id"`
	Attempt         int       `json:"attempt"`
	Status          string    `json:"status"`
	Response        string    `json:"response"`
	CreatedAt       time.Time `json:"created_at"`
}

// CreateMessageRequest is the request body for creating a message.
type CreateMessageRequest struct {
	Content string `json:"content" example:"Your appointment is tomorrow at 10am."`
}

// CreateTargetRequest is the request body for adding a target to a message.
type CreateTargetRequest struct {
	ContactID string `json:"contact_id" example:"uuid"`
	ChannelID string `json:"channel_id" example:"uuid"`
}

// PaginatedMessages wraps a list of messages with pagination metadata.
type PaginatedMessages struct {
	Data   []Message `json:"data"`
	Total  int       `json:"total"`
	Limit  int       `json:"limit"`
	Offset int       `json:"offset"`
}

// SendResult holds the per-target outcome of a Send operation.
type SendResult struct {
	TargetID string `json:"target_id"`
	Status   string `json:"status"`
	Response string `json:"response"`
}
