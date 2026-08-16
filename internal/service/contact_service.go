package service

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"

	"contacts-api/internal/model"
	"contacts-api/internal/repository"
)

var (
	// ErrInvalidName is returned when a contact name is empty.
	ErrInvalidName = errors.New("name is required")
	// ErrInvalidPhone is returned when a phone number is missing or malformed.
	ErrInvalidPhone = errors.New("phone is invalid")
	// ErrInvalidEmail is returned when an email address is malformed.
	ErrInvalidEmail = errors.New("email is invalid")
)

var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9\s-]{6,19}$`)

// ContactInput is the write payload accepted by the service layer.
type ContactInput struct {
	Name            string
	Phone           string
	Email           string
	Company         string
	Position        string
	Notes           string
	Tags            []string
	LastContactedAt *time.Time
}

// ContactService exposes validated contact operations.
type ContactService interface {
	Create(ctx context.Context, input ContactInput) (*model.Contact, error)
	GetByID(ctx context.Context, id int64) (*model.Contact, error)
	Update(ctx context.Context, id int64, input ContactInput) (*model.Contact, error)
	Delete(ctx context.Context, id int64) error
	List(ctx context.Context, filter repository.ContactFilter) ([]model.Contact, int64, error)
}

type contactService struct {
	repo repository.ContactRepository
}

// NewContactService creates a service backed by repo.
func NewContactService(repo repository.ContactRepository) ContactService {
	return &contactService{repo: repo}
}

func (s *contactService) Create(ctx context.Context, input ContactInput) (*model.Contact, error) {
	normalized, err := normalizeAndValidate(input, true)
	if err != nil {
		return nil, err
	}

	now := time.Now().UTC()
	if normalized.LastContactedAt == nil {
		normalized.LastContactedAt = &now
	}

	contact := &model.Contact{
		Name:            normalized.Name,
		Phone:           normalized.Phone,
		Email:           normalized.Email,
		Company:         normalized.Company,
		Position:        normalized.Position,
		Notes:           normalized.Notes,
		Tags:            normalized.Tags,
		LastContactedAt: normalized.LastContactedAt,
	}
	if err := s.repo.Create(ctx, contact); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, contact.ID)
}

func (s *contactService) GetByID(ctx context.Context, id int64) (*model.Contact, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *contactService) Update(ctx context.Context, id int64, input ContactInput) (*model.Contact, error) {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}

	normalized, err := normalizeAndValidate(input, true)
	if err != nil {
		return nil, err
	}

	lastContacted := existing.LastContactedAt
	if normalized.LastContactedAt != nil {
		lastContacted = normalized.LastContactedAt
	}

	existing.Name = normalized.Name
	existing.Phone = normalized.Phone
	existing.Email = normalized.Email
	existing.Company = normalized.Company
	existing.Position = normalized.Position
	existing.Notes = normalized.Notes
	existing.Tags = normalized.Tags
	existing.LastContactedAt = lastContacted

	if err := s.repo.Update(ctx, existing); err != nil {
		return nil, err
	}
	return s.repo.GetByID(ctx, id)
}

func (s *contactService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

func (s *contactService) List(ctx context.Context, filter repository.ContactFilter) ([]model.Contact, int64, error) {
	filter.Search = strings.TrimSpace(filter.Search)
	filter.Tag = strings.TrimSpace(filter.Tag)
	return s.repo.List(ctx, filter)
}

func normalizeAndValidate(input ContactInput, requirePhone bool) (ContactInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		return ContactInput{}, ErrInvalidName
	}

	input.Phone = strings.TrimSpace(input.Phone)
	if input.Phone == "" && requirePhone {
		return ContactInput{}, ErrInvalidPhone
	}
	if input.Phone != "" && !phonePattern.MatchString(input.Phone) {
		return ContactInput{}, ErrInvalidPhone
	}

	input.Email = strings.TrimSpace(input.Email)
	if input.Email != "" {
		parsed, err := mail.ParseAddress(input.Email)
		if err != nil || parsed.Address != input.Email {
			return ContactInput{}, ErrInvalidEmail
		}
	}

	input.Company = strings.TrimSpace(input.Company)
	input.Position = strings.TrimSpace(input.Position)
	input.Notes = strings.TrimSpace(input.Notes)
	input.Tags = normalizeTags(input.Tags)

	if input.LastContactedAt != nil {
		last := input.LastContactedAt.UTC()
		input.LastContactedAt = &last
	}
	return input, nil
}

func normalizeTags(tags []string) []string {
	seen := make(map[string]struct{}, len(tags))
	normalized := make([]string, 0, len(tags))
	for _, tag := range tags {
		value := strings.TrimSpace(tag)
		if value == "" {
			continue
		}
		if _, ok := seen[value]; ok {
			continue
		}
		seen[value] = struct{}{}
		normalized = append(normalized, value)
	}
	return normalized
}

// ErrorMessage returns a user-facing message for known service errors.
func ErrorMessage(err error) string {
	switch {
	case errors.Is(err, ErrInvalidName):
		return "name is required"
	case errors.Is(err, ErrInvalidPhone):
		return "phone must be a valid phone number"
	case errors.Is(err, ErrInvalidEmail):
		return "email must be a valid email address"
	case errors.Is(err, repository.ErrNotFound):
		return "contact not found"
	default:
		return fmt.Sprintf("internal error: %v", err)
	}
}
