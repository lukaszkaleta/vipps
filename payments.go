package vipps

import "context"

type Payments interface {
	Create(ctx context.Context, payload PaymentPayload) (PaymentResponse, error)
}
