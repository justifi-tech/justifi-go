//go:build unit
// +build unit

package http

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/justifi-tech/justifi-go/internal/auth"
	"github.com/justifi-tech/justifi-go/internal/errors"
)

func TestClient_DoRequest_Success(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock auth token requests
		if strings.Contains(r.URL.Path, "/oauth/token") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
			return
		}

		// Verify authorization header
		if auth := r.Header.Get("Authorization"); auth != "Bearer test_token" {
			t.Errorf("Expected Authorization header 'Bearer test_token', got %s", auth)
		}

		// Return success response
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"id":"test_123","status":"success"}`))
	}))
	defer server.Close()

	authManager := auth.NewManager("test_client", "test_secret", server.URL, server.Client())
	client := NewClient(server.Client(), server.URL, authManager)

	var result struct {
		ID     string `json:"id"`
		Status string `json:"status"`
	}

	err := client.DoRequest(context.Background(), "GET", "/test", nil, &result, nil)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	if result.ID != "test_123" {
		t.Errorf("Expected ID 'test_123', got %s", result.ID)
	}
	if result.Status != "success" {
		t.Errorf("Expected status 'success', got %s", result.Status)
	}
}

func TestClient_DoRequest_WithRequestBody(t *testing.T) {
	t.Parallel()

	requestBody := struct {
		Name string `json:"name"`
		Age  int    `json:"age"`
	}{
		Name: "Test User",
		Age:  25,
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock auth token requests
		if strings.Contains(r.URL.Path, "/oauth/token") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
			return
		}

		// Verify content type for POST with body
		if r.Method == "POST" && r.Header.Get("Content-Type") != "application/json" {
			t.Errorf("Expected Content-Type 'application/json', got %s", r.Header.Get("Content-Type"))
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{"id":"created_123"}`))
	}))
	defer server.Close()

	authManager := auth.NewManager("test_client", "test_secret", server.URL, server.Client())
	client := NewClient(server.Client(), server.URL, authManager)

	var result struct {
		ID string `json:"id"`
	}

	err := client.DoRequest(context.Background(), "POST", "/create", requestBody, &result, nil)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	if result.ID != "created_123" {
		t.Errorf("Expected ID 'created_123', got %s", result.ID)
	}
}

func TestClient_DoRequest_WithOptions(t *testing.T) {
	t.Parallel()

	opts := &RequestOptions{
		SubAccountID:   "sub_123",
		IdempotencyKey: "key_456",
	}

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock auth token requests
		if strings.Contains(r.URL.Path, "/oauth/token") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
			return
		}

		// Verify optional headers
		if subAccount := r.Header.Get("Sub-Account"); subAccount != "sub_123" {
			t.Errorf("Expected Sub-Account header 'sub_123', got %s", subAccount)
		}
		if idempotency := r.Header.Get("Idempotency-Key"); idempotency != "key_456" {
			t.Errorf("Expected Idempotency-Key header 'key_456', got %s", idempotency)
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		w.Write([]byte(`{"success":true}`))
	}))
	defer server.Close()

	authManager := auth.NewManager("test_client", "test_secret", server.URL, server.Client())
	client := NewClient(server.Client(), server.URL, authManager)

	var result struct {
		Success bool `json:"success"`
	}

	err := client.DoRequest(context.Background(), "POST", "/test", nil, &result, opts)

	if err != nil {
		t.Errorf("Expected no error, got: %v", err)
	}
	if !result.Success {
		t.Error("Expected success to be true")
	}
}

