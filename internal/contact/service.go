package contact

import "context"

// Service contains the business logic for the contact domain.
type Service struct {
	repo Repository
}

// NewService returns a new Service.
func NewService(repo Repository) *Service {
	return &Service{repo: repo}
}

func (s *Service) CreateContact(ctx context.Context, tenantID, name string) (Contact, error) {
	return s.repo.CreateContact(ctx, tenantID, name)
}

func (s *Service) ListContacts(ctx context.Context, tenantID string, limit, offset int) ([]Contact, int, error) {
	return s.repo.ListContacts(ctx, tenantID, limit, offset)
}

func (s *Service) GetContactByID(ctx context.Context, tenantID, id string) (Contact, error) {
	return s.repo.GetContactByID(ctx, tenantID, id)
}

func (s *Service) DeleteContact(ctx context.Context, tenantID, id string) error {
	return s.repo.DeleteContact(ctx, tenantID, id)
}

func (s *Service) AddContactChannel(ctx context.Context, contactID, chType, value string) (ContactChannel, error) {
	return s.repo.AddContactChannel(ctx, contactID, chType, value)
}

func (s *Service) ListContactChannels(ctx context.Context, contactID string) ([]ContactChannel, error) {
	return s.repo.ListContactChannels(ctx, contactID)
}

func (s *Service) DeleteContactChannel(ctx context.Context, contactID, channelID string) error {
	return s.repo.DeleteContactChannel(ctx, contactID, channelID)
}
