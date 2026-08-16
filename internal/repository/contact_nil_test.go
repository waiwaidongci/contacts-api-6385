package repository

import (
	"context"
	"testing"
	"time"

	"contacts-api/internal/model"
)

func TestRepositoryCreateDefaultsNilLastContactedAt(t *testing.T) {
	repo := newTestRepo(t)
	contact := &model.Contact{Name: "No Last Contact", Phone: "13800138000"}

	if err := repo.Create(context.Background(), contact); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if contact.LastContactedAt == nil {
		t.Fatal("expected LastContactedAt to default to now")
	}
	if contact.LastContactedAt.Before(time.Now().Add(-time.Minute)) {
		t.Fatalf("expected recent LastContactedAt, got %v", contact.LastContactedAt)
	}
}

func TestRepositoryCreateEmptyTagsRemainEmptySlice(t *testing.T) {
	repo := newTestRepo(t)
	contact := &model.Contact{Name: "No Tags", Phone: "13800138000", Tags: []string{}}

	if err := repo.Create(context.Background(), contact); err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	got, err := repo.GetByID(context.Background(), contact.ID)
	if err != nil {
		t.Fatalf("GetByID returned error: %v", err)
	}
	if got.Tags == nil {
		t.Fatal("expected Tags to be an empty slice, not nil")
	}
}
