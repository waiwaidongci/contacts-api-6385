package service

import (
	"context"
	"testing"
)

func TestServiceCreateEmptyTagsRemainEmptySlice(t *testing.T) {
	svc := NewContactService(newFakeRepo())

	contact, err := svc.Create(context.Background(), ContactInput{
		Name:  "No Tags",
		Phone: "13800138000",
		Tags:  []string{},
	})
	if err != nil {
		t.Fatalf("Create returned error: %v", err)
	}
	if contact.Tags == nil {
		t.Fatal("expected Tags to be an empty slice, not nil")
	}
}
