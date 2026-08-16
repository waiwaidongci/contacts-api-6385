package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"contacts-api/internal/model"
	"contacts-api/internal/repository"
)

type fakeRepo struct {
	store map[int64]*model.Contact
	seq   int64
}

func newFakeRepo() *fakeRepo {
	return &fakeRepo{store: make(map[int64]*model.Contact)}
}

func (f *fakeRepo) Create(_ context.Context, contact *model.Contact) error {
	f.seq++
	contact.ID = f.seq
	copy := *contact
	f.store[contact.ID] = &copy
	return nil
}

func (f *fakeRepo) GetByID(_ context.Context, id int64) (*model.Contact, error) {
	contact, ok := f.store[id]
	if !ok {
		return nil, repository.ErrNotFound
	}
	copy := *contact
	return &copy, nil
}

func (f *fakeRepo) Update(_ context.Context, contact *model.Contact) error {
	if _, ok := f.store[contact.ID]; !ok {
		return repository.ErrNotFound
	}
	copy := *contact
	f.store[contact.ID] = &copy
	return nil
}

func (f *fakeRepo) Delete(_ context.Context, id int64) error {
	if _, ok := f.store[id]; !ok {
		return repository.ErrNotFound
	}
	delete(f.store, id)
	return nil
}

func (f *fakeRepo) List(_ context.Context, _ repository.ContactFilter) ([]model.Contact, int64, error) {
	contacts := make([]model.Contact, 0, len(f.store))
	for _, contact := range f.store {
		contacts = append(contacts, *contact)
	}
	return contacts, int64(len(contacts)), nil
}

func TestContactServiceCreateValidatesAndDefaultsLastContact(t *testing.T) {
	repo := newFakeRepo()
	svc := NewContactService(repo)

	contact, err := svc.Create(context.Background(), ContactInput{
		Name:  "  张三  ",
		Phone: "+86 138-0013-8000",
		Email: "zhangsan@example.com",
		Tags:  []string{" 客户 ", "客户", "VIP"},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if contact.ID != 1 {
		t.Fatalf("expected id 1, got %d", contact.ID)
	}
	if contact.Name != "张三" {
		t.Fatalf("expected trimmed name, got %q", contact.Name)
	}
	if len(contact.Tags) != 2 {
		t.Fatalf("expected deduplicated tags, got %#v", contact.Tags)
	}
	if contact.LastContactedAt == nil {
		t.Fatal("expected LastContactedAt to default to now")
	}
}

func TestContactServiceValidation(t *testing.T) {
	svc := NewContactService(newFakeRepo())
	tests := []struct {
		name    string
		input   ContactInput
		wantErr error
	}{
		{name: "empty name", input: ContactInput{Name: "", Phone: "13800138000"}, wantErr: ErrInvalidName},
		{name: "missing phone", input: ContactInput{Name: "张三"}, wantErr: ErrInvalidPhone},
		{name: "bad phone", input: ContactInput{Name: "张三", Phone: "abc"}, wantErr: ErrInvalidPhone},
		{name: "bad email", input: ContactInput{Name: "张三", Phone: "13800138000", Email: "not-an-email"}, wantErr: ErrInvalidEmail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := svc.Create(context.Background(), tt.input)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("expected %v, got %v", tt.wantErr, err)
			}
		})
	}
}

func TestContactServiceUpdatePreservesLastContactedAtWhenOmitted(t *testing.T) {
	repo := newFakeRepo()
	svc := NewContactService(repo)
	created := time.Date(2026, 8, 15, 10, 0, 0, 0, time.UTC)

	contact, err := svc.Create(context.Background(), ContactInput{
		Name:            "李四",
		Phone:           "13900139000",
		LastContactedAt: &created,
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}

	updated, err := svc.Update(context.Background(), contact.ID, ContactInput{
		Name:  "李四",
		Phone: "13900139000",
		Email: "lisi@example.com",
	})
	if err != nil {
		t.Fatalf("Update returned error: %v", err)
	}
	if updated.LastContactedAt == nil || !updated.LastContactedAt.Equal(created) {
		t.Fatalf("expected last contacted time to be preserved, got %v", updated.LastContactedAt)
	}
}
