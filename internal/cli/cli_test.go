package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/go-git/go-git/v5"
)

const legacyList = `# finance bus backlog

## Doing

- [ ] Wire the outbox relay  #bus  P1

## Next

- [ ] Deploy the bus features per environment  #bus  P2
  change: [fresh windows](../../libraries/go/identity/docs/changes/fresh.md)
- [ ] Clean up stale fixtures  P3

## Done

- [x] Ported the bus features on master  #bus  P2 — done 2026-11-01
`

// newRoot returns an empty backlog root with a valid project.md.
func newRoot(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "docs", "backlog")
	for _, d := range []string{"pending", "active", "done", "archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(root, "project.md"),
		[]byte("---\nslug: ralvadeck\nname: Ralvadeck\nsections: [api, ui]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return root
}

// rbgRun runs the CLI and returns the exit code and what it wrote.
func rbgRun(t *testing.T, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = Run(args, &out, &errOut)
	return code, out.String(), errOut.String()
}

func TestAddAndListAsJSON(t *testing.T) {
	root := newRoot(t)
	code, out, errOut := rbgRun(
		t,
		"add",
		"Export backlog to JSON",
		"--section",
		"api",
		"--topic",
		"export",
		"--root",
		root,
		"--output",
		"json",
	)
	if code != exitOK {
		t.Fatalf("add exit = %d, stderr = %s", code, errOut)
	}
	var created struct {
		ID    string `json:"id"`
		State string `json:"state"`
	}
	if err := json.Unmarshal([]byte(out), &created); err != nil {
		t.Fatalf("add output is not JSON: %v\n%s", err, out)
	}
	if len(created.ID) != 6 || created.State != "pending" {
		t.Fatalf("unexpected item: %+v", created)
	}

	code, out, _ = rbgRun(t, "list", "--root", root, "--output", "json")
	if code != exitOK {
		t.Fatalf("list exit = %d", code)
	}
	var listed []map[string]any
	if err := json.Unmarshal([]byte(out), &listed); err != nil || len(listed) != 1 {
		t.Fatalf("list output: err=%v items=%d\n%s", err, len(listed), out)
	}
}

func TestExitCodes(t *testing.T) {
	root := newRoot(t)
	cases := []struct {
		name string
		args []string
		want int
	}{
		{"add without title", []string{"add", "--section", "api", "--root", root}, exitUsage},
		{"add without section", []string{"add", "x", "--root", root}, exitUsage},
		{"set without fields", []string{"set", "aaaaaa", "--root", root}, exitUsage},
		{"bad state filter", []string{"list", "--state", "later", "--root", root}, exitUsage},
		{"bad reference", []string{"start", "#aaaaaa", "--root", root}, exitUsage},
		{"unknown subcommand", []string{"nope", "--root", root}, exitUsage},
		{"unknown item", []string{"start", "zzzzzz", "--root", root}, exitNotFound},
		{"missing root", []string{"list", "--root", filepath.Join(t.TempDir(), "nope")}, exitNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if code, _, _ := rbgRun(t, tc.args...); code != tc.want {
				t.Fatalf("exit = %d, want %d", code, tc.want)
			}
		})
	}
}

func TestVersionFlag(t *testing.T) {
	code, out, errOut := rbgRun(t, "--version")
	if code != exitOK {
		t.Fatalf("--version exit = %d, stderr = %s", code, errOut)
	}
	const prefix = "rbg "
	if !strings.HasPrefix(out, prefix) || strings.TrimSpace(out) == strings.TrimSpace(prefix) {
		t.Fatalf("--version output = %q", out)
	}
}

func TestRunShimWarnsAndRuns(t *testing.T) {
	var out, errOut bytes.Buffer
	code := RunShim([]string{"--version"}, &out, &errOut)
	if code != exitOK {
		t.Fatalf("shim --version exit = %d, stderr = %s", code, errOut.String())
	}
	if !strings.Contains(errOut.String(), "deprecated, use rbg instead") {
		t.Fatalf("shim stderr = %q, want deprecation warning", errOut.String())
	}
	if !strings.HasPrefix(out.String(), "rbg ") {
		t.Fatalf("shim stdout = %q, want rbg version", out.String())
	}
}

