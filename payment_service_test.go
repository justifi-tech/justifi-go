//go:build unit
// +build unit

package justifi

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/justifi-tech/justifi-go/internal/auth"
	internalhttp "github.com/justifi-tech/justifi-go/internal/http"
)

func TestPaymentService_Create(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name            string
		request         *PaymentRequest
		subAccountID    string
		idempotencyKey  string
		mockResponse    string
		mockStatus      int
		expectError     bool
		errorContains   string
		expectedPayment *Payment
	}{
		{
			name: "successful payment creation",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             2000,
				Currency:           "usd",
			},
			subAccountID:   "sub_account_123",
			idempotencyKey: "idempotency_key_123",
			mockResponse: `{
				"id": "py_test_123",
				"amount": 2000,
				"currency": "usd",
				"status": "succeeded",
				"created_at": "2023-01-01T00:00:00Z",
				"updated_at": "2023-01-01T00:00:00Z"
			}`,
			mockStatus:  http.StatusOK,
			expectError: false,
			expectedPayment: &Payment{
				ID:        "py_test_123",
				Amount:    2000,
				Currency:  "usd",
				Status:    "succeeded",
				CreatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
				UpdatedAt: time.Date(2023, 1, 1, 0, 0, 0, 0, time.UTC),
			},
		},
		{
			name:          "nil request",
			request:       nil,
			expectError:   true,
			errorContains: "payment request cannot be nil",
		},
		{
			name: "invalid request - missing token",
			request: &PaymentRequest{
				Amount:   2000,
				Currency: "usd",
			},
			expectError:   true,
			errorContains: "validation failed",
		},
		{
			name: "API error response",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             2000,
				Currency:           "usd",
			},
			mockResponse: `{
				"error_code": "card_declined",
				"message": "Your card was declined.",
				"details": "Insufficient funds"
			}`,
			mockStatus:    http.StatusBadRequest,
			expectError:   true,
			errorContains: "card_declined",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Mock auth token requests
				if r.URL.Path == "/oauth/token" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
					return
				}

				// Skip non-payment requests for mock - they should be handled by auth mock above
				if !strings.HasSuffix(r.URL.Path, "/v1/payments") {
					w.WriteHeader(http.StatusNotFound)
					return
				}

				// Verify request method and path
				if r.Method != "POST" {
					t.Errorf("Expected POST method, got %s", r.Method)
				}
				if !strings.HasSuffix(r.URL.Path, "/v1/payments") {
					t.Errorf("Expected path to end with /v1/payments, got %s", r.URL.Path)
				}

				// Verify headers
				if tt.subAccountID != "" {
					if r.Header.Get("Sub-Account") != tt.subAccountID {
						t.Errorf("Expected Sub-Account header %s, got %s", tt.subAccountID, r.Header.Get("Sub-Account"))
					}
				}
				if tt.idempotencyKey != "" {
					if r.Header.Get("Idempotency-Key") != tt.idempotencyKey {
						t.Errorf("Expected Idempotency-Key header %s, got %s", tt.idempotencyKey, r.Header.Get("Idempotency-Key"))
					}
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.mockStatus)
				w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			// Create client with test server URL
			client := NewWithHTTPClient("test_client_id", "test_secret_token", server.Client())
			// Override auth manager and http wrapper to use test server
			client.authManager = auth.NewManager("test_client_id", "test_secret_token", server.URL, server.Client())
			client.httpWrapper = internalhttp.NewClient(server.Client(), server.URL, client.authManager)

			paymentService := client.Payment()
			payment, err := paymentService.Create(context.Background(), tt.request, tt.subAccountID, tt.idempotencyKey)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if payment == nil {
					t.Error("Expected payment but got nil")
				} else if tt.expectedPayment != nil {
					if payment.ID != tt.expectedPayment.ID {
						t.Errorf("Expected payment ID %s, got %s", tt.expectedPayment.ID, payment.ID)
					}
					if payment.Amount != tt.expectedPayment.Amount {
						t.Errorf("Expected payment amount %d, got %d", tt.expectedPayment.Amount, payment.Amount)
					}
					if payment.Status != tt.expectedPayment.Status {
						t.Errorf("Expected payment status %s, got %s", tt.expectedPayment.Status, payment.Status)
					}
				}
			}
		})
	}
}

