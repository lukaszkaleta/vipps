package vipps

import "context"

type Payment interface {
	Events(ctx context.Context)
	Cancel(ctx context.Context)
	Capture(ctx context.Context, amount Amount)
	Refund(ctx context.Context)
}
