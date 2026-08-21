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
	// Use a context-aware timer so an upstream cancel interrupts the wait
	// immediately instead of sleeping the full window. On cancel we return
	// before touching fired, so a late write never pollutes shared state.
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-t.C:
	case <-ctx.Done():
		return ctx.Err()
	}
	// Guard the racy case where the timer fired at the same instant as the
	// cancel: don't set fired once cancellation has been signalled.
	if ctx.Err() != nil {
		return ctx.Err()
	}
	fired.Store(true)
	return nil
}
