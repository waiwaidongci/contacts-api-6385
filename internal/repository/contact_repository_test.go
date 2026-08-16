package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"contacts-api/internal/model"
)

func newTestRepo(t *testing.T) ContactRepository {
	t.Helper()
	db, err := OpenDB(":memory:")
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	})
	return NewContactRepository(db)
}

func TestContactRepositoryCRUDAndSearch(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()

	contact := &model.Contact{
		Name:     "Alice",
		Phone:    "13800138000",
		Email:    "alice@example.com",
		Company:  "ACME",
		Position: "Engineer",
		Tags:     []string{"vip", "client"},
	}
	if err := repo.Create(ctx, contact); err != nil {
		t.Fatalf("Create: %v", err)
	}
	if contact.ID == 0 {
		t.Fatal("expected generated id")
	}

	got, err := repo.GetByID(ctx, contact.ID)
	if err != nil {
		t.Fatalf("GetByID: %v", err)
	}
	if got.Name != "Alice" || len(got.Tags) != 2 {
		t.Fatalf("unexpected contact: %#v", got)
	}

	got.Name = "Alice Smith"
	got.Phone = "13900139000"
	got.Tags = []string{"vip"}
	if err := repo.Update(ctx, got); err != nil {
		t.Fatalf("Update: %v", err)
	}

	searched, total, err := repo.List(ctx, ContactFilter{Search: "Smith", Page: 1, Size: 20})
	if err != nil {
		t.Fatalf("List search: %v", err)
	}
	if total != 1 || len(searched) != 1 || searched[0].Name != "Alice Smith" {
		t.Fatalf("unexpected search result: total=%d contacts=%#v", total, searched)
	}

	if err := repo.Delete(ctx, contact.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	if _, err := repo.GetByID(ctx, contact.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestContactRepositoryTagFilterAndRecentSort(t *testing.T) {
	repo := newTestRepo(t)
	ctx := context.Background()
	old := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	newer := time.Date(2026, 8, 15, 0, 0, 0, 0, time.UTC)

	first := &model.Contact{Name: "Older", Phone: "13800000001", Tags: []string{"team"}, LastContactedAt: &old}
	second := &model.Contact{Name: "Newer", Phone: "13800000002", Tags: []string{"team", "vip"}, LastContactedAt: &newer}
	third := &model.Contact{Name: "Other", Phone: "13800000003", Tags: []string{"client"}}
	for _, contact := range []*model.Contact{first, second, third} {
		if err := repo.Create(ctx, contact); err != nil {
			t.Fatalf("Create %s: %v", contact.Name, err)
		}
	}

	team, total, err := repo.List(ctx, ContactFilter{Tag: "team", Page: 1, Size: 20})
	if err != nil {
		t.Fatalf("List tag: %v", err)
	}
	if total != 2 || len(team) != 2 {
		t.Fatalf("expected 2 team contacts, got total=%d len=%d", total, len(team))
	}
	if team[0].Name != "Newer" || team[1].Name != "Older" {
		t.Fatalf("expected recent sort, got %#v", team)
	}
}
