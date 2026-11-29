package contact

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
)

// Repository defines the data access contract for the contact domain.
type Repository interface {
	CreateContact(ctx context.Context, tenantID, name string) (Contact, error)
	ListContacts(ctx context.Context, tenantID string, limit, offset int) ([]Contact, int, error)
	GetContactByID(ctx context.Context, tenantID, id string) (Contact, error)
	DeleteContact(ctx context.Context, tenantID, id string) error

	AddContactChannel(ctx context.Context, contactID, chType, value string) (ContactChannel, error)
	ListContactChannels(ctx context.Context, contactID string) ([]ContactChannel, error)
	DeleteContactChannel(ctx context.Context, contactID, channelID string) error
}

type repository struct {
	db *pgxpool.Pool
}

// NewRepository returns a new postgres-backed Repository.
func NewRepository(db *pgxpool.Pool) Repository {
	return &repository{db: db}
}

func (r *repository) CreateContact(ctx context.Context, tenantID, name string) (Contact, error) {
	var c Contact
	err := r.db.QueryRow(ctx,
		`INSERT INTO contacts (tenant_id, name) VALUES ($1, $2) RETURNING id, tenant_id, name, created_at`,
		tenantID, name,
	).Scan(&c.ID, &c.TenantID, &c.Name, &c.CreatedAt)
	return c, err
}

func (r *repository) ListContacts(ctx context.Context, tenantID string, limit, offset int) ([]Contact, int, error) {
	var total int
	err := r.db.QueryRow(ctx, `SELECT COUNT(*) FROM contacts WHERE tenant_id = $1`, tenantID).Scan(&total)
	if err != nil {
		return nil, 0, err
	}

	rows, err := r.db.Query(ctx,
		`SELECT id, tenant_id, name, created_at FROM contacts WHERE tenant_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`,
		tenantID, limit, offset,
	)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var contacts []Contact
	for rows.Next() {
		var c Contact
		if err := rows.Scan(&c.ID, &c.TenantID, &c.Name, &c.CreatedAt); err != nil {
			return nil, 0, err
		}
		contacts = append(contacts, c)
	}
	return contacts, total, rows.Err()
}

func (r *repository) GetContactByID(ctx context.Context, tenantID, id string) (Contact, error) {
	var c Contact
	err := r.db.QueryRow(ctx,
		`SELECT id, tenant_id, name, created_at FROM contacts WHERE id = $1 AND tenant_id = $2`,
		id, tenantID,
	).Scan(&c.ID, &c.TenantID, &c.Name, &c.CreatedAt)
	return c, err
}

func (r *repository) DeleteContact(ctx context.Context, tenantID, id string) error {
	_, err := r.db.Exec(ctx, `DELETE FROM contacts WHERE id = $1 AND tenant_id = $2`, id, tenantID)
	return err
}

func (r *repository) AddContactChannel(ctx context.Context, contactID, chType, value string) (ContactChannel, error) {
	var ch ContactChannel
	err := r.db.QueryRow(ctx,
		`INSERT INTO contact_channels (contact_id, type, value) VALUES ($1, $2, $3) RETURNING id, contact_id, type, value, confirmed, created_at`,
		contactID, chType, value,
	).Scan(&ch.ID, &ch.ContactID, &ch.Type, &ch.Value, &ch.Confirmed, &ch.CreatedAt)
	return ch, err
}

func (r *repository) ListContactChannels(ctx context.Context, contactID string) ([]ContactChannel, error) {
	rows, err := r.db.Query(ctx,
		`SELECT id, contact_id, type, value, confirmed, created_at FROM contact_channels WHERE contact_id = $1 ORDER BY created_at DESC`,
		contactID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var channels []ContactChannel
	for rows.Next() {
		var ch ContactChannel
		if err := rows.Scan(&ch.ID, &ch.ContactID, &ch.Type, &ch.Value, &ch.Confirmed, &ch.CreatedAt); err != nil {
			return nil, err
		}
		channels = append(channels, ch)
	}
	return channels, rows.Err()
}

func (r *repository) DeleteContactChannel(ctx context.Context, contactID, channelID string) error {
	_, err := r.db.Exec(ctx,
		`DELETE FROM contact_channels WHERE id = $1 AND contact_id = $2`,
		channelID, contactID,
	)
	return err
}
