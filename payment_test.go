//go:build unit
// +build unit

package justifi

import (
	"testing"
)

func TestPaymentRequest_Validation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		request     *PaymentRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid payment request",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             2000,
				Currency:           "usd",
			},
			expectError: false,
		},
		{
			name: "empty payment method token",
			request: &PaymentRequest{
				PaymentMethodToken: "",
				Amount:             2000,
				Currency:           "usd",
			},
			expectError: true,
			errorMsg:    "payment_method_token is required",
		},
		{
			name: "zero amount",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             0,
				Currency:           "usd",
			},
			expectError: true,
			errorMsg:    "amount must be greater than 0",
		},
		{
			name: "negative amount",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             -1000,
				Currency:           "usd",
			},
			expectError: true,
			errorMsg:    "amount must be greater than 0",
		},
		{
			name: "empty currency",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             2000,
				Currency:           "",
			},
			expectError: true,
			errorMsg:    "currency is required",
		},
		{
			name: "invalid currency code - too short",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             2000,
				Currency:           "us",
			},
			expectError: true,
			errorMsg:    "currency must be a 3-letter ISO code",
		},
		{
			name: "invalid currency code - too long",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             2000,
				Currency:           "usdx",
			},
			expectError: true,
			errorMsg:    "currency must be a 3-letter ISO code",
		},
		{
			name: "valid currency - eur",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             5000,
				Currency:           "eur",
			},
			expectError: false,
		},
		{
			name: "valid currency - gbp",
			request: &PaymentRequest{
				PaymentMethodToken: "pm_test_token",
				Amount:             3000,
				Currency:           "gbp",
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			err := tt.request.validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected validation error but got nil")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no validation error but got: %v", err)
				}
			}
		})
	}
}

func TestRefundRequest_Validation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		request     *RefundRequest
		expectError bool
		errorMsg    string
	}{
		{
			name: "full refund (no amount specified)",
			request: &RefundRequest{
				Reason: String("customer_request"),
			},
			expectError: false,
		},
		{
			name: "partial refund with valid amount",
			request: &RefundRequest{
				Amount: Int64(1000),
				Reason: String("customer_request"),
			},
			expectError: false,
		},
		{
			name: "refund with zero amount",
			request: &RefundRequest{
				Amount: Int64(0),
				Reason: String("customer_request"),
			},
			expectError: true,
			errorMsg:    "refund amount must be greater than 0",
		},
		{
			name: "refund with negative amount",
			request: &RefundRequest{
				Amount: Int64(-100),
				Reason: String("customer_request"),
			},
			expectError: true,
			errorMsg:    "refund amount must be greater than 0",
		},
		{
			name:        "refund without amount or reason",
			request:     &RefundRequest{},
			expectError: false,
		},
		{
			name: "refund with only reason",
			request: &RefundRequest{
				Reason: String("duplicate_charge"),
			},
			expectError: false,
		},
		{
			name: "refund with large valid amount",
			request: &RefundRequest{
				Amount: Int64(999999),
				Reason: String("customer_request"),
			},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			err := tt.request.validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected validation error but got nil")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no validation error but got: %v", err)
				}
			}
		})
	}
}

func TestPaymentListParams_Validation(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name        string
		params      *PaymentListParams
		expectError bool
		errorMsg    string
	}{
		{
			name: "valid params with limit",
			params: &PaymentListParams{
				Limit: Int(50),
			},
			expectError: false,
		},
		{
			name: "valid params with offset",
			params: &PaymentListParams{
				Offset: Int(10),
			},
			expectError: false,
		},
		{
			name: "valid params with after cursor",
			params: &PaymentListParams{
				AfterCursor: String("cursor_abc123"),
			},
			expectError: false,
		},
		{
			name: "valid params with before cursor",
			params: &PaymentListParams{
				BeforeCursor: String("cursor_def456"),
			},
			expectError: false,
		},
		{
			name: "limit is zero",
			params: &PaymentListParams{
				Limit: Int(0),
			},
			expectError: true,
			errorMsg:    "limit must be greater than 0",
		},
		{
			name: "limit is negative",
			params: &PaymentListParams{
				Limit: Int(-5),
			},
			expectError: true,
			errorMsg:    "limit must be greater than 0",
		},
		{
			name: "limit exceeds maximum",
			params: &PaymentListParams{
				Limit: Int(150),
			},
			expectError: true,
			errorMsg:    "limit cannot exceed 100",
		},
		{
			name: "limit at maximum boundary",
			params: &PaymentListParams{
				Limit: Int(100),
			},
			expectError: false,
		},
		{
			name: "offset is negative",
			params: &PaymentListParams{
				Offset: Int(-1),
			},
			expectError: true,
			errorMsg:    "offset cannot be negative",
		},
		{
			name: "offset is zero (valid)",
			params: &PaymentListParams{
				Offset: Int(0),
			},
			expectError: false,
		},
		{
			name: "both cursors specified",
			params: &PaymentListParams{
				AfterCursor:  String("cursor_abc123"),
				BeforeCursor: String("cursor_def456"),
			},
			expectError: true,
			errorMsg:    "cannot specify both after_cursor and before_cursor",
		},
		{
			name: "valid complex params",
			params: &PaymentListParams{
				Limit:       Int(25),
				Offset:      Int(50),
				AfterCursor: String("cursor_ghi789"),
			},
			expectError: false,
		},
		{
			name:        "empty params",
			params:      &PaymentListParams{},
			expectError: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt := tt
			t.Parallel()

			err := tt.params.validate()

			if tt.expectError {
				if err == nil {
					t.Errorf("Expected validation error but got nil")
				} else if err.Error() != tt.errorMsg {
					t.Errorf("Expected error message %q, got %q", tt.errorMsg, err.Error())
				}
			} else {
				if err != nil {
					t.Errorf("Expected no validation error but got: %v", err)
				}
			}
		})
	}
}
