package service

import (
	"context"
	"errors"
	"testing"

	"contacts-api/internal/model"
	"contacts-api/internal/repository"
)

type contextAwareRepo struct {
	*fakeRepo
}

func (r *contextAwareRepo) List(ctx context.Context, filter repository.ContactFilter) ([]model.Contact, int64, error) {
	if err := ctx.Err(); err != nil {
		return nil, 0, err
	}
	return r.fakeRepo.List(ctx, filter)
}

func TestContactServiceListPropagatesRequestContext(t *testing.T) {
	svc := NewContactService(&contextAwareRepo{fakeRepo: newFakeRepo()})

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, _, err := svc.List(ctx, repository.ContactFilter{Page: 1, Size: 20})
	if !errors.Is(err, context.Canceled) {
		t.Fatalf("expected context cancellation to propagate, got %v", err)
	}
}
