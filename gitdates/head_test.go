package gitdates

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/go-git/go-git/v5"
)

// TestHead reports the commit HEAD points at, and nothing outside a repository
// or in one without commits.
func TestHead(t *testing.T) {
	t.Parallel()
	t.Run("commit", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		repo, err := git.PlainInit(dir, false)
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, "a.md"), []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		wt, err := repo.Worktree()
		if err != nil {
			t.Fatal(err)
		}
		if err := wt.AddWithOptions(&git.AddOptions{All: true}); err != nil {
			t.Fatal(err)
		}
		hash, err := wt.Commit("one", &git.CommitOptions{})
		if err != nil {
			t.Fatal(err)
		}
		got, err := Head(dir)
		if err != nil {
			t.Fatalf("Head: %v", err)
		}
		if got != hash.String() {
			t.Errorf("Head = %q, want %q", got, hash)
		}
	})
	t.Run("empty repository", func(t *testing.T) {
		t.Parallel()
		dir := t.TempDir()
		if _, err := git.PlainInit(dir, false); err != nil {
			t.Fatal(err)
		}
		got, err := Head(dir)
		if err != nil {
			t.Fatalf("Head: %v", err)
		}
		if got != "" {
			t.Errorf("Head = %q, want empty", got)
		}
	})
	t.Run("outside a repository", func(t *testing.T) {
		t.Parallel()
		got, err := Head(t.TempDir())
		if err != nil {
			t.Fatalf("Head: %v", err)
		}
		if got != "" {
			t.Errorf("Head = %q, want empty", got)
		}
	})
}
