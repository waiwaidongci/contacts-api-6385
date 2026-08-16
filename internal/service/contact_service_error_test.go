package service

import (
	"context"
	"errors"
	"testing"

	"contacts-api/internal/repository"
)

func TestContactServiceMissingContactReturnsErrNotFound(t *testing.T) {
	svc := NewContactService(newFakeRepo())

	_, err := svc.GetByID(context.Background(), 404)
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected repository.ErrNotFound, got %v", err)
	}
}

func TestContactServiceUpdateMissingContactReturnsErrNotFound(t *testing.T) {
	svc := NewContactService(newFakeRepo())

	_, err := svc.Update(context.Background(), 404, ContactInput{Name: "Missing", Phone: "13800138000"})
	if !errors.Is(err, repository.ErrNotFound) {
		t.Fatalf("expected repository.ErrNotFound, got %v", err)
	}
}
