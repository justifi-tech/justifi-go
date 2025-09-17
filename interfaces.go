package justifi

import "context"

// PaymentOperations defines the interface for payment-related operations.
// This interface is primarily useful for testing and mocking payment operations,
// allowing you to substitute the real PaymentService with a test implementation.
//
// All methods in this interface mirror the PaymentService methods exactly,
// ensuring that PaymentService can be easily replaced in tests or different implementations.
type PaymentOperations interface {
	// Create creates a new payment using the provided payment request.
	// See PaymentService.Create for detailed documentation.
	Create(ctx context.Context, req *PaymentRequest, subAccountID, idempotencyKey string) (*Payment, error)

	// Get retrieves a specific payment by its unique identifier.
	// See PaymentService.Get for detailed documentation.
	Get(ctx context.Context, paymentID, subAccountID string) (*Payment, error)

	// List retrieves a paginated list of payments.
	// See PaymentService.List for detailed documentation.
	List(ctx context.Context, params *PaymentListParams, subAccountID string) (*PaymentList, error)

	// Refund creates a refund for an existing payment.
	// See PaymentService.Refund for detailed documentation.
	Refund(ctx context.Context, paymentID string, req *RefundRequest, idempotencyKey string) (*Refund, error)
}

// Compile-time verification that PaymentService implements PaymentOperations
var _ PaymentOperations = (*PaymentService)(nil)
