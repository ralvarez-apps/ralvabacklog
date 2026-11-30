package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

// TestFSWatcherReportsAWrite exercises the production watcher against a real
// directory: the fake in the command test proves the loop, this proves the
// subscription.
func TestFSWatcherReportsAWrite(t *testing.T) {
	dir := t.TempDir()
	w, err := newFSWatcher([]watchRoot{{path: dir, recursive: true}})
	if err != nil {
		t.Fatalf("newFSWatcher: %v", err)
	}
	defer func() {
		if err := w.Close(); err != nil {
			t.Errorf("Close: %v", err)
		}
	}()

	file := filepath.Join(dir, "note.md")
	if err := os.WriteFile(file, []byte("x"), 0o600); err != nil {
		t.Fatal(err)
	}
	select {
	case got := <-w.Events():
		if got != file {
			t.Errorf("event = %q, want %q", got, file)
		}
	case <-time.After(watchWait):
		t.Fatalf("no event for %s", file)
	}
}

// TestTargetForIgnoresIndexChurn: a ref move belongs to its repo, but git
// rewriting its index is not a backlog change.
func TestTargetForIgnoresIndexChurn(t *testing.T) {
	watched := []watchTarget{{
		target: target{repoPath: "/repo"},
		prefixes: []string{
			"/repo/docs/backlog",
			"/repo/.git/refs",
			"/repo/.git/HEAD",
			"/repo/.git/packed-refs",
		},
	}}
	cases := []struct {
		path string
		want bool
	}{
		{"/repo/docs/backlog/pending/k7f3qz-x.md", true},
		{"/repo/.git/refs/heads/main", true},
		{"/repo/.git/HEAD", true},
		{"/repo/.git/packed-refs", true},
		{"/repo/.git/index", false},
		{"/repo/docs/backlog-other/x.md", false},
	}
	for _, tc := range cases {
		if _, ok := targetFor(watched, tc.path); ok != tc.want {
			t.Errorf("targetFor(%q) matched = %v, want %v", tc.path, ok, tc.want)
		}
	}
}

// TestGitDirsFindsALinkedWorktree: the worktree's private git directory holds
// HEAD, and its refs live in the main checkout.
func TestGitDirsFindsALinkedWorktree(t *testing.T) {
	base := t.TempDir()
	mainGit := filepath.Join(base, "main", ".git")
	private := filepath.Join(mainGit, "worktrees", "wt")
	worktree := filepath.Join(base, "wt")
	for _, dir := range []string{filepath.Join(mainGit, "refs", "heads"), private, worktree} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(private, "commondir"), []byte("../..\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	dotGit := "gitdir: ../main/.git/worktrees/wt\n"
	if err := os.WriteFile(filepath.Join(worktree, ".git"), []byte(dotGit), 0o600); err != nil {
		t.Fatal(err)
	}
	gitDir, commonDir, ok := gitDirs(worktree)
	if !ok {
		t.Fatal("gitDirs found no git directories")
	}
	if gitDir != private {
		t.Errorf("gitDir = %q, want %q", gitDir, private)
	}
	if commonDir != mainGit {
		t.Errorf("commonDir = %q, want %q", commonDir, mainGit)
	}

	gitDir, commonDir, ok = gitDirs(filepath.Join(base, "main"))
	if !ok || gitDir != mainGit || commonDir != mainGit {
		t.Errorf("main checkout: gitDir=%q commonDir=%q ok=%v", gitDir, commonDir, ok)
	}
}
