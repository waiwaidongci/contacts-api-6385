package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func createContact(t *testing.T, router http.Handler, body string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, "/contacts", bytes.NewReader([]byte(body)))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body.String())
	}
}

func TestListContactsCombinesSearchAndTag(t *testing.T) {
	router := newTestRouter(t)
	createContact(t, router, `{"name":"Alice","phone":"13800138000","tags":["vip"]}`)
	createContact(t, router, `{"name":"Bob","phone":"13800138001","tags":["vip"]}`)
	createContact(t, router, `{"name":"Alice Smith","phone":"13800138002","tags":["client"]}`)

	req := httptest.NewRequest(http.MethodGet, "/contacts?search=Alice&tag=vip", nil)
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)
	if resp.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data []struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(payload.Data) != 1 || payload.Data[0].Name != "Alice" {
		t.Fatalf("expected only Alice, got %#v", payload.Data)
	}
}
