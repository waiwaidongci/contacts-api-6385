package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestCreateContactDefaultsLastContactedAt(t *testing.T) {
	router := newTestRouter(t)
	body := []byte(`{"name":"No Last Contact","phone":"13800138000"}`)
	req := httptest.NewRequest(http.MethodPost, "/contacts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body.String())
	}

	var payload struct {
		Data struct {
			LastContactedAt time.Time `json:"last_contacted_at"`
		} `json:"data"`
	}
	if err := json.Unmarshal(resp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	if payload.Data.LastContactedAt.Year() < 2020 {
		t.Fatalf("expected LastContactedAt to default to now, got %v", payload.Data.LastContactedAt)
	}
}
