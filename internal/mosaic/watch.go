package mosaic

import (
	"context"
	"sync/atomic"
	"time"
)

func WatchHold(ctx context.Context, d time.Duration, fired *atomic.Bool) error {
	if d <= 0 {
		return ctx.Err()
	}
	time.Sleep(d)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	fired.Store(true)
	return nil
}
