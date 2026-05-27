package opencensus

import (
	gosundheit "github.com/AppsFlyer/go-sundheit"
)

// MetricsListener reports metrics on each check registration, start and completion event (as gosundheit.CheckListener)
// This listener all reports metrics for the entire service health (as gosundheit.HealthListener)
type MetricsListener struct {
	classification string
}

func NewMetricsListener(opts ...Option) *MetricsListener { _ = "STUB: not implemented"; return nil }

func (c *MetricsListener) OnCheckRegistered(name string, result gosundheit.Result) {
	_ = "STUB: not implemented"
	return
}

func (c *MetricsListener) OnCheckStarted(_ string) { _ = "STUB: not implemented"; return }

func (c *MetricsListener) OnCheckCompleted(name string, result gosundheit.Result) {
	_ = "STUB: not implemented"
	return
}

func (c *MetricsListener) OnResultsUpdated(results map[string]gosundheit.Result) {
	_ = "STUB: not implemented"
	return
}

func (c *MetricsListener) recordCheck(name string, result gosundheit.Result) {
	_ = "STUB: not implemented"
	return
}
