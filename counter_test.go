package synctestrepro

import (
	"runtime"
	"testing"
	"testing/synctest"
	"time"
)

func TestReloadingCounter_CleansUpWithoutBubble(t *testing.T) {
	get, stopped := NewReloadingCounter(5 * time.Millisecond)

	// Allow some ticks.
	time.Sleep(20 * time.Millisecond)
	if got := get(); got == 0 {
		t.Fatalf("got count=%d, want >0", got)
	}

	// Drop the last reference to the getter so cleanup can run.
	get = nil
	runtime.GC()

	// The goroutine should stop shortly after GC triggers cleanup.
	select {
	case <-stopped:
		// ok
	case <-time.After(200 * time.Millisecond):
		t.Fatal("goroutine did not stop after GC")
	}
}

func TestReloadingCounter_CleanupPanicsInBubble(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		get, _ := NewReloadingCounter(10 * time.Millisecond)
		// Let a tick occur to show useful behavior under synctest.
		time.Sleep(10 * time.Millisecond)
		synctest.Wait()
		_ = get()

		// Now drop the reference and trigger cleanup. Closing the bubbled channel
		// from outside the bubble will panic.
		get = nil
		runtime.GC()
		// Give the runtime a moment to run the cleanup.
		time.Sleep(1 * time.Millisecond)
	})
}