func TestPaymentService_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		paymentID     string
		subAccountID  string
		mockResponse  string
		mockStatus    int
		expectError   bool
		errorContains string
	}{
		{
			name:         "successful get payment",
			paymentID:    "py_test_123",
			subAccountID: "sub_account_123",
			mockResponse: `{
				"id": "py_test_123",
				"amount": 2000,
				"currency": "usd",
				"status": "succeeded",
				"created_at": "2023-01-01T00:00:00Z",
				"updated_at": "2023-01-01T00:00:00Z"
			}`,
			mockStatus:  http.StatusOK,
			expectError: false,
		},
		{
			name:          "empty payment ID",
			paymentID:     "",
			expectError:   true,
			errorContains: "paymentID cannot be empty",
		},
		{
			name:      "payment not found",
			paymentID: "py_nonexistent",
			mockResponse: `{
				"error_code": "payment_not_found",
				"message": "Payment not found"
			}`,
			mockStatus:    http.StatusNotFound,
			expectError:   true,
			errorContains: "payment_not_found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Handle auth token requests
				if r.URL.Path == "/oauth/token" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
					return
				}

				if r.Method != "GET" {
					t.Errorf("Expected GET method, got %s", r.Method)
				}
				expectedPath := fmt.Sprintf("/v1/payments/%s", tt.paymentID)
				if tt.paymentID != "" && !strings.HasSuffix(r.URL.Path, expectedPath) {
					t.Errorf("Expected path to end with %s, got %s", expectedPath, r.URL.Path)
				}

				if tt.subAccountID != "" {
					if r.Header.Get("Sub-Account") != tt.subAccountID {
						t.Errorf("Expected Sub-Account header %s, got %s", tt.subAccountID, r.Header.Get("Sub-Account"))
					}
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.mockStatus)
				w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := NewWithHTTPClient("test_client_id", "test_secret_token", server.Client())
			// Override auth manager and http wrapper to use test server
			client.authManager = auth.NewManager("test_client_id", "test_secret_token", server.URL, server.Client())
			client.httpWrapper = internalhttp.NewClient(server.Client(), server.URL, client.authManager)

			paymentService := client.Payment()
			payment, err := paymentService.Get(context.Background(), tt.paymentID, tt.subAccountID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if payment == nil {
					t.Error("Expected payment but got nil")
				}
			}
		})
	}
}

func TestPaymentService_List(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name          string
		params        *PaymentListParams
		subAccountID  string
		mockResponse  string
		mockStatus    int
		expectError   bool
		errorContains string
		expectedURL   string
	}{
		{
			name:   "successful list with no params",
			params: nil,
			mockResponse: `{
				"id": null,
				"type": "list",
				"data": [
					{
						"id": "py_test_123",
						"amount": 2000,
						"currency": "usd",
						"status": "succeeded",
						"created_at": "2023-01-01T00:00:00Z",
						"updated_at": "2023-01-01T00:00:00Z"
					}
				],
				"page_info": {
					"has_previous": false,
					"has_next": false,
					"start_cursor": "cursor_start",
					"end_cursor": "cursor_end"
				}
			}`,
			mockStatus:  http.StatusOK,
			expectedURL: "/v1/payments",
			expectError: false,
		},
		{
			name: "successful list with params",
			params: &PaymentListParams{
				Limit:       Int(25),
				Offset:      Int(50),
				AfterCursor: String("cursor_123"),
			},
			mockResponse: `{
				"id": null,
				"type": "list",
				"data": [],
				"page_info": {
					"has_previous": false,
					"has_next": false,
					"start_cursor": "",
					"end_cursor": ""
				}
			}`,
			mockStatus:  http.StatusOK,
			expectedURL: "/v1/payments?after_cursor=cursor_123&limit=25&offset=50",
			expectError: false,
		},
		{
			name: "invalid params",
			params: &PaymentListParams{
				Limit: Int(-1),
			},
			expectError:   true,
			errorContains: "validation failed",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Handle auth token requests
				if r.URL.Path == "/oauth/token" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
					return
				}

				if r.Method != "GET" {
					t.Errorf("Expected GET method, got %s", r.Method)
				}

				// Verify URL path and query parameters
				if tt.expectedURL != "" {
					expectedPath := strings.Split(tt.expectedURL, "?")[0]
					if !strings.HasSuffix(r.URL.Path, expectedPath) {
						t.Errorf("Expected path to end with %s, got %s", expectedPath, r.URL.Path)
					}
					if strings.Contains(tt.expectedURL, "?") {
						expectedQuery := strings.Split(tt.expectedURL, "?")[1]
						if r.URL.RawQuery != expectedQuery {
							t.Errorf("Expected query %s, got %s", expectedQuery, r.URL.RawQuery)
						}
					}
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.mockStatus)
				w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := NewWithHTTPClient("test_client_id", "test_secret_token", server.Client())
			// Override auth manager and http wrapper to use test server
			client.authManager = auth.NewManager("test_client_id", "test_secret_token", server.URL, server.Client())
			client.httpWrapper = internalhttp.NewClient(server.Client(), server.URL, client.authManager)

			paymentService := client.Payment()
			paymentList, err := paymentService.List(context.Background(), tt.params, tt.subAccountID)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if paymentList == nil {
					t.Error("Expected payment list but got nil")
				}
			}
		})
	}
}

