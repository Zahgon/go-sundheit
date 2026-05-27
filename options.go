package gosundheit

import (
	"time"
)

// HealthOption configures a health checker using the functional options paradigm
// popularized by Rob Pike and Dave Cheney.
// If you're unfamiliar with this style, see:
// - https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html
// - https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis.
// - https://sagikazarmark.hu/blog/functional-options-on-steroids/
type HealthOption interface {
	apply(*health)
}

type healthOptionFunc func(*health)

func (fn healthOptionFunc) apply(h *health) {
	_ = "STUB: not implemented"

	// WithCheckListeners allows you to listen to check start/end events
	return
}

func WithCheckListeners(listener ...CheckListener) HealthOption {
	_ = "STUB: not implemented"
	return *new(HealthOption)
}

// WithHealthListeners allows you to listen to overall results change
func WithHealthListeners(listener ...HealthListener) HealthOption {
	_ = "STUB: not implemented"
	return *new(HealthOption)
}

// WithDefaults sets all the Health object settings. It's not required to use this as no options is always default
// This is a simple placeholder for any future defaults
func WithDefaults() HealthOption { _ = "STUB: not implemented"; return *new(HealthOption) }

// CheckOption configures a health check using the functional options paradigm
// popularized by Rob Pike and Dave Cheney.
// If you're unfamiliar with this style, see:
// - https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html
// - https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis.
// - https://sagikazarmark.hu/blog/functional-options-on-steroids/
type CheckOption interface {
	applyCheck(*checkConfig)
}

// Option configures a health checker or a health check using the functional options paradigm
// popularized by Rob Pike and Dave Cheney.
// If you're unfamiliar with this style, see:
// - https://commandcenter.blogspot.com/2014/01/self-referential-functions-and-design.html
// - https://dave.cheney.net/2014/10/17/functional-options-for-friendly-apis.
// - https://sagikazarmark.hu/blog/functional-options-on-steroids/
type Option interface {
	HealthOption
	CheckOption
}

type executionPeriod time.Duration

func (o executionPeriod) apply(h *health) { _ = "STUB: not implemented"; return }

func (o executionPeriod) applyCheck(c *checkConfig) { _ = "STUB: not implemented"; return }

// ExecutionPeriod is the period between successive executions.
func ExecutionPeriod(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

type initialDelay time.Duration

func (o initialDelay) apply(h *health) { _ = "STUB: not implemented"; return }

func (o initialDelay) applyCheck(c *checkConfig) { _ = "STUB: not implemented"; return }

// InitialDelay is the time to delay first execution; defaults to zero.
func InitialDelay(d time.Duration) Option { _ = "STUB: not implemented"; return *new(Option) }

type initiallyPassing bool

func (o initiallyPassing) apply(h *health) { _ = "STUB: not implemented"; return }

func (o initiallyPassing) applyCheck(c *checkConfig) { _ = "STUB: not implemented"; return }

// InitiallyPassing indicates when true, the check will be treated as passing before the first run; defaults to false
func InitiallyPassing(b bool) Option { _ = "STUB: not implemented"; return *new(Option) }

type executionTimeout time.Duration

func (o executionTimeout) applyCheck(c *checkConfig) { _ = "STUB: not implemented"; return }

// ExecutionTimeout sets the timeout of the check.
// It is up to the check to respect the timeout, which is provided via the Context argument of `Check.Execute` method.
// Defaults to no timeout
func ExecutionTimeout(d time.Duration) CheckOption {
	_ = "STUB: not implemented"
	return *new(CheckOption)
}
