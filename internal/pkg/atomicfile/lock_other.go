//go:build !unix

package atomicfile

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
)

var inProcLocks sync.Map

func getMutex(key string) *sync.Mutex {
	if v, ok := inProcLocks.Load(key); ok {
		return v.(*sync.Mutex)
	}
	m := &sync.Mutex{}
	actual, _ := inProcLocks.LoadOrStore(key, m)
	return actual.(*sync.Mutex)
}

// RepoLockPath returns a deterministic lock file path keyed by canonicalRoot.
func RepoLockPath(canonicalRoot string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(canonicalRoot)))
	return filepath.Join(os.TempDir(), "tropis-"+hex.EncodeToString(sum[:8])+".lock")
}

// WithLock serializes fn in-process on platforms without syscall.Flock.
func WithLock(lockPath string, fn func() error) error {
	mu := getMutex(filepath.Clean(lockPath))
	mu.Lock()
	defer mu.Unlock()
	return fn()
}
