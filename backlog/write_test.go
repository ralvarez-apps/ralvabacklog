package backlog

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestAllocIDWith(t *testing.T) {
	t.Parallel()

	t.Run("skips taken and existing files", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		existing := filepath.Join(root, dirOf(StatePending), "bbbbbb-test-item.md")
		if err := os.MkdirAll(filepath.Dir(existing), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(existing, []byte("old"), 0o600); err != nil {
			t.Fatal(err)
		}
		seq := []string{"aaaaaa", "bbbbbb", "cccccc"}
		i := 0
		gen := func() (string, error) {
			id := seq[i]
			i++
			return id, nil
		}
		taken := map[string]State{"aaaaaa": StatePending}
		id, rel, err := allocIDWith(gen, root, StatePending, "Test Item", "body", taken)
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		wantRel := filepath.Join(dirOf(StatePending), "cccccc-test-item.md")
		if id != "cccccc" || rel != wantRel {
			t.Fatalf("got (%q, %q), want (%q, %q)", id, rel, "cccccc", wantRel)
		}
		if got, err := os.ReadFile(filepath.Join(root, rel)); err != nil || string(got) != "body" {
			t.Fatalf("created file = %q, err = %v", got, err)
		}
	})

	t.Run("returns error after exhausting attempts", func(t *testing.T) {
		t.Parallel()
		root := t.TempDir()
		gen := func() (string, error) { return "aaaaaa", nil }
		taken := map[string]State{"aaaaaa": StateDone}
		_, _, err := allocIDWith(gen, root, StatePending, "Test", "body", taken)
		want := fmt.Sprintf("backlog: no free id after %d attempts", maxIDAttempts)
		if err == nil || err.Error() != want {
			t.Fatalf("err = %v, want %q", err, want)
		}
	})

	t.Run("propagates generator error", func(t *testing.T) {
		t.Parallel()
		sentinel := errors.New("rand failed")
		gen := func() (string, error) { return "", sentinel }
		_, _, err := allocIDWith(gen, t.TempDir(), StatePending, "Test", "body", nil)
		if !errors.Is(err, sentinel) {
			t.Fatalf("err = %v, want %v", err, sentinel)
		}
	})
}
