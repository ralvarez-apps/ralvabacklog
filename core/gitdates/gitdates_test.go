package gitdates

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
)

func day(d int) time.Time {
	return time.Date(2026, 1, d, 10, 0, 0, 0, time.UTC)
}

// commitAt stages every change in the work tree (adds, edits, deletes) and commits it at when.
func commitAt(t *testing.T, repo *git.Repository, when time.Time) {
	t.Helper()
	wt, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if err := wt.AddWithOptions(&git.AddOptions{All: true}); err != nil {
		t.Fatal(err)
	}
	sig := &object.Signature{Name: "test", Email: "test@example.invalid", When: when}
	if _, err := wt.Commit("commit", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

func initRepo(t *testing.T) (string, *git.Repository) {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	return dir, repo
}

func TestForFileOutsideRepo(t *testing.T) {
	t.Parallel()
	file := filepath.Join(t.TempDir(), "x.md")
	writeFile(t, file, "x")
	d, err := ForFile(file)
	if err != nil {
		t.Fatalf("ForFile outside a repo: %v", err)
	}
	if !d.CreatedAt.IsZero() || !d.DoneAt.IsZero() {
		t.Fatalf("expected zero dates, got %+v", d)
	}
}

func TestForFileDatesFollowTheMove(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	pending := filepath.Join(dir, "docs", "pending", "k7f3qz-x.md")
	done := filepath.Join(dir, "docs", "done", "k7f3qz-x.md")
	const body = "---\ntitle: x\n---\nbody that stays the same across the move\n"

	writeFile(t, pending, body)
	commitAt(t, repo, day(1))

	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	writeFile(t, done, body)
	commitAt(t, repo, day(2))

	writeFile(t, done, body+"edited later\n")
	commitAt(t, repo, day(3))

	d, err := ForFile(done)
	if err != nil {
		t.Fatal(err)
	}
	if !d.CreatedAt.Equal(day(1)) {
		t.Errorf("CreatedAt = %v, want %v", d.CreatedAt, day(1))
	}
	if !d.DoneAt.Equal(day(2)) {
		t.Errorf("DoneAt = %v, want %v (the move, not the later edit)", d.DoneAt, day(2))
	}
}

func TestForFileOldestAddWinsAfterReadd(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	pending := filepath.Join(dir, "docs", "pending", "k7f3qz-x.md")
	done := filepath.Join(dir, "docs", "done", "k7f3qz-x.md")
	const body = "---\ntitle: x\n---\nbody\n"

	writeFile(t, pending, body)
	commitAt(t, repo, day(1)) // first add
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	commitAt(t, repo, day(2)) // deleted
	writeFile(t, pending, body)
	commitAt(t, repo, day(3)) // added again under the same name
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	writeFile(t, done, body)
	commitAt(t, repo, day(4)) // moved to done

	d, err := ForFile(done)
	if err != nil {
		t.Fatal(err)
	}
	if !d.CreatedAt.Equal(day(1)) {
		t.Errorf("CreatedAt = %v, want the first add %v", d.CreatedAt, day(1))
	}
	if !d.DoneAt.Equal(day(4)) {
		t.Errorf("DoneAt = %v, want the move %v", d.DoneAt, day(4))
	}
}

func TestForFileUncommittedInRepoWithHistory(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	writeFile(t, filepath.Join(dir, "k7f3qz-x.md"), "x")
	commitAt(t, repo, day(1))

	untracked := filepath.Join(dir, "aaaaaa-y.md")
	writeFile(t, untracked, "y")
	d, err := ForFile(untracked)
	if err != nil {
		t.Fatal(err)
	}
	if !d.CreatedAt.IsZero() || !d.DoneAt.IsZero() {
		t.Fatalf("untracked file should have zero dates, got %+v", d)
	}
}

func TestForFileRepoWithoutCommits(t *testing.T) {
	t.Parallel()
	dir, _ := initRepo(t)
	file := filepath.Join(dir, "k7f3qz-x.md")
	writeFile(t, file, "x")
	d, err := ForFile(file)
	if err != nil {
		t.Fatalf("repo without commits: %v", err)
	}
	if !d.CreatedAt.IsZero() || !d.DoneAt.IsZero() {
		t.Fatalf("expected zero dates, got %+v", d)
	}
}
