// Package auth provides OAuth token management for the JustiFi API.
//
// This package handles automatic token fetching, caching, and refresh
// for JustiFi API authentication. It implements thread-safe token
// management with automatic expiration handling.
package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

// TokenResponse represents the OAuth token response from JustiFi
type TokenResponse struct {
	AccessToken string `json:"access_token"`
	TokenType   string `json:"token_type,omitempty"`
	ExpiresIn   int64  `json:"expires_in,omitempty"`
}

// Manager handles OAuth token management and caching
type Manager struct {
	clientID     string
	clientSecret string
	baseURL      string
	httpClient   *http.Client

	// Token caching
	mutex     sync.RWMutex
	token     string
	expiresAt time.Time
}

// NewManager creates a new auth manager
func NewManager(clientID, clientSecret, baseURL string, httpClient *http.Client) *Manager {
	return &Manager{
		clientID:     clientID,
		clientSecret: clientSecret,
		baseURL:      baseURL,
		httpClient:   httpClient,
	}
}

// GetToken returns a valid access token, fetching a new one if needed
func (m *Manager) GetToken(ctx context.Context) (string, error) {
	m.mutex.RLock()
	if m.token != "" && time.Now().Before(m.expiresAt) {
		token := m.token
		m.mutex.RUnlock()
		return token, nil
	}
	m.mutex.RUnlock()

	return m.fetchNewToken(ctx)
}

// fetchNewToken fetches a new OAuth token from the JustiFi API
func (m *Manager) fetchNewToken(ctx context.Context) (string, error) {
	m.mutex.Lock()
	defer m.mutex.Unlock()

	// Double-check pattern: another goroutine might have fetched the token
	if m.token != "" && time.Now().Before(m.expiresAt) {
		return m.token, nil
	}

	tokenRequest := map[string]string{
		"client_id":     m.clientID,
		"client_secret": m.clientSecret,
	}

	jsonData, err := json.Marshal(tokenRequest)
	if err != nil {
		return "", fmt.Errorf("failed to marshal token request: %w", err)
	}

	url := fmt.Sprintf("%s/oauth/token", m.baseURL)
	req, err := http.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	if err != nil {
		return "", fmt.Errorf("failed to create token request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := m.httpClient.Do(req)
	if err != nil {
		return "", fmt.Errorf("failed to fetch token: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("token request failed with status %d", resp.StatusCode)
	}

	var tokenResp TokenResponse
	if err := json.NewDecoder(resp.Body).Decode(&tokenResp); err != nil {
		return "", fmt.Errorf("failed to decode token response: %w", err)
	}

	// Cache the token with a buffer time before expiration
	m.token = tokenResp.AccessToken
	if tokenResp.ExpiresIn > 0 {
		// Refresh token 5 minutes before it expires
		expirationBuffer := time.Duration(5) * time.Minute
		m.expiresAt = time.Now().Add(time.Duration(tokenResp.ExpiresIn)*time.Second - expirationBuffer)
	} else {
		// Default to 1 hour if no expiration is provided
		m.expiresAt = time.Now().Add(55 * time.Minute)
	}

	return m.token, nil
}

// ClearToken clears the cached token (useful for testing or error recovery)
func (m *Manager) ClearToken() {
	m.mutex.Lock()
	defer m.mutex.Unlock()
	m.token = ""
	m.expiresAt = time.Time{}
}
