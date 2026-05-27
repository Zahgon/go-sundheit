package checks

import (
	"context"
	"net"

	gosundheit "github.com/AppsFlyer/go-sundheit"
)

// NewHostResolveCheck returns a gosundheit.Check that makes sure the provided host can resolve
// to at least `minRequiredResults` IP address within the timeout specified by the provided context..
func NewHostResolveCheck(host string, minRequiredResults int) gosundheit.Check {
	_ = "STUB: not implemented"
	return *new(gosundheit.Check)
}

// LookupFunc is a function that is used for looking up something (in DNS) and return the resolved results count, and a possible error
type LookupFunc func(ctx context.Context, lookFor string) (resolvedCount int, err error)

// NewResolveCheck returns a gosundheit.Check that makes sure the `resolveThis` arg can be resolved using the `lookupFn`
// to at least `minRequiredResults` result, within the timeout specified by the provided context.
func NewResolveCheck(lookupFn LookupFunc, resolveThis string, minRequiredResults int) gosundheit.Check {
	_ = "STUB: not implemented"
	return *new(gosundheit.Check)
}

// NewHostLookup creates a LookupFunc that looks up host addresses
func NewHostLookup(resolver *net.Resolver) LookupFunc {
	_ = "STUB: not implemented"
	return *new(LookupFunc)
}
