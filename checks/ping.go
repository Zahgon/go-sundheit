package checks

import (
	"context"

	gosundheit "github.com/AppsFlyer/go-sundheit"
)

// Pinger verifies a resource is still alive.
// This would normally be a TCP dial check, a db.PingContext() or something similar.
type Pinger interface {
	PingContext(ctx context.Context) error
}

// PingContextFunc type is an adapter to allow the use of ordinary functions as Pingers.
type PingContextFunc func(ctx context.Context) error

// PingContext calls f(ctx).
func (f PingContextFunc) PingContext(ctx context.Context) error {
	_ = "STUB: not implemented"

	// NewPingCheck returns a Check that pings using the specified Pinger and fails on context cancellation or ping failure
	return nil
}

func NewPingCheck(name string, pinger Pinger) (gosundheit.Check, error) {
	_ = "STUB: not implemented"
	return *new(gosundheit.Check), nil
}

// NewDialPinger returns a Pinger that pings the specified address
func NewDialPinger(network, address string) PingContextFunc {
	_ = "STUB: not implemented"
	return *new(PingContextFunc)
}
