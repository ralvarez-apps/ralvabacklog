package gitdates

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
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
	d, err := ForFile(t.Context(), file)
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

	d, err := ForFile(t.Context(), done)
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

	d, err := ForFile(t.Context(), done)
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
	d, err := ForFile(t.Context(), untracked)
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
	d, err := ForFile(t.Context(), file)
	if err != nil {
		t.Fatalf("repo without commits: %v", err)
	}
	if !d.CreatedAt.IsZero() || !d.DoneAt.IsZero() {
		t.Fatalf("expected zero dates, got %+v", d)
	}
}

func TestForTreeIsRelativeToTheDir(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	backlog := filepath.Join(dir, "docs", "backlog")
	writeFile(t, filepath.Join(backlog, "pending", "aaaaaa-one.md"), "one\n")
	writeFile(t, filepath.Join(backlog, "pending", "bbbbbb-two.md"), "two\n")
	writeFile(t, filepath.Join(dir, "README.md"), "outside the backlog\n")
	commitAt(t, repo, day(1))

	dates, err := ForTree(t.Context(), backlog)
	if err != nil {
		t.Fatal(err)
	}
	if len(dates) != 2 {
		t.Fatalf("got %d files, want 2: %+v", len(dates), dates)
	}
	for name := range dates {
		if name != "pending/aaaaaa-one.md" && name != "pending/bbbbbb-two.md" {
			t.Errorf("unexpected key %q", name)
		}
	}
	if !dates["pending/aaaaaa-one.md"].CreatedAt.Equal(day(1)) {
		t.Errorf("CreatedAt = %v, want %v", dates["pending/aaaaaa-one.md"].CreatedAt, day(1))
	}
}

func TestForTreeFollowsEveryRenameInOnePass(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	backlog := filepath.Join(dir, "docs", "backlog")
	old := filepath.Join(backlog, "pending", "k7f3qz-x.md")
	moved := filepath.Join(backlog, "active", "k7f3qz-x.md")
	const body = "---\ntitle: x\n---\nbody that stays the same across the move\n"

	writeFile(t, old, body)
	commitAt(t, repo, day(1))
	if err := os.Remove(old); err != nil {
		t.Fatal(err)
	}
	writeFile(t, moved, body)
	commitAt(t, repo, day(2))
	writeFile(t, moved, body+"edited later\n")
	commitAt(t, repo, day(3))

	dates, err := ForTree(t.Context(), backlog)
	if err != nil {
		t.Fatal(err)
	}
	movedDates, ok := dates["active/k7f3qz-x.md"]
	if !ok {
		t.Fatalf("the moved file is missing from %+v", dates)
	}
	if !movedDates.CreatedAt.Equal(day(1)) {
		t.Errorf("CreatedAt = %v, want %v", movedDates.CreatedAt, day(1))
	}
	if !movedDates.DoneAt.Equal(day(2)) {
		t.Errorf("DoneAt = %v, want %v", movedDates.DoneAt, day(2))
	}
}

// A commit that moves many files outside the backlog must not reach the diff:
// rename detection compares every add with every delete, so one such commit
// made a listing take half a minute. The changes it reports are only the
// backlog's own.
func TestFileChangesSeeOnlyThePrefix(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	const prefix = "docs/backlog"
	const body = "---\ntitle: x\n---\nbody that stays the same across the move\n"
	pending := filepath.Join(dir, prefix, "pending", "k7f3qz-x.md")
	active := filepath.Join(dir, prefix, "active", "k7f3qz-x.md")

	writeFile(t, pending, body)
	for _, name := range []string{"a", "b", "c"} {
		writeFile(t, filepath.Join(dir, "frontend", name+".ts"), "file "+name+"\n")
	}
	commitAt(t, repo, day(1))

	// One commit renames frontend/ to web/ and moves the item.
	if err := os.RemoveAll(filepath.Join(dir, "frontend")); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"a", "b", "c"} {
		writeFile(t, filepath.Join(dir, "web", name+".ts"), "file "+name+"\n")
	}
	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	writeFile(t, active, body)
	commitAt(t, repo, day(2))

	head, err := repo.Head()
	if err != nil {
		t.Fatal(err)
	}
	c, err := repo.CommitObject(head.Hash())
	if err != nil {
		t.Fatal(err)
	}

	got, err := fileChanges(t.Context(), c, prefix)
	if err != nil {
		t.Fatal(err)
	}
	want := []fileChange{{
		from: prefix + "/pending/k7f3qz-x.md",
		to:   prefix + "/active/k7f3qz-x.md",
	}}
	if !slices.Equal(got, want) {
		t.Fatalf("fileChanges = %+v, want %+v", got, want)
	}

	// Without a prefix the whole tree is diffed, and the frontend/ move shows up.
	all, err := fileChanges(t.Context(), c, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(all) <= len(want) {
		t.Fatalf("whole-tree diff should include the files outside the prefix, got %+v", all)
	}
}

// A listing of one HEAD walks once; a new commit moves HEAD and the next listing
// walks again. A canceled context proves the hit: a walk would return it.
func TestCacheHitsTheSameHeadAndDropsOnAMove(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	backlog := filepath.Join(dir, "docs", "backlog")
	pending := filepath.Join(backlog, "pending", "k7f3qz-x.md")
	done := filepath.Join(backlog, "done", "k7f3qz-x.md")
	const body = "---\ntitle: x\n---\nbody\n"

	writeFile(t, pending, body)
	commitAt(t, repo, day(1))

	var cache Cache
	if _, err := cache.ForTree(t.Context(), backlog); err != nil {
		t.Fatal(err)
	}

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	cached, err := cache.ForTree(ctx, backlog)
	if err != nil {
		t.Fatalf("second ForTree walked: %v", err)
	}
	if !cached["pending/k7f3qz-x.md"].CreatedAt.Equal(day(1)) {
		t.Fatalf("cached dates = %+v", cached)
	}

	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	writeFile(t, done, body)
	commitAt(t, repo, day(2))

	if _, err := cache.ForTree(ctx, backlog); !errors.Is(err, context.Canceled) {
		t.Fatalf("after a commit, ForTree = %v, want a walk and context.Canceled", err)
	}
	fresh, err := cache.ForTree(t.Context(), backlog)
	if err != nil {
		t.Fatal(err)
	}
	moved, ok := fresh["done/k7f3qz-x.md"]
	if !ok || !moved.DoneAt.Equal(day(2)) {
		t.Fatalf("fresh dates = %+v", fresh)
	}
}

func TestForTreeStopsWhenTheContextIsCancelled(t *testing.T) {
	t.Parallel()
	dir, repo := initRepo(t)
	backlog := filepath.Join(dir, "docs", "backlog")
	writeFile(t, filepath.Join(backlog, "pending", "aaaaaa-one.md"), "one")
	commitAt(t, repo, day(1))

	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, err := ForTree(ctx, backlog); !errors.Is(err, context.Canceled) {
		t.Fatalf("ForTree with a cancelled context = %v, want context.Canceled", err)
	}
}
