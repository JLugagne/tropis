package atomicfile_test

import (
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/JLugagne/tropis/internal/pkg/atomicfile"
)

func TestWithLockSerializesConcurrentAccess(t *testing.T) {
	lockPath := filepath.Join(t.TempDir(), "test.lock")
	var active atomic.Int32
	var maxActive int32
	var wg sync.WaitGroup

	for range 6 {
		wg.Go(func() {
			err := atomicfile.WithLock(lockPath, func() error {
				cur := active.Add(1)
				for {
					prev := atomic.LoadInt32(&maxActive)
					if cur <= prev || atomic.CompareAndSwapInt32(&maxActive, prev, cur) {
						break
					}
				}
				time.Sleep(15 * time.Millisecond)
				active.Add(-1)
				return nil
			})
			if err != nil {
				t.Errorf("WithLock: %v", err)
			}
		})
	}
	wg.Wait()
	if maxActive != 1 {
		t.Fatalf("max concurrent holders = %d, want 1", maxActive)
	}
}
