//go:build unit
// +build unit

package justifi

import (
	"net/http"
	"os"
	"testing"
	"time"
)

func TestNew(t *testing.T) {
	t.Parallel()

	clientID := "test_client_id"
	secretToken := "test_secret_token"

	client := New(clientID, secretToken)

	if client == nil {
		t.Fatal("Expected client to be created, got nil")
	}

	// Verify client was created (sensitive fields should not be accessible)
	if client.authManager == nil {
		t.Error("Expected auth manager to be initialized")
	}

	if client.httpWrapper == nil {
		t.Error("Expected http wrapper to be initialized")
	}
}

func TestNewWithHTTPClient(t *testing.T) {
	t.Parallel()

	clientID := "test_client_id"
	secretToken := "test_secret_token"
	customHTTPClient := &http.Client{
		Timeout: 30 * time.Second,
	}

	client := NewWithHTTPClient(clientID, secretToken, customHTTPClient)

	if client == nil {
		t.Fatal("Expected client to be created, got nil")
	}

	// Verify client was created with custom HTTP client (sensitive fields should not be accessible)
	if client.authManager == nil {
		t.Error("Expected auth manager to be initialized")
	}

	if client.httpWrapper == nil {
		t.Error("Expected http wrapper to be initialized")
	}
}

func TestNewFromEnv_Success(t *testing.T) {
	t.Parallel()

	// Set environment variables
	originalClientID := os.Getenv("JUSTIFI_CLIENT_ID")
	originalSecretToken := os.Getenv("JUSTIFI_SECRET_TOKEN")

	defer func() {
		// Restore original values
		os.Setenv("JUSTIFI_CLIENT_ID", originalClientID)
		os.Setenv("JUSTIFI_SECRET_TOKEN", originalSecretToken)
	}()

	testClientID := "test_client_id"
	testSecretToken := "test_secret_token"

	os.Setenv("JUSTIFI_CLIENT_ID", testClientID)
	os.Setenv("JUSTIFI_SECRET_TOKEN", testSecretToken)

	client, err := NewFromEnv()

	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if client == nil {
		t.Fatal("Expected client to be created, got nil")
	}

	// Verify client was created from environment (sensitive fields should not be accessible)
	if client.authManager == nil {
		t.Error("Expected auth manager to be initialized")
	}

	if client.httpWrapper == nil {
		t.Error("Expected http wrapper to be initialized")
	}
}

func TestNewFromEnv_MissingClientID(t *testing.T) {
	t.Parallel()

	// Save and unset environment variables
	originalClientID := os.Getenv("JUSTIFI_CLIENT_ID")
	originalSecretToken := os.Getenv("JUSTIFI_SECRET_TOKEN")

	defer func() {
		// Restore original values
		os.Setenv("JUSTIFI_CLIENT_ID", originalClientID)
		os.Setenv("JUSTIFI_SECRET_TOKEN", originalSecretToken)
	}()

	os.Unsetenv("JUSTIFI_CLIENT_ID")
	os.Setenv("JUSTIFI_SECRET_TOKEN", "test_secret_token")

	client, err := NewFromEnv()

	if err != ErrMissingClientID {
		t.Errorf("Expected ErrMissingClientID, got %v", err)
	}

	if client != nil {
		t.Error("Expected client to be nil when missing client ID")
	}
}

func TestNewFromEnv_MissingSecretToken(t *testing.T) {
	t.Parallel()

	// Save and unset environment variables
	originalClientID := os.Getenv("JUSTIFI_CLIENT_ID")
	originalSecretToken := os.Getenv("JUSTIFI_SECRET_TOKEN")

	defer func() {
		// Restore original values
		os.Setenv("JUSTIFI_CLIENT_ID", originalClientID)
		os.Setenv("JUSTIFI_SECRET_TOKEN", originalSecretToken)
	}()

	os.Setenv("JUSTIFI_CLIENT_ID", "test_client_id")
	os.Unsetenv("JUSTIFI_SECRET_TOKEN")

	client, err := NewFromEnv()

	if err != ErrMissingSecretToken {
		t.Errorf("Expected ErrMissingSecretToken, got %v", err)
	}

	if client != nil {
		t.Error("Expected client to be nil when missing secret token")
	}
}

func TestClient_Payment(t *testing.T) {
	t.Parallel()

	client := New("test_client_id", "test_secret_token")
	paymentService := client.Payment()

	if paymentService == nil {
		t.Fatal("Expected payment service to be created, got nil")
	}

	if paymentService.client != client {
		t.Error("Expected payment service to reference the client")
	}
}