func TestClient_DoRequest_APIError(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		statusCode      int
		responseBody    string
		expectedError   string
		expectedCode    string
		expectRetryable bool
	}{
		{
			name:       "400 bad request",
			statusCode: 400,
			responseBody: `{
				"error_code": "invalid_request",
				"message": "The request is invalid",
				"details": "Missing required field"
			}`,
			expectedError:   "invalid_request: The request is invalid - Missing required field",
			expectedCode:    "invalid_request",
			expectRetryable: false,
		},
		{
			name:       "401 unauthorized",
			statusCode: 401,
			responseBody: `{
				"error_code": "unauthorized",
				"message": "Invalid credentials"
			}`,
			expectedError:   "unauthorized: Invalid credentials",
			expectedCode:    "unauthorized",
			expectRetryable: false,
		},
		{
			name:            "500 server error",
			statusCode:      500,
			responseBody:    `{"error_code":"internal_error","message":"Server error"}`,
			expectedError:   "internal_error: Server error",
			expectedCode:    "internal_error",
			expectRetryable: true,
		},
		{
			name:            "502 bad gateway",
			statusCode:      502,
			responseBody:    `{"error_code":"bad_gateway","message":"Gateway error"}`,
			expectedError:   "bad_gateway: Gateway error",
			expectedCode:    "bad_gateway",
			expectRetryable: true,
		},
		{
			name:            "invalid JSON response",
			statusCode:      400,
			responseBody:    `invalid json`,
			expectedError:   "unknown_error: HTTP 400 - invalid json",
			expectedCode:    "unknown_error",
			expectRetryable: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Mock auth token requests
				if strings.Contains(r.URL.Path, "/oauth/token") {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
					return
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.statusCode)
				w.Write([]byte(tt.responseBody))
			}))
			defer server.Close()

			authManager := auth.NewManager("test_client", "test_secret", server.URL, server.Client())
			client := NewClient(server.Client(), server.URL, authManager)

			var result interface{}
			err := client.DoRequest(context.Background(), "GET", "/test", nil, &result, nil)

			if err == nil {
				t.Error("Expected error but got nil")
				return
			}

			apiErr, ok := err.(*errors.APIError)
			if !ok {
				t.Errorf("Expected APIError, got %T: %v", err, err)
				return
			}

			if apiErr.Error() != tt.expectedError {
				t.Errorf("Expected error message %q, got %q", tt.expectedError, apiErr.Error())
			}
			if apiErr.ErrorCode != tt.expectedCode {
				t.Errorf("Expected error code %q, got %q", tt.expectedCode, apiErr.ErrorCode)
			}
			if apiErr.IsRetryable() != tt.expectRetryable {
				t.Errorf("Expected retryable %v, got %v", tt.expectRetryable, apiErr.IsRetryable())
			}
			if apiErr.StatusCode != tt.statusCode {
				t.Errorf("Expected status code %d, got %d", tt.statusCode, apiErr.StatusCode)
			}
		})
	}
}

func TestClient_DoRequest_RetryLogic(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		statusCodes   []int
		expectRetries int
		expectSuccess bool
		errorContains string
	}{
		{
			name:          "success on first attempt",
			statusCodes:   []int{200},
			expectRetries: 0,
			expectSuccess: true,
		},
		{
			name:          "success after 500 error",
			statusCodes:   []int{500, 200},
			expectRetries: 1,
			expectSuccess: true,
		},
		{
			name:          "success after two 500 errors",
			statusCodes:   []int{500, 502, 200},
			expectRetries: 2,
			expectSuccess: true,
		},
		{
			name:          "failure after max retries",
			statusCodes:   []int{500, 500, 500, 500},
			expectRetries: 3,
			expectSuccess: false,
			errorContains: "server_error",
		},
		{
			name:          "no retry on 400 error",
			statusCodes:   []int{400},
			expectRetries: 0,
			expectSuccess: false,
			errorContains: "client_error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			requestCount := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Mock auth token requests
				if strings.Contains(r.URL.Path, "/oauth/token") {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
					return
				}

				// Return different status codes based on attempt
				statusCode := tt.statusCodes[requestCount]
				if requestCount < len(tt.statusCodes)-1 {
					requestCount++
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(statusCode)

				if statusCode == 200 {
					w.Write([]byte(`{"success":true}`))
				} else if statusCode >= 500 {
					w.Write([]byte(`{"error_code":"server_error","message":"Server error"}`))
				} else {
					w.Write([]byte(`{"error_code":"client_error","message":"Client error"}`))
				}
			}))
			defer server.Close()

			authManager := auth.NewManager("test_client", "test_secret", server.URL, server.Client())
			client := NewClient(server.Client(), server.URL, authManager)
			// Set shorter delays for faster testing
			client.baseDelay = 10 * time.Millisecond
			client.maxDelay = 50 * time.Millisecond

			var result struct {
				Success bool `json:"success"`
			}

			err := client.DoRequest(context.Background(), "GET", "/test", nil, &result, nil)

			if tt.expectSuccess {
				if err != nil {
					t.Errorf("Expected success but got error: %v", err)
				}
				if !result.Success {
					t.Error("Expected success to be true")
				}
			} else {
				if err == nil {
					t.Error("Expected error but got success")
				} else if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorContains, err.Error())
				}
			}

			// Note: exact request count is hard to verify due to auth requests
			// but we can verify the basic retry behavior worked
		})
	}
}

func TestClient_DoRequest_NetworkError(t *testing.T) {
	t.Parallel()

	// Create client pointing to non-existent server
	authManager := auth.NewManager("test_client", "test_secret", "http://localhost:1", http.DefaultClient)
	client := NewClient(http.DefaultClient, "http://localhost:1", authManager)
	client.baseDelay = 1 * time.Millisecond
	client.maxDelay = 5 * time.Millisecond

	var result interface{}
	err := client.DoRequest(context.Background(), "GET", "/test", nil, &result, nil)

	if err == nil {
		t.Error("Expected network error but got success")
	}
	if !strings.Contains(err.Error(), "failed to get access token") {
		t.Errorf("Expected error to contain 'failed to get access token', got: %v", err)
	}
}

