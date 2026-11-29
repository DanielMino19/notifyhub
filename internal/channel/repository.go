package channel

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access contract for the channel domain.
type Repository interface {
	CreateChannel(ctx context.Context, tenantID, chType string) (Channel, error)
	ListChannels(ctx context.Context, tenantID string, limit, offset int) ([]Channel, int, error)
	GetChannelByID(ctx context.Context, tenantID, id string) (Channel, error)
	DeleteChannel(ctx context.Context, tenantID, id string) error

	AddCredential(ctx context.Context, channelID, key, encryptedValue string) (ChannelCredential, error)
	ListCredentials(ctx context.Context, channelID string) ([]ChannelCredential, error)
	DeleteCredential(ctx context.Context, channelID, credID string) error
}

type repository struct {
	db *pgxpool.Pool
}

// NewRepository returns a new postgres-backed Repository.
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) CreateChannel(ctx context.Context, tenantID, chType string) (Channel, error) {
	var ch Channel
	err := r.db.QueryRow(ctx,
		`INSERT INTO channels (tenant_id, type) VALUES ($1, $2) RETURNING id, tenant_id, type, active, created_at`,
		tenantID, chType,
	).Scan(&ch.ID, &ch.TenantID, &ch.Type, &ch.Active, &ch.CreatedAt)
	return ch, err
}

func (r *repository) ListChannels(ctx context.Context, tenantID string, limit, offset int) ([]Channel, int, error) {
	var total int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM channels WHERE tenant_id = $1`, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, type, active, created_at FROM channels WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var channels []Channel
	for rows.Next() {
		var ch Channel
		if err := rows.Scan(&ch.ID, &ch.TenantID, &ch.Type, &ch.Active, &ch.CreatedAt); err != nil {
			return nil, 0, err
		}
		channels = append(channels, ch)
	}
	return channels, total, rows.Err()
}

func (r *repository) GetChannelByID(ctx context.Context, tenantID, id string) (Channel, error) {
	var ch Channel
	err := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, type, active, created_at FROM channels WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	).Scan(&ch.ID, &ch.TenantID, &ch.Type, &ch.Active, &ch.CreatedAt)
	return ch, err
}

func (r *repository) DeleteChannel(ctx context.Context, tenantID, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM channels WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

func (r *repository) AddCredential(ctx context.Context, channelID, key, encryptedValue string) (ChannelCredential, error) {
	var cred ChannelCredential
	err := r.db.QueryRow(ctx,
		`INSERT INTO channel_credentials (channel_id, key, value) VALUES ($1, $2, $3) RETURNING id, channel_id, key, value`,
		channelID, key, encryptedValue,
	).Scan(&cred.ID, &cred.ChannelID, &cred.Key, &cred.Value)
	return cred, err
}

func (r *repository) ListCredentials(ctx context.Context, channelID string) ([]ChannelCredential, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, channel_id, key, value FROM channel_credentials WHERE channel_id = $1`,
		channelID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var creds []ChannelCredential
	for rows.Next() {
		var cred ChannelCredential
		if err := rows.Scan(&cred.ID, &cred.ChannelID, &cred.Key, &cred.Value); err != nil {
			return nil, err
		}
		creds = append(creds, cred)
	}
	return creds, rows.Err()
}

func (r *repository) DeleteCredential(ctx context.Context, channelID, credID string) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM channel_credentials WHERE id = $1 AND channel_id = $2`,
		credID, channelID,
	)
	return err
}
