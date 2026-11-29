package message

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access contract for the message domain.
type Repository interface {
	CreateMessage(ctx context.Context, tenantID, content string) (Message, error)
	ListMessages(ctx context.Context, tenantID string, limit, offset int) ([]Message, int, error)
	GetMessageByID(ctx context.Context, tenantID, id string) (Message, error)
	UpdateMessageStatus(ctx context.Context, id, status string) error
	DeleteMessage(ctx context.Context, tenantID, id string) error

	AddTarget(ctx context.Context, messageID, contactID, channelID string) (MessageTarget, error)
	ListTargets(ctx context.Context, messageID string) ([]MessageTarget, error)
	GetTargetByID(ctx context.Context, messageID, targetID string) (MessageTarget, error)
	UpdateTargetStatus(ctx context.Context, targetID, status string) error

	CountAttempts(ctx context.Context, targetID string) (int, error)
	LastAttempt(ctx context.Context, targetID string) (DeliveryAttempt, bool, error)
	AddAttempt(ctx context.Context, targetID string, attempt int, status, response string) (DeliveryAttempt, error)
	ListAttempts(ctx context.Context, targetID string) ([]DeliveryAttempt, error)

	// GetChannelType returns the type of a channel by ID (used by dispatcher factory).
	GetChannelType(ctx context.Context, channelID string) (string, error)
	// GetContactChannelValue returns the value (address/number) from contact_channels for the given contact+type.
	GetContactChannelValue(ctx context.Context, contactID, channelType string) (string, error)
}

type repository struct {
	db *pgxpool.Pool
}

// NewRepository returns a new postgres-backed Repository.
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) CreateMessage(ctx context.Context, tenantID, content string) (Message, error) {
	var m Message
	err := r.db.QueryRow(ctx,
		`INSERT INTO messages (tenant_id, content) VALUES ($1, $2) RETURNING id, tenant_id, content, status, created_at`,
		tenantID, content,
	).Scan(&m.ID, &m.TenantID, &m.Content, &m.Status, &m.CreatedAt)
	return m, err
}

func (r *repository) ListMessages(ctx context.Context, tenantID string, limit, offset int) ([]Message, int, error) {
	var total int
	if err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM messages WHERE tenant_id = $1`, tenantID).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, content, status, created_at FROM messages WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	var msgs []Message
	for rows.Next() {
		var m Message
		if err := rows.Scan(&m.ID, &m.TenantID, &m.Content, &m.Status, &m.CreatedAt); err != nil {
			return nil, 0, err
		}
		msgs = append(msgs, m)
	}
	return msgs, total, rows.Err()
}

func (r *repository) GetMessageByID(ctx context.Context, tenantID, id string) (Message, error) {
	var m Message
	err := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, content, status, created_at FROM messages WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	).Scan(&m.ID, &m.TenantID, &m.Content, &m.Status, &m.CreatedAt)
	return m, err
}

func (r *repository) UpdateMessageStatus(ctx context.Context, id, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE messages SET status = $1 WHERE id = $2`, status, id)
	return err
}

func (r *repository) DeleteMessage(ctx context.Context, tenantID, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM messages WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

func (r *repository) AddTarget(ctx context.Context, messageID, contactID, channelID string) (MessageTarget, error) {
	var t MessageTarget
	err := r.db.QueryRow(ctx,
		`INSERT INTO message_targets (message_id, contact_id, channel_id) VALUES ($1, $2, $3) RETURNING id, message_id, contact_id, channel_id, status`,
		messageID, contactID, channelID,
	).Scan(&t.ID, &t.MessageID, &t.ContactID, &t.ChannelID, &t.Status)
	return t, err
}

func (r *repository) ListTargets(ctx context.Context, messageID string) ([]MessageTarget, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, message_id, contact_id, channel_id, status FROM message_targets WHERE message_id = $1`,
		messageID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var targets []MessageTarget
	for rows.Next() {
		var t MessageTarget
		if err := rows.Scan(&t.ID, &t.MessageID, &t.ContactID, &t.ChannelID, &t.Status); err != nil {
			return nil, err
		}
		targets = append(targets, t)
	}
	return targets, rows.Err()
}

func (r *repository) GetTargetByID(ctx context.Context, messageID, targetID string) (MessageTarget, error) {
	var t MessageTarget
	err := r.db.QueryRow(ctx,
		`SELECT id, message_id, contact_id, channel_id, status FROM message_targets WHERE id = $1 AND message_id = $2`,
		targetID, messageID,
	).Scan(&t.ID, &t.MessageID, &t.ContactID, &t.ChannelID, &t.Status)
	return t, err
}

func (r *repository) UpdateTargetStatus(ctx context.Context, targetID, status string) error {
	_, err := r.db.Exec(ctx, `UPDATE message_targets SET status = $1 WHERE id = $2`, status, targetID)
	return err
}

func (r *repository) CountAttempts(ctx context.Context, targetID string) (int, error) {
	var count int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM delivery_attempts WHERE message_target_id = $1`, targetID).Scan(&count)
	return count, err
}

func (r *repository) LastAttempt(ctx context.Context, targetID string) (DeliveryAttempt, bool, error) {
	var a DeliveryAttempt
	err := r.db.QueryRow(ctx,
		`SELECT id, message_target_id, attempt, status, COALESCE(response,''), created_at
		 FROM delivery_attempts WHERE message_target_id = $1 ORDER BY created_at DESC LIMIT 1`,
		targetID,
	).Scan(&a.ID, &a.MessageTargetID, &a.Attempt, &a.Status, &a.Response, &a.CreatedAt)
	if err != nil {
		// no rows = no previous attempt
		return DeliveryAttempt{}, false, nil
	}
	return a, true, nil
}

func (r *repository) AddAttempt(ctx context.Context, targetID string, attempt int, status, response string) (DeliveryAttempt, error) {
	var a DeliveryAttempt
	err := r.db.QueryRow(ctx,
		`INSERT INTO delivery_attempts (message_target_id, attempt, status, response)
		 VALUES ($1, $2, $3, $4) RETURNING id, message_target_id, attempt, status, COALESCE(response,''), created_at`,
		targetID, attempt, status, response,
	).Scan(&a.ID, &a.MessageTargetID, &a.Attempt, &a.Status, &a.Response, &a.CreatedAt)
	return a, err
}

func (r *repository) ListAttempts(ctx context.Context, targetID string) ([]DeliveryAttempt, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, message_target_id, attempt, status, COALESCE(response,''), created_at
		 FROM delivery_attempts WHERE message_target_id = $1 ORDER BY created_at ASC`,
		targetID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var attempts []DeliveryAttempt
	for rows.Next() {
		var a DeliveryAttempt
		if err := rows.Scan(&a.ID, &a.MessageTargetID, &a.Attempt, &a.Status, &a.Response, &a.CreatedAt); err != nil {
			return nil, err
		}
		attempts = append(attempts, a)
	}
	return attempts, rows.Err()
}

func (r *repository) GetChannelType(ctx context.Context, channelID string) (string, error) {
	var chType string
	err := r.db.QueryRow(ctx, `SELECT type FROM channels WHERE id = $1`, channelID).Scan(&chType)
	return chType, err
}

func (r *repository) GetContactChannelValue(ctx context.Context, contactID, channelType string) (string, error) {
	var value string
	err := r.db.QueryRow(ctx,
		`SELECT value FROM contact_channels WHERE contact_id = $1 AND type = $2 ORDER BY created_at DESC LIMIT 1`,
		contactID, channelType,
	).Scan(&value)
	_ = time.Now() // keep time import used
	return value, err
}
