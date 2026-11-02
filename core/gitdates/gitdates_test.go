package gitdates

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

// gitIn runs git in dir with a fixed author and committer date.
func gitIn(t *testing.T, dir, date string, args ...string) {
	t.Helper()
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	cmd.Env = append(os.Environ(),
		"GIT_AUTHOR_NAME=test", "GIT_AUTHOR_EMAIL=test@example.invalid",
		"GIT_COMMITTER_NAME=test", "GIT_COMMITTER_EMAIL=test@example.invalid",
		"GIT_AUTHOR_DATE="+date, "GIT_COMMITTER_DATE="+date,
	)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("git %v: %v\n%s", args, err, out)
	}
}

func TestForFileOutsideRepo(t *testing.T) {
	file := filepath.Join(t.TempDir(), "x.md")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := ForFile(file)
	if err != nil {
		t.Fatalf("ForFile outside a repo: %v", err)
	}
	if !d.CreatedAt.IsZero() || !d.DoneAt.IsZero() {
		t.Fatalf("expected zero dates, got %+v", d)
	}
}

func TestForFileDatesFollowTheMove(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	gitIn(t, repo, "2026-01-01T10:00:00Z", "init", "-q")
	pending := filepath.Join(repo, "docs", "pending", "k7f3qz-x.md")
	done := filepath.Join(repo, "docs", "done", "k7f3qz-x.md")
	if err := os.MkdirAll(filepath.Dir(pending), 0o755); err != nil {
		t.Fatal(err)
	}
	const body = "---\ntitle: x\n---\nbody that stays the same across the move\n"
	if err := os.WriteFile(pending, []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "2026-01-01T10:00:00Z", "add", ".")
	gitIn(t, repo, "2026-01-01T10:00:00Z", "commit", "-q", "-m", "add")

	if err := os.MkdirAll(filepath.Dir(done), 0o755); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "2026-01-02T10:00:00Z", "mv", "docs/pending/k7f3qz-x.md", "docs/done/k7f3qz-x.md")
	gitIn(t, repo, "2026-01-02T10:00:00Z", "commit", "-q", "-m", "done")

	if err := os.WriteFile(done, []byte(body+"edited later\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	gitIn(t, repo, "2026-01-03T10:00:00Z", "commit", "-q", "-am", "edit")

	d, err := ForFile(done)
	if err != nil {
		t.Fatal(err)
	}
	wantCreated := time.Date(2026, 1, 1, 10, 0, 0, 0, time.UTC)
	wantDone := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
	if !d.CreatedAt.Equal(wantCreated) {
		t.Errorf("CreatedAt = %v, want %v", d.CreatedAt, wantCreated)
	}
	if !d.DoneAt.Equal(wantDone) {
		t.Errorf("DoneAt = %v, want %v (the move, not the later edit)", d.DoneAt, wantDone)
	}
}

func TestForFileUncommitted(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	repo := t.TempDir()
	gitIn(t, repo, "2026-01-01T10:00:00Z", "init", "-q")
	file := filepath.Join(repo, "k7f3qz-x.md")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	d, err := ForFile(file)
	if err != nil {
		t.Fatal(err)
	}
	if !d.CreatedAt.IsZero() || !d.DoneAt.IsZero() {
		t.Fatalf("uncommitted file should have zero dates, got %+v", d)
	}
}
