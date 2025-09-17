//go:build integration
// +build integration

package justifi

import (
	"context"
	"os"
	"testing"
	"time"
)

var (
	testClient       *Client
	testSubAccountID string
)

func init() {
	// Initialize test client from environment variables
	clientID := os.Getenv("JUSTIFI_CLIENT_ID")
	secretToken := os.Getenv("JUSTIFI_SECRET_TOKEN")
	testSubAccountID = os.Getenv("JUSTIFI_TEST_SUB_ACCOUNT_ID")

	if clientID == "" || secretToken == "" {
		panic("JUSTIFI_CLIENT_ID and JUSTIFI_SECRET_TOKEN must be set for integration tests")
	}

	if testSubAccountID == "" {
		panic("JUSTIFI_TEST_SUB_ACCOUNT_ID must be set for integration tests")
	}

	testClient = New(clientID, secretToken)
}

func TestPaymentIntegration_CreatePayment(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Create a payment using test payment method token
	payment, err := testClient.Payment().Create(ctx, &PaymentRequest{
		PaymentMethodToken: "pm_test_success", // Test token that should succeed
		Amount:             2000,              // $20.00
		Currency:           "usd",
	}, testSubAccountID, generateIdempotencyKey())

	if err != nil {
		t.Fatalf("Failed to create payment: %v", err)
	}

	if payment == nil {
		t.Fatal("Expected payment to be created, got nil")
	}

	if payment.ID == "" {
		t.Error("Expected payment ID to be set")
	}

	if payment.Amount != 2000 {
		t.Errorf("Expected amount 2000, got %d", payment.Amount)
	}

	if payment.Currency != "usd" {
		t.Errorf("Expected currency 'usd', got %s", payment.Currency)
	}

	if payment.Status == "" {
		t.Error("Expected payment status to be set")
	}

	if payment.CreatedAt.IsZero() {
		t.Error("Expected payment created_at to be set")
	}

	t.Logf("Created payment: ID=%s, Status=%s, Amount=%d", payment.ID, payment.Status, payment.Amount)
}

func TestPaymentIntegration_CreatePayment_InvalidCard(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// Attempt to create a payment with a test token that should be declined
	_, err := testClient.Payment().Create(ctx, &PaymentRequest{
		PaymentMethodToken: "pm_test_decline", // Test token that should be declined
		Amount:             2000,
		Currency:           "usd",
	}, testSubAccountID, generateIdempotencyKey())

	if err == nil {
		t.Fatal("Expected payment to be declined, but it succeeded")
	}

	// Check if it's an API error and specifically a card declined error
	if apiErr, ok := err.(*APIError); ok {
		if !apiErr.IsCardDeclined() {
			t.Errorf("Expected card declined error, got: %s", apiErr.ErrorCode)
		}
		if apiErr.StatusCode == 0 {
			t.Error("Expected status code to be set in API error")
		}
		t.Logf("Got expected decline: %s", apiErr.Error())
	} else {
		t.Errorf("Expected APIError, got: %T", err)
	}
}