func TestPaymentService_Refund(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name           string
		paymentID      string
		request        *RefundRequest
		idempotencyKey string
		mockResponse   string
		mockStatus     int
		expectError    bool
		errorContains  string
	}{
		{
			name:      "successful full refund",
			paymentID: "py_test_123",
			request: &RefundRequest{
				Reason: String("customer_request"),
			},
			idempotencyKey: "refund_key_123",
			mockResponse: `{
				"id": "re_test_123",
				"amount": 2000,
				"status": "succeeded",
				"created_at": "2023-01-01T00:00:00Z",
				"updated_at": "2023-01-01T00:00:00Z"
			}`,
			mockStatus:  http.StatusOK,
			expectError: false,
		},
		{
			name:      "successful partial refund",
			paymentID: "py_test_123",
			request: &RefundRequest{
				Amount: Int64(1000),
				Reason: String("partial_return"),
			},
			mockResponse: `{
				"id": "re_test_456",
				"amount": 1000,
				"status": "succeeded",
				"created_at": "2023-01-01T00:00:00Z",
				"updated_at": "2023-01-01T00:00:00Z"
			}`,
			mockStatus:  http.StatusOK,
			expectError: false,
		},
		{
			name:          "empty payment ID",
			paymentID:     "",
			request:       &RefundRequest{},
			expectError:   true,
			errorContains: "paymentID cannot be empty",
		},
		{
			name:      "invalid refund amount",
			paymentID: "py_test_123",
			request: &RefundRequest{
				Amount: Int64(-100),
			},
			expectError:   true,
			errorContains: "validation failed",
		},
		{
			name:      "API error - payment not refundable",
			paymentID: "py_test_123",
			request: &RefundRequest{
				Reason: String("customer_request"),
			},
			mockResponse: `{
				"error_code": "payment_not_refundable",
				"message": "This payment cannot be refunded",
				"details": "Payment is already refunded"
			}`,
			mockStatus:    http.StatusBadRequest,
			expectError:   true,
			errorContains: "payment_not_refundable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Handle auth token requests
				if r.URL.Path == "/oauth/token" {
					w.Header().Set("Content-Type", "application/json")
					w.WriteHeader(http.StatusOK)
					w.Write([]byte(`{"access_token":"test_token","token_type":"Bearer","expires_in":3600}`))
					return
				}

				if r.Method != "POST" {
					t.Errorf("Expected POST method, got %s", r.Method)
				}
				if !strings.HasSuffix(r.URL.Path, "/v1/refunds") {
					t.Errorf("Expected path to end with /v1/refunds, got %s", r.URL.Path)
				}

				if tt.idempotencyKey != "" {
					if r.Header.Get("Idempotency-Key") != tt.idempotencyKey {
						t.Errorf("Expected Idempotency-Key header %s, got %s", tt.idempotencyKey, r.Header.Get("Idempotency-Key"))
					}
				}

				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(tt.mockStatus)
				w.Write([]byte(tt.mockResponse))
			}))
			defer server.Close()

			client := NewWithHTTPClient("test_client_id", "test_secret_token", server.Client())
			// Override auth manager and http wrapper to use test server
			client.authManager = auth.NewManager("test_client_id", "test_secret_token", server.URL, server.Client())
			client.httpWrapper = internalhttp.NewClient(server.Client(), server.URL, client.authManager)

			paymentService := client.Payment()
			refund, err := paymentService.Refund(context.Background(), tt.paymentID, tt.request, tt.idempotencyKey)

			if tt.expectError {
				if err == nil {
					t.Error("Expected error but got nil")
				} else if !strings.Contains(err.Error(), tt.errorContains) {
					t.Errorf("Expected error to contain %q, got %q", tt.errorContains, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no error but got: %v", err)
				}
				if refund == nil {
					t.Error("Expected refund but got nil")
				}
			}
		})
	}
}
