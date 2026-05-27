package gosundheit

import (
	"errors"
	"time"
)

const (
	maxExpectedChecks = 16
)

var (
	ErrNotRunYet = newMarshalableError(errors.New("didn't run yet"))
)

// Result represents the output of a health check execution.
type Result struct {
	// the details of task Result - may be nil
	Details interface{} `json:"message,omitempty"`
	// the error returned from a failed health check - nil when successful
	Error error `json:"error,omitempty"`
	// the time of the last health check
	Timestamp time.Time `json:"timestamp"`
	// the execution duration of the last check
	Duration time.Duration `json:"duration,omitempty"`
	// the number of failures that occurred in a row
	ContiguousFailures int64 `json:"contiguousFailures"`
	// the time of the initial transitional failure
	TimeOfFirstFailure *time.Time `json:"timeOfFirstFailure"`
}

// IsHealthy returns true iff the check result snapshot was a success
func (r Result) IsHealthy() bool { _ = "STUB: not implemented"; return false }

func (r Result) String() string { _ = "STUB: not implemented"; return "" }

type marshalableError struct {
	Message string `json:"message,omitempty"`
	Cause   error  `json:"cause,omitempty"`
}

func newMarshalableError(err error) error { _ = "STUB: not implemented"; return nil }

func (e marshalableError) Error() string { _ = "STUB: not implemented"; return "" }