func TestPaymentIntegration_ListPayments(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// List payments
	paymentList, err := testClient.Payment().List(ctx, &PaymentListParams{
		Limit: Int(5),
	}, testSubAccountID)

	if err != nil {
		t.Fatalf("Failed to list payments: %v", err)
	}

	if paymentList == nil {
		t.Fatal("Expected payment list to be returned, got nil")
	}

	if paymentList.Type != "array" {
		t.Errorf("Expected type 'array', got %s", paymentList.Type)
	}

	// Data should be an array (could be empty)
	if paymentList.Data == nil {
		t.Error("Expected data array to be initialized")
	}

	t.Logf("Retrieved %d payments", len(paymentList.Data))

	// Check pagination info structure
	if len(paymentList.Data) > 0 {
		// When there's data, start and end cursors should be present
		if paymentList.PageInfo.StartCursor == "" {
			t.Error("Expected StartCursor to be set when data is present")
		}
		if paymentList.PageInfo.EndCursor == "" {
			t.Error("Expected EndCursor to be set when data is present")
		}
	} else {
		// When there's no data, pagination booleans should be false
		if paymentList.PageInfo.HasNext {
			t.Error("Expected HasNext to be false when no data is present")
		}
		if paymentList.PageInfo.HasPrevious {
			t.Error("Expected HasPrevious to be false when no data is present")
		}
	}

	// Validate pagination info structure exists
	if paymentList.PageInfo.StartCursor != "" || paymentList.PageInfo.EndCursor != "" {
		t.Logf("Pagination cursors - Start: %s, End: %s", paymentList.PageInfo.StartCursor, paymentList.PageInfo.EndCursor)
	}
	t.Logf("Pagination state - HasNext: %v, HasPrevious: %v", paymentList.PageInfo.HasNext, paymentList.PageInfo.HasPrevious)
}

func TestPaymentIntegration_CreateAndRefund(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	// First, create a payment
	payment, err := testClient.Payment().Create(ctx, &PaymentRequest{
		PaymentMethodToken: "pm_test_success",
		Amount:             3000, // $30.00
		Currency:           "usd",
	}, testSubAccountID, generateIdempotencyKey())

	if err != nil {
		t.Fatalf("Failed to create payment for refund test: %v", err)
	}

	if payment == nil || payment.ID == "" {
		t.Fatal("Failed to create payment for refund test")
	}

	t.Logf("Created payment for refund: ID=%s", payment.ID)

	// Create a partial refund
	refund, err := testClient.Payment().Refund(ctx, payment.ID, &RefundRequest{
		Amount: Int64(1000), // $10.00 partial refund
		Reason: String("customer_request"),
	}, generateIdempotencyKey())

	if err != nil {
		t.Fatalf("Failed to create refund: %v", err)
	}

	if refund == nil {
		t.Fatal("Expected refund to be created, got nil")
	}

	if refund.ID == "" {
		t.Error("Expected refund ID to be set")
	}

	if refund.Amount != 1000 {
		t.Errorf("Expected refund amount 1000, got %d", refund.Amount)
	}

	if refund.Status == "" {
		t.Error("Expected refund status to be set")
	}

	if refund.CreatedAt.IsZero() {
		t.Error("Expected refund created_at to be set")
	}

	t.Logf("Created refund: ID=%s, Status=%s, Amount=%d", refund.ID, refund.Status, refund.Amount)
}

func TestPaymentIntegration_IdempotencyKey(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	idempotencyKey := generateIdempotencyKey()

	// Create the first payment
	payment1, err := testClient.Payment().Create(ctx, &PaymentRequest{
		PaymentMethodToken: "pm_test_success",
		Amount:             1500,
		Currency:           "usd",
	}, testSubAccountID, idempotencyKey)

	if err != nil {
		t.Fatalf("Failed to create first payment: %v", err)
	}

	// Create the second payment with the same idempotency key
	payment2, err := testClient.Payment().Create(ctx, &PaymentRequest{
		PaymentMethodToken: "pm_test_success",
		Amount:             1500, // Same amount
		Currency:           "usd",
	}, testSubAccountID, idempotencyKey) // Same idempotency key

	if err != nil {
		t.Fatalf("Failed to create second payment: %v", err)
	}

	// Should return the same payment due to idempotency
	if payment1.ID != payment2.ID {
		t.Errorf("Expected same payment ID due to idempotency, got %s and %s", payment1.ID, payment2.ID)
	}

	t.Logf("Idempotency test passed: both requests returned payment ID %s", payment1.ID)
}

// generateIdempotencyKey creates a unique idempotency key for testing
func generateIdempotencyKey() string {
	return "test-" + time.Now().Format("20060102-150405") + "-" + time.Now().Format(".000000")
}
