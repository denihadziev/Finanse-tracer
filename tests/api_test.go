package tests

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"finance-tracker/internal/config"
	"finance-tracker/internal/models"
	"finance-tracker/internal/server"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

func setupTestRouter(t *testing.T) http.Handler {
	t.Helper()

	db, err := gorm.Open(sqlite.Open("file::memory:?cache=shared"), &gorm.Config{})
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	if err := db.AutoMigrate(&models.User{}, &models.Category{}, &models.Transaction{}); err != nil {
		t.Fatalf("failed to migrate: %v", err)
	}

	cfg := config.Config{
		HTTPPort:      "8080",
		DatabaseURL:   "sqlite",
		JWTSecret:     "test-secret",
		TokenTTLHours: 24,
	}
	return server.NewRouter(db, cfg)
}

func TestAuthAndProtectedFlow(t *testing.T) {
	router := setupTestRouter(t)

	registerBody := map[string]string{
		"email":    "user@example.com",
		"password": "secret123",
	}
	registerRec := performJSONRequest(t, router, http.MethodPost, "/auth/register", registerBody, "")
	if registerRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", registerRec.Code, registerRec.Body.String())
	}

	loginRec := performJSONRequest(t, router, http.MethodPost, "/auth/login", registerBody, "")
	if loginRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", loginRec.Code, loginRec.Body.String())
	}

	var loginResp struct {
		Token string `json:"token"`
	}
	if err := json.Unmarshal(loginRec.Body.Bytes(), &loginResp); err != nil {
		t.Fatalf("failed to decode login response: %v", err)
	}
	if loginResp.Token == "" {
		t.Fatal("expected token in login response")
	}

	categoryRec := performJSONRequest(t, router, http.MethodPost, "/categories", map[string]string{
		"name": "Salary",
		"type": "income",
	}, loginResp.Token)
	if categoryRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", categoryRec.Code, categoryRec.Body.String())
	}

	var categoryResp struct {
		ID uint `json:"id"`
	}
	if err := json.Unmarshal(categoryRec.Body.Bytes(), &categoryResp); err != nil {
		t.Fatalf("failed to decode category response: %v", err)
	}

	transactionRec := performJSONRequest(t, router, http.MethodPost, "/transactions", map[string]any{
		"amount":           120000,
		"category_id":      categoryResp.ID,
		"type":             "income",
		"description":      "May salary",
		"transaction_date": time.Now().UTC().Format(time.RFC3339),
	}, loginResp.Token)
	if transactionRec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d, body=%s", transactionRec.Code, transactionRec.Body.String())
	}

	analyticsRec := performJSONRequest(t, router, http.MethodGet, "/analytics", nil, loginResp.Token)
	if analyticsRec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d, body=%s", analyticsRec.Code, analyticsRec.Body.String())
	}
}

func performJSONRequest(t *testing.T, router http.Handler, method, path string, body any, token string) *httptest.ResponseRecorder {
	t.Helper()

	var payload []byte
	var err error
	if body != nil {
		payload, err = json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, bytes.NewReader(payload))
	req.Header.Set("Content-Type", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}

	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	return rec
}
