package main

import (
	"context"
	"fmt"
	"log"

	justifi "github.com/justifi-tech/justifi-go"
)

func main() {
	// Create client from environment variables
	client, err := justifi.NewFromEnv()
	if err != nil {
		log.Fatal("Failed to create JustiFi client:", err)
	}

	ctx := context.Background()

	// Create a payment
	payment, err := client.Payment().Create(ctx, &justifi.PaymentRequest{
		PaymentMethodToken: "pm_example_token",
		Amount:             2000, // $20.00 in cents
		Currency:           "usd",
	}, "acc_example_sub_account", "unique-payment-key-123")

	if err != nil {
		log.Fatal("Failed to create payment:", err)
	}

	fmt.Printf("Payment created: ID=%s, Amount=%d, Status=%s\n",
		payment.ID, payment.Amount, payment.Status)

	// List payments
	paymentList, err := client.Payment().List(ctx, &justifi.PaymentListParams{
		Limit: justifi.Int(25),
	}, "acc_example_sub_account")

	if err != nil {
		log.Fatal("Failed to list payments:", err)
	}

	fmt.Printf("Found %d payments\n", len(paymentList.Data))
	for _, p := range paymentList.Data {
		fmt.Printf("Payment: ID=%s, Amount=%d, Status=%s\n",
			p.ID, p.Amount, p.Status)
	}

	// Create a refund
	refund, err := client.Payment().Refund(ctx, payment.ID, &justifi.RefundRequest{
		Amount: justifi.Int64(1000), // Partial refund of $10.00
		Reason: justifi.String("customer_request"),
	}, "unique-refund-key-123")

	if err != nil {
		log.Fatal("Failed to create refund:", err)
	}

	fmt.Printf("Refund created: ID=%s, Amount=%d, Status=%s\n",
		refund.ID, refund.Amount, refund.Status)
}
