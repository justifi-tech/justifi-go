//go:build unit
// +build unit

package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestManager_GetToken_FetchesNewToken(t *testing.T) {
	t.Parallel()

	// Mock server that returns a token
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/oauth/token" {
			t.Errorf("Expected path /oauth/token, got %s", r.URL.Path)
		}

		if r.Method != "POST" {
			t.Errorf("Expected POST method, got %s", r.Method)
		}

		if r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type application/json, got %s", r.Header.Get("Content-Type"))
		}

		// Return a mock token response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"access_token": "test_access_token_12345",
			"token_type": "bearer",
			"expires_in": 3600
		}`))
	}))
	defer server.Close()

	manager := NewManager("test_client_id", "test_client_secret", server.URL, server.Client())

	ctx := context.Background()
	token, err := manager.GetToken(ctx)

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if token != "test_access_token_12345" {
		t.Errorf("Expected token 'test_access_token_12345', got %s", token)
	}
}

func TestManager_GetToken_CachesToken(t *testing.T) {
	t.Parallel()

	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"access_token": "cached_token_12345",
			"token_type": "bearer",
			"expires_in": 3600
		}`))
	}))
	defer server.Close()

	manager := NewManager("test_client_id", "test_client_secret", server.URL, server.Client())

	ctx := context.Background()

	// First request
	token1, err := manager.GetToken(ctx)
	if err != nil {
		t.Fatalf("Expected no error on first request, got %v", err)
	}

	// Second request (should use cache)
	token2, err := manager.GetToken(ctx)
	if err != nil {
		t.Fatalf("Expected no error on second request, got %v", err)
	}

	if token1 != token2 {
		t.Errorf("Expected same token from cache, got %s and %s", token1, token2)
	}

	if requestCount != 1 {
		t.Errorf("Expected only 1 HTTP request due to caching, got %d", requestCount)
	}
}

func TestManager_GetToken_RefreshesExpiredToken(t *testing.T) {
	t.Parallel()

	requestCount := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		// Return a token that expires immediately (for testing)
		w.Write([]byte(`{
			"access_token": "short_lived_token",
			"token_type": "bearer",
			"expires_in": 1
		}`))
	}))
	defer server.Close()

	manager := NewManager("test_client_id", "test_client_secret", server.URL, server.Client())

	ctx := context.Background()

	// First request
	_, err := manager.GetToken(ctx)
	if err != nil {
		t.Fatalf("Expected no error on first request, got %v", err)
	}

	// Wait for token to expire (plus buffer time)
	time.Sleep(2 * time.Second)

	// Second request (should fetch new token)
	_, err = manager.GetToken(ctx)
	if err != nil {
		t.Fatalf("Expected no error on second request, got %v", err)
	}

	if requestCount < 2 {
		t.Errorf("Expected at least 2 HTTP requests due to expiration, got %d", requestCount)
	}
}

func TestManager_GetToken_HandlesHTTPError(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
		w.Write([]byte(`{"error": "invalid_client"}`))
	}))
	defer server.Close()

	manager := NewManager("invalid_client_id", "invalid_secret", server.URL, server.Client())

	ctx := context.Background()
	token, err := manager.GetToken(ctx)

	if err == nil {
		t.Fatal("Expected error for invalid credentials")
	}

	if token != "" {
		t.Errorf("Expected empty token on error, got %s", token)
	}

	if !strings.Contains(err.Error(), "token request failed") {
		t.Errorf("Expected token request failure error, got %v", err)
	}
}

func TestManager_GetToken_HandlesInvalidJSON(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`invalid json`))
	}))
	defer server.Close()

	manager := NewManager("test_client_id", "test_client_secret", server.URL, server.Client())

	ctx := context.Background()
	token, err := manager.GetToken(ctx)

	if err == nil {
		t.Fatal("Expected error for invalid JSON")
	}

	if token != "" {
		t.Errorf("Expected empty token on error, got %s", token)
	}

	if !strings.Contains(err.Error(), "failed to decode token response") {
		t.Errorf("Expected JSON decode error, got %v", err)
	}
}

func TestManager_ClearToken(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{
			"access_token": "test_token",
			"expires_in": 3600
		}`))
	}))
	defer server.Close()

	manager := NewManager("test_client_id", "test_client_secret", server.URL, server.Client())

	ctx := context.Background()

	// Fetch initial token
	_, err := manager.GetToken(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Clear the token
	manager.ClearToken()

	// Check that token cache is cleared
	if manager.token != "" {
		t.Error("Expected token to be cleared")
	}

	if !manager.expiresAt.IsZero() {
		t.Error("Expected expiration time to be cleared")
	}
}