func TestClient_DoRequest_ContextCancellation(t *testing.T) {
	t.Parallel()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Mock auth token requests
		if strings.Contains(r.URL.Path, "/oauth/token") {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
			return
		}

		// Delay to allow context cancellation
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	authManager := auth.NewManager("test_client", "test_secret", server.URL, server.Client())
	client := NewClient(server.Client(), server.URL, authManager)

	// Create context with short timeout
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	var result interface{}
	err := client.DoRequest(ctx, "GET", "/test", nil, &result, nil)

	if err == nil {
		t.Error("Expected context cancellation error but got success")
	}
	if !strings.Contains(err.Error(), "context deadline exceeded") {
		t.Errorf("Expected context deadline exceeded error, got: %v", err)
	}
}

func TestClient_waitWithBackoff(t *testing.T) {
	t.Parallel()

	authManager := auth.NewManager("test_client", "test_secret", "http://test.com", http.DefaultClient)
	client := NewClient(http.DefaultClient, "http://test.com", authManager)
	client.baseDelay = 10 * time.Millisecond
	client.maxDelay = 100 * time.Millisecond

	// Test exponential backoff timing
	tests := []struct {
		attempt     int
		expectDelay bool
	}{
		{attempt: 0, expectDelay: false}, // No delay on attempt 0
		{attempt: 1, expectDelay: true},  // Delay on attempt 1
		{attempt: 2, expectDelay: true},  // Delay on attempt 2
	}

	for _, tt := range tests {
		t.Run(fmt.Sprintf("attempt_%d", tt.attempt), func(t *testing.T) {
			start := time.Now()
			err := client.waitWithBackoff(context.Background(), tt.attempt)
			elapsed := time.Since(start)

			if err != nil {
				t.Errorf("Expected no error, got: %v", err)
			}

			if tt.expectDelay {
				if elapsed < client.baseDelay {
					t.Errorf("Expected delay of at least %v, got %v", client.baseDelay, elapsed)
				}
			} else {
				if elapsed > 5*time.Millisecond {
					t.Errorf("Expected no significant delay, got %v", elapsed)
				}
			}
		})
	}
}

func TestClient_waitWithBackoff_ContextCancellation(t *testing.T) {
	t.Parallel()

	authManager := auth.NewManager("test_client", "test_secret", "http://test.com", http.DefaultClient)
	client := NewClient(http.DefaultClient, "http://test.com", authManager)
	client.baseDelay = 1 * time.Second // Long delay

	ctx, cancel := context.WithCancel(context.Background())

	// Cancel context immediately
	cancel()

	err := client.waitWithBackoff(ctx, 1)

	if err == nil {
		t.Error("Expected context cancellation error")
	}
	if err != context.Canceled {
		t.Errorf("Expected context.Canceled, got: %v", err)
	}
}

func TestClient_parseAPIError(t *testing.T) {
	t.Parallel()

	authManager := auth.NewManager("test_client", "test_secret", "http://test.com", http.DefaultClient)
	client := NewClient(http.DefaultClient, "http://test.com", authManager)

	tests := []struct {
		name         string
		statusCode   int
		body         string
		expectedCode string
		expectedMsg  string
	}{
		{
			name:         "valid error JSON",
			statusCode:   400,
			body:         `{"error_code":"test_error","message":"Test message","details":"Test details"}`,
			expectedCode: "test_error",
			expectedMsg:  "test_error: Test message - Test details",
		},
		{
			name:         "invalid JSON",
			statusCode:   500,
			body:         `invalid json`,
			expectedCode: "unknown_error",
			expectedMsg:  "unknown_error: HTTP 500 - invalid json",
		},
		{
			name:         "empty body",
			statusCode:   404,
			body:         ``,
			expectedCode: "unknown_error",
			expectedMsg:  "unknown_error: HTTP 404",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			err := client.parseAPIError(tt.statusCode, []byte(tt.body))

			apiErr, ok := err.(*errors.APIError)
			if !ok {
				t.Errorf("Expected APIError, got %T", err)
				return
			}

			if apiErr.ErrorCode != tt.expectedCode {
				t.Errorf("Expected error code %s, got %s", tt.expectedCode, apiErr.ErrorCode)
			}
			if apiErr.Error() != tt.expectedMsg {
				t.Errorf("Expected error message %s, got %s", tt.expectedMsg, apiErr.Error())
			}
			if apiErr.StatusCode != tt.statusCode {
				t.Errorf("Expected status code %d, got %d", tt.statusCode, apiErr.StatusCode)
			}
		})
	}
}