func TestTransitionConflictAndCheck(t *testing.T) {
	root := newRoot(t)
	code, out, _ := rbgRun(t, "add", "First", "--section", "api", "--root", root, "--output", "json")
	if code != exitOK {
		t.Fatalf("add exit = %d", code)
	}
	id, errStr, ok := strings.Cut(strings.Split(out, `"id": "`)[1], `"`)
	if !ok {
		t.Fatalf("add output has no id: %s (%s)", out, errStr)
	}

	if code, _, _ := rbgRun(t, "start", id, "--root", root); code != exitOK {
		t.Fatalf("first start exit = %d", code)
	}
	if code, _, _ := rbgRun(t, "start", id, "--root", root); code != exitConflict {
		t.Fatalf("second start exit = %d, want %d", code, exitConflict)
	}
	if code, _, _ := rbgRun(t, "check", "--root", root); code != exitOK {
		t.Fatalf("check on a valid root exit = %d", code)
	}

	if err := os.WriteFile(filepath.Join(root, "notes.md"), []byte("stray"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := rbgRun(t, "check", "--root", root); code != exitInvalid {
		t.Fatalf("check with a stray file exit = %d, want %d", code, exitInvalid)
	}
}

func TestSetChangesFields(t *testing.T) {
	root := newRoot(t)
	_, out, _ := rbgRun(t, "add", "First", "--section", "api", "--root", root, "--output", "json")
	id, errStr, ok := strings.Cut(strings.Split(out, `"id": "`)[1], `"`)
	if !ok {
		t.Fatalf("add output has no id: %s (%s)", out, errStr)
	}
	if code, _, errOut := rbgRun(t, "set", id, "--priority", "p0", "--section", "ui", "--root", root); code != exitOK {
		t.Fatalf("set exit = %d: %s", code, errOut)
	}
	if code, _, _ := rbgRun(t, "set", id, "--section", "nope", "--root", root); code != exitInvalid {
		t.Fatalf("set with unknown section exit = %d, want %d", code, exitInvalid)
	}
}

func TestMigrateDryRunThenWrite(t *testing.T) {
	root := newRoot(t)
	if err := os.Remove(filepath.Join(root, "project.md")); err != nil {
		t.Fatal(err)
	}
	list := filepath.Join(t.TempDir(), "bus.md")
	if err := os.WriteFile(list, []byte(legacyList), 0o644); err != nil {
		t.Fatal(err)
	}

	if code, _, _ := rbgRun(t, "migrate", list, "--dry-run", "--root", root); code != exitOK {
		t.Fatalf("dry run exit = %d", code)
	}
	if _, err := os.Stat(filepath.Join(root, "project.md")); err == nil {
		t.Fatal("dry run wrote project.md")
	}

	if code, _, errOut := rbgRun(t, "migrate", list, "--project", "bus", "--root", root); code != exitOK {
		t.Fatalf("migrate exit = %d: %s", code, errOut)
	}
	if code, _, _ := rbgRun(t, "check", "--root", root); code != exitOK {
		t.Fatalf("migrated root does not check: exit %d", code)
	}
	if code, _, _ := rbgRun(t, "migrate", list, "--root", root); code != exitConflict {
		t.Fatalf("second migrate exit = %d, want %d", code, exitConflict)
	}
}

func TestCommitOutsideRepoIsUnavailable(t *testing.T) {
	root := newRoot(t)
	code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--commit", "--root", root)
	if code != exitUnavailable {
		t.Fatalf("exit = %d, want %d (stderr %s)", code, exitUnavailable, errOut)
	}
	if items, _, _ := rbgRun(t, "list", "--root", root); items != exitOK {
		t.Fatal("the change itself should still be on disk")
	}
}

func TestCommitInRepo(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := repo.Config()
	if err != nil {
		t.Fatal(err)
	}
	cfg.User.Name, cfg.User.Email = "test", "test@example.invalid"
	if err := repo.SetConfig(cfg); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "docs", "backlog")
	if err := os.MkdirAll(filepath.Join(root, "pending"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "project.md"),
		[]byte("---\nslug: ralvadeck\nname: Ralvadeck\nsections: [api]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	if code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--commit", "--root", root); code != exitOK {
		t.Fatalf("add --commit exit = %d: %s", code, errOut)
	}
	head, err := repo.Head()
	if err != nil {
		t.Fatal(err)
	}
	commit, err := repo.CommitObject(head.Hash())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(commit.Message, "backlog: add ") {
		t.Fatalf("commit message = %q", commit.Message)
	}
}

func TestCommitRefusesOtherStagedFiles(t *testing.T) {
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := repo.Config()
	if err != nil {
		t.Fatal(err)
	}
	cfg.User.Name, cfg.User.Email = "test", "test@example.invalid"
	if err := repo.SetConfig(cfg); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "code.go"), []byte("package x\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	wt, err := repo.Worktree()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := wt.Add("code.go"); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "docs", "backlog")
	if err := os.MkdirAll(filepath.Join(root, "pending"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "project.md"),
		[]byte("---\nslug: ralvadeck\nname: Ralvadeck\nsections: [api]\n---\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, _ := rbgRun(t, "add", "First", "--section", "api", "--commit", "--root", root)
	if code != exitUnavailable {
		t.Fatalf("exit = %d, want %d when other files are staged", code, exitUnavailable)
	}
}
