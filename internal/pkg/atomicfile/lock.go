//go:build unix

package atomicfile

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"sync"
	"syscall"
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

// RepoLockPath returns a deterministic lock file path in the OS temporary
// directory keyed by the canonical repository root, so lock files never
// pollute the Git working tree.
func RepoLockPath(canonicalRoot string) string {
	sum := sha256.Sum256([]byte(filepath.Clean(canonicalRoot)))
	return filepath.Join(os.TempDir(), "tropis-"+hex.EncodeToString(sum[:8])+".lock")
}

// WithLock acquires an exclusive in-process and cross-process advisory file
// lock on lockPath while running fn.
func WithLock(lockPath string, fn func() error) error {
	clean := filepath.Clean(lockPath)
	mu := getMutex(clean)
	mu.Lock()
	defer mu.Unlock()

	if err := os.MkdirAll(filepath.Dir(clean), 0o750); err != nil {
		return err
	}
	f, err := os.OpenFile(clean, os.O_CREATE|os.O_RDWR, 0o600) //nolint:gosec // lock file path is generated from canonical repo root
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()

	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	defer func() { _ = syscall.Flock(int(f.Fd()), syscall.LOCK_UN) }()

	return fn()
}
