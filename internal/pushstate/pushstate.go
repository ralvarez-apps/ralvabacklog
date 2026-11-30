// Package pushstate remembers the fingerprint of the last successful push per
// portal and project, so `rdk push --dry-run` can say what changed without
// dialing. It is a cache, not a source of truth: a missing entry costs an
// "unknown", never a wrong answer.
package pushstate

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

const (
	// dirPerm keeps the cache private: the state names local paths.
	dirPerm = 0o700
	// filePerm is enough for the process that owns the cache.
	filePerm = 0o600
	// appDir is the rdk subdirectory of the XDG state directory.
	appDir = "rdk"
	// pushDir holds one file per portal and project.
	pushDir = "push"
	// defaultState is the XDG fallback below $HOME.
	defaultState = ".local/state"
)

// Store is a directory of fingerprints. The zero value is not usable; call Open.
type Store struct {
	dir string
}

// Open returns the store at dir, or the default state directory when dir is
// empty. It creates nothing until the first Remember.
func Open(dir string) (*Store, error) {
	if dir == "" {
		defaultDir, err := DefaultDir()
		if err != nil {
			return nil, err
		}
		dir = defaultDir
	}
	return &Store{dir: dir}, nil
}

// DefaultDir is $XDG_STATE_HOME/rdk/push, falling back to
// $HOME/.local/state/rdk/push. A relative XDG_STATE_HOME is ignored, as the
// specification requires.
func DefaultDir() (string, error) {
	if state := os.Getenv("XDG_STATE_HOME"); filepath.IsAbs(state) {
		return filepath.Join(state, appDir, pushDir), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("push state: home directory: %w", err)
	}
	return filepath.Join(home, defaultState, appDir, pushDir), nil
}

// Fingerprint returns the last fingerprint for a portal and project. ok is false
// when this pair was never pushed from this machine.
func (s *Store) Fingerprint(portal, project string) (fingerprint string, ok bool, err error) {
	raw, err := os.ReadFile(s.path(portal, project))
	if errors.Is(err, fs.ErrNotExist) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("push state: read: %w", err)
	}
	fingerprint = strings.TrimSpace(string(raw))
	if fingerprint == "" {
		return "", false, nil
	}
	return fingerprint, true, nil
}

// Remember stores the fingerprint of a push that the portal accepted.
func (s *Store) Remember(portal, project, fingerprint string) error {
	if err := os.MkdirAll(s.dir, dirPerm); err != nil {
		return fmt.Errorf("push state: create %s: %w", s.dir, err)
	}
	tmp, err := os.CreateTemp(s.dir, ".fingerprint-*")
	if err != nil {
		return fmt.Errorf("push state: create temp: %w", err)
	}
	name := tmp.Name()
	defer func() { _ = os.Remove(name) }()
	if _, err := tmp.WriteString(fingerprint + "\n"); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("push state: write: %w", err)
	}
	if err := tmp.Chmod(filePerm); err != nil {
		_ = tmp.Close()
		return fmt.Errorf("push state: chmod: %w", err)
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("push state: close: %w", err)
	}
	if err := os.Rename(name, s.path(portal, project)); err != nil {
		return fmt.Errorf("push state: rename: %w", err)
	}
	return nil
}

// path names one entry by a digest, so a portal address or a project slug can
// never escape the store.
func (s *Store) path(portal, project string) string {
	sum := sha256.Sum256([]byte(portal + "\x00" + project))
	return filepath.Join(s.dir, hex.EncodeToString(sum[:]))
}
