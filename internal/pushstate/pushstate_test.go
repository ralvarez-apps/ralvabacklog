package pushstate

import (
	"os"
	"path/filepath"
	"testing"
)

// TestRememberAndRead checks the round trip and that a portal or project is part
// of the key, so two repos never read each other's fingerprint.
func TestRememberAndRead(t *testing.T) {
	t.Parallel()
	store, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, ok, err := store.Fingerprint("portal.test:443", "api"); err != nil || ok {
		t.Fatalf("empty store: ok=%v err=%v", ok, err)
	}
	if err := store.Remember("portal.test:443", "api", "abc"); err != nil {
		t.Fatalf("Remember: %v", err)
	}
	got, ok, err := store.Fingerprint("portal.test:443", "api")
	if err != nil || !ok || got != "abc" {
		t.Fatalf("Fingerprint = %q, %v, %v; want abc, true, nil", got, ok, err)
	}
	if _, ok, err := store.Fingerprint("portal.test:443", "web"); err != nil || ok {
		t.Fatalf("other project: ok=%v err=%v", ok, err)
	}
	if _, ok, err := store.Fingerprint("other.test:443", "api"); err != nil || ok {
		t.Fatalf("other portal: ok=%v err=%v", ok, err)
	}
}

// TestDefaultDirFollowsXDG checks the state path and that a relative
// XDG_STATE_HOME is ignored, as the XDG specification says.
func TestDefaultDirFollowsXDG(t *testing.T) {
	state := t.TempDir()
	t.Setenv("XDG_STATE_HOME", state)
	dir, err := DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir: %v", err)
	}
	if want := filepath.Join(state, "rbg", "push"); dir != want {
		t.Errorf("DefaultDir = %q, want %q", dir, want)
	}

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_STATE_HOME", "relative/state")
	dir, err = DefaultDir()
	if err != nil {
		t.Fatalf("DefaultDir: %v", err)
	}
	if want := filepath.Join(home, ".local", "state", "rbg", "push"); dir != want {
		t.Errorf("relative XDG: DefaultDir = %q, want %q", dir, want)
	}
}

// TestRememberLeavesNoTempFile checks that a write is a rename, not a partial
// file a later dry run could read.
func TestRememberLeavesNoTempFile(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if err := store.Remember("portal.test:443", "api", "abc"); err != nil {
		t.Fatalf("Remember: %v", err)
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Fatalf("store has %d entries, want 1", len(entries))
	}
}
