package backlog

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

const lockFile = ".lock"

// lockTimeout and lockPoll are variables so that tests can shorten them.
var (
	lockTimeout = 5 * time.Second
	lockPoll    = 20 * time.Millisecond
)

// acquireLock creates root/.lock exclusively, retrying until lockTimeout.
// The returned func removes the lock. A process that crashes while holding the
// lock leaves the file behind; remove it by hand once no write is running.
func acquireLock(root string) (func(), error) {
	path := filepath.Join(root, lockFile)
	deadline := time.Now().Add(lockTimeout)
	for {
		f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permFile)
		if err == nil {
			_ = f.Close()
			return func() { _ = os.Remove(path) }, nil
		}
		if !errors.Is(err, fs.ErrExist) {
			return nil, err
		}
		if time.Now().After(deadline) {
			return nil, ErrLockTimeout
		}
		time.Sleep(lockPoll)
	}
}
