package gosundheit

import (
	"context"
	"time"
)

type checkTask struct {
	stopChan chan bool
	ticker   *time.Ticker
	check    Check
	timeout  time.Duration
}

func (t *checkTask) stop() { _ = "STUB: not implemented"; return }

func (t *checkTask) execute(ctx context.Context) (details interface{}, duration time.Duration, err error) {
	_ = "STUB: not implemented"
	return nil, *new(time.Duration), nil
}

func contextWithTimeout(parent context.Context, t time.Duration) (context.Context, context.CancelFunc) {
	_ = "STUB: not implemented"
	return *new(context.Context), *new(context.CancelFunc)
}
