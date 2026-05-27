package helper

import (
	gosundheit "github.com/AppsFlyer/go-sundheit"
)

type CheckWaiter struct {
	completedChan chan string
}

func NewCheckWaiter() *CheckWaiter { _ = "STUB: not implemented"; return nil }

func (c *CheckWaiter) OnCheckRegistered(_ string, _ gosundheit.Result) {
	_ = "STUB: not implemented"
	return
}

func (c *CheckWaiter) OnCheckStarted(_ string) { _ = "STUB: not implemented"; return }

func (c *CheckWaiter) OnCheckCompleted(name string, _ gosundheit.Result) {
	_ = "STUB: not implemented"
	return
}

func (c *CheckWaiter) AwaitChecksCompletion(checkNames ...string) error {
	_ = "STUB: not implemented"
	return nil
}
