package backlog

import (
	"errors"
	"testing"
	"time"
)

//nolint:paralleltest // it shortens the package's lock timing for its own run.
func TestAcquireLockExcludesAndReleases(t *testing.T) {
	prevTimeout, prevPoll := lockTimeout, lockPoll
	t.Cleanup(func() { lockTimeout, lockPoll = prevTimeout, prevPoll })
	lockTimeout, lockPoll = 60*time.Millisecond, 5*time.Millisecond

	root := t.TempDir()
	release, err := acquireLock(root)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := acquireLock(root); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("second lock: got %v, want ErrLockTimeout", err)
	}
	release()
	again, err := acquireLock(root)
	if err != nil {
		t.Fatalf("lock after release: %v", err)
	}
	again()
}
