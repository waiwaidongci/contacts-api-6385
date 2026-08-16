package repository

import (
	"context"
	"testing"

	"contacts-api/internal/model"
)

func TestRepositoryListCombinesSearchAndTag(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()

	for _, contact := range []*model.Contact{
		{Name: "Alice", Phone: "13800138000", Tags: []string{"vip"}},
		{Name: "Bob", Phone: "13800138001", Tags: []string{"vip"}},
		{Name: "Alice Smith", Phone: "13800138002", Tags: []string{"client"}},
	} {
		if err := repo.Create(ctx, contact); err != nil {
			t.Fatalf("Create %s: %v", contact.Name, err)
		}
	}

	contacts, total, err := repo.List(ctx, ContactFilter{Search: "Alice", Tag: "vip", Page: 1, Size: 20})
	if err != nil {
		t.Fatalf("List returned error: %v", err)
	}
	if total != 1 || len(contacts) != 1 || contacts[0].Name != "Alice" {
		t.Fatalf("expected only Alice, got total=%d contacts=%#v", total, contacts)
	}
}
