package handler_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"contacts-api/internal/handler"
	"contacts-api/internal/repository"
	"contacts-api/internal/service"
)

func newTestRouter(t *testing.T) http.Handler {
	t.Helper()
	gin.SetMode(gin.TestMode)

	db, err := repository.OpenDB(":memory:")
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
	})

	repo := repository.NewContactRepository(db)
	svc := service.NewContactService(repo)
	contactHandler := handler.NewContactHandler(svc)

	engine := gin.New()
	engine.GET("/contacts", contactHandler.List)
	engine.POST("/contacts", contactHandler.Create)
	return engine
}

func TestCreateAndListContact(t *testing.T) {
	router := newTestRouter(t)
	body := []byte(`{"name":"Alice","phone":"13800138000","email":"alice@example.com","tags":["vip"]}`)
	req := httptest.NewRequest(http.MethodPost, "/contacts", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	resp := httptest.NewRecorder()
	router.ServeHTTP(resp, req)

	if resp.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d: %s", resp.Code, resp.Body.String())
	}

	listReq := httptest.NewRequest(http.MethodGet, "/contacts?search=Alice", nil)
	listResp := httptest.NewRecorder()
	router.ServeHTTP(listResp, listReq)
	if listResp.Code != http.StatusOK {
		t.Fatalf("expected list 200, got %d: %s", listResp.Code, listResp.Body.String())
	}

	var payload struct {
		Data []struct {
			Name string `json:"name"`
		} `json:"data"`
	}
	if err := json.Unmarshal(listResp.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode list response: %v", err)
	}
	if len(payload.Data) != 1 || payload.Data[0].Name != "Alice" {
		t.Fatalf("unexpected list data: %#v", payload.Data)
	}
}
