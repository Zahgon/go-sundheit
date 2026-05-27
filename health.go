package gosundheit

import (
	"context"
	"sync"
	"time"
)

// Health is the API for registering / deregistering health checks, and for fetching the health checks results.
type Health interface {
	// RegisterCheck registers a health check according to the given configuration.
	// Once RegisterCheck() is called, the check is scheduled to run in it's own goroutine.
	// Callers must make sure the checks complete at a reasonable time frame, or the next execution will delay.
	RegisterCheck(check Check, opts ...CheckOption) error
	// Deregister removes a health check from this instance, and stops it's next executions.
	// If the check is running while Deregister() is called, the check may complete it's current execution.
	// Once a check is removed, it's results are no longer returned.
	Deregister(name string)
	// Results returns a snapshot of the health checks execution results at the time of calling, and the current health.
	// A system is considered healthy iff all checks are passing
	Results() (results map[string]Result, healthy bool)
	// IsHealthy returns the current health of the system.
	// A system is considered healthy iff all checks are passing.
	IsHealthy() bool
	// DeregisterAll Deregister removes all health checks from this instance, and stops their next executions.
	// It is equivalent of calling Deregister() for each currently registered check.
	DeregisterAll()
}

// New returns a new Health instance.
func New(opts ...HealthOption) Health { _ = "STUB: not implemented"; return *new(Health) }

type health struct {
	ctx            context.Context
	results        map[string]Result
	checkTasks     map[string]checkTask
	checksListener CheckListeners
	healthListener HealthListeners
	lock           sync.RWMutex

	// Check config defaults
	defaultExecutionPeriod  time.Duration
	defaultInitialDelay     time.Duration
	defaultInitiallyPassing bool
}

func (h *health) RegisterCheck(check Check, opts ...CheckOption) error {
	_ = "STUB: not implemented"
	return nil
}

// checks are initially failing by default, but we allow overrides...

func (h *health) initCheckConfig(opts []CheckOption) checkConfig {
	_ = "STUB: not implemented"
	return *new(checkConfig)
}

func (h *health) createCheckTask(check Check, timeout time.Duration) *checkTask {
	_ = "STUB: not implemented"
	return nil
}

func (h *health) stopCheckTask(name string) { _ = "STUB: not implemented"; return }

func (h *health) scheduleCheck(task *checkTask, initialDelay, executionPeriod time.Duration) {
	_ = "STUB: not implemented"

	// initial execution
	return
}

// scheduled recurring execution

func (h *health) reportResults() { _ = "STUB: not implemented"; return }

func (h *health) runCheckOrStop(task *checkTask, timerChan <-chan time.Time) bool {
	_ = "STUB: not implemented"
	return false
}

func (h *health) checkAndUpdateResult(task *checkTask, checkTime time.Time) {
	_ = "STUB: not implemented"
	return
}

func (h *health) Deregister(name string) { _ = "STUB: not implemented"; return }

// actual cleanup happens in the task go routine

func (h *health) DeregisterAll() { _ = "STUB: not implemented"; return }

func (h *health) Results() (results map[string]Result, healthy bool) {
	_ = "STUB: not implemented"
	return nil, false
}

func (h *health) IsHealthy() (healthy bool) { _ = "STUB: not implemented"; return false }

func (h *health) updateResult(
	name string, details interface{}, checkDuration time.Duration, err error, t time.Time) (result Result) {
	_ = "STUB: not implemented"
	return *new(Result)
}
