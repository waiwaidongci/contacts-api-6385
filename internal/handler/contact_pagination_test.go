package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func seedContacts(t *testing.T, router http.Handler, count int) {
	t.Helper()
	for i := 1; i <= count; i++ {
		body := []byte(`{"name":"Contact ` + string(rune('0'+i)) + `","phone":"1380000000` + string(rune('0'+i)) + `"}`)
		req := httptest.NewRequest(http.MethodPost, "/contacts", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		resp := httptest.NewRecorder()
		router.ServeHTTP(resp, req)
		if resp.Code != http.StatusCreated {
			t.Fatalf("seed contact %d: expected 201, got %d: %s", i, resp.Code, resp.Body.String())
		}
	}
}

func listContacts(t *testing.T, router http.Handler, query string) (data []map[string]any, pagination map[string]any) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/contacts?"+query, nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("list contacts: expected 200, got %d: %s", resp.Code, resp.Body.String())
	}
	var payload struct {
		Data       []map[string]any `json:"data"`
		Pagination map[string]any   `json:"pagination"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	return payload.Data, payload.Pagination
}

func TestListContactsSecondPage(t *testing.T) {
	router := newTestRouter(t)
	seedContacts(t, router, 5)

	data, pagination := listContacts(t, router, "page=2&page_size=2&sort=created_at")
	if len(data) != 2 {
		t.Fatalf("expected 2 contacts on page 2, got %d", len(data))
	}
	if got := pagination["total"]; got != float64(5) {
		t.Fatalf("expected total=5, got %v", got)
	}
	if got := pagination["total_pages"]; got != float64(3) {
		t.Fatalf("expected total_pages=3, got %v", got)
	}
}

func TestListContactsDefaultPage(t *testing.T) {
	router := newTestRouter(t)
	seedContacts(t, router, 3)

	data, pagination := listContacts(t, router, "page_size=2")
	if len(data) != 2 {
		t.Fatalf("expected default first page to return 2 contacts, got %d", len(data))
	}
	if got := pagination["page"]; got != float64(1) {
		t.Fatalf("expected page=1, got %v", got)
	}
}
