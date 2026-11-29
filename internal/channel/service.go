package channel

import (
	"context"
	"errors"
	"fmt"

	"github.com/DanielMino19/notifyhub/internal/crypto"
)

var (
	// ErrInvalidType is returned when a channel type is not email, sms or whatsapp.
	ErrInvalidType = errors.New("invalid channel type: must be email, sms, or whatsapp")
	// ErrInvalidCredential is returned when a credential key or value is empty.
	ErrInvalidCredential = errors.New("credential key and value are required")
)

// ValidType reports whether t is a supported channel type.
func ValidType(t string) bool {
	return t == TypeEmail || t == TypeSMS || t == TypeWhatsApp
}

// Service contains the business logic for the channel domain.
type Service struct {
	repo          Repository
	encryptionKey string
}

// NewService returns a new Service.
func NewService(repo Repository, encryptionKey string) *Service {
	return &Service{repo: repo, encryptionKey: encryptionKey}
}

func (s *Service) CreateChannel(ctx context.Context, tenantID, chType string) (Channel, error) {
	if !ValidType(chType) {
		return Channel{}, ErrInvalidType
	}
	return s.repo.CreateChannel(ctx, tenantID, chType)
}

func (s *Service) ListChannels(ctx context.Context, tenantID string, limit, offset int) ([]Channel, int, error) {
	return s.repo.ListChannels(ctx, tenantID, limit, offset)
}

func (s *Service) GetChannelByID(ctx context.Context, tenantID, id string) (Channel, error) {
	return s.repo.GetChannelByID(ctx, tenantID, id)
}

func (s *Service) DeleteChannel(ctx context.Context, tenantID, id string) error {
	return s.repo.DeleteChannel(ctx, tenantID, id)
}

func (s *Service) AddCredential(ctx context.Context, tenantID, channelID, key, plainValue string) (ChannelCredential, error) {
	if key == "" || plainValue == "" {
		return ChannelCredential{}, ErrInvalidCredential
	}
	if _, err := s.repo.GetChannelByID(ctx, tenantID, channelID); err != nil {
		return ChannelCredential{}, fmt.Errorf("channel not found: %w", err)
	}
	encrypted, err := crypto.Encrypt(s.encryptionKey, plainValue)
	if err != nil {
		return ChannelCredential{}, fmt.Errorf("encrypt credential: %w", err)
	}
	return s.repo.AddCredential(ctx, channelID, key, encrypted)
}

// ListCredentials returns credentials with values redacted for security.
func (s *Service) ListCredentials(ctx context.Context, tenantID, channelID string) ([]ChannelCredential, error) {
	if _, err := s.repo.GetChannelByID(ctx, tenantID, channelID); err != nil {
		return nil, fmt.Errorf("channel not found: %w", err)
	}
	creds, err := s.repo.ListCredentials(ctx, channelID)
	if err != nil {
		return nil, err
	}
	// Redact values in list responses — decrypt only on explicit need.
	for i := range creds {
		creds[i].Value = ""
	}
	return creds, nil
}

// GetDecryptedCredentials returns all credentials with decrypted values (used by dispatcher).
func (s *Service) GetDecryptedCredentials(ctx context.Context, channelID string) ([]ChannelCredential, error) {
	creds, err := s.repo.ListCredentials(ctx, channelID)
	if err != nil {
		return nil, err
	}
	for i, cred := range creds {
		plain, err := crypto.Decrypt(s.encryptionKey, cred.Value)
		if err != nil {
			return nil, fmt.Errorf("decrypt credential %s: %w", cred.ID, err)
		}
		creds[i].Value = plain
	}
	return creds, nil
}

func (s *Service) DeleteCredential(ctx context.Context, tenantID, channelID, credID string) error {
	if _, err := s.repo.GetChannelByID(ctx, tenantID, channelID); err != nil {
		return fmt.Errorf("channel not found: %w", err)
	}
	return s.repo.DeleteCredential(ctx, channelID, credID)
}
