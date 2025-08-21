package synctestrepro

import (
	"runtime"
	"sync/atomic"
	"time"
)

// NewReloadingCounter starts a goroutine that increments an internal counter on
// each tick. It returns a getter function for the counter and a channel that is
// closed when the goroutine exits.
//
// The cleanup is tied to the lifetime of the returned getter: when the getter
// becomes unreachable and is collected, a runtime.AddCleanup callback closes a
// bubbled done channel to stop the goroutine, mirroring the pattern used by
// ReloadingCertPool.
func NewReloadingCounter(period time.Duration) (get func() int64, stopped <-chan struct{}) {
	var count atomic.Int64

	// Channel created alongside the goroutine; in a synctest bubble this channel
	// is associated with the bubble. Cleanup closing it from outside the bubble
	// will panic due to isolation.
	done := make(chan struct{})
	stoppedCh := make(chan struct{})

	get = func() int64 { return count.Load() }

	runtime.AddCleanup(&get, func(done chan<- struct{}) {
		close(done)
	}, done)

	go func() {
		defer close(stoppedCh)
		ticker := time.NewTicker(period)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				count.Add(1)
			}
		}
	}()

	return get, stoppedCh
}
