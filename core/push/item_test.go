package push

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"

	"go.ralva.dev/autobacklog/core/backlog"
)

var stateDirs = []string{"pending", "active", "done", "archive"}

func day(d int) time.Time {
	return time.Date(2026, 1, d, 10, 0, 0, 0, time.UTC)
}

func writeFile(t *testing.T, root, rel, content string) {
	t.Helper()
	path := filepath.Join(root, rel)
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}

// initBacklog creates the state folders and project.md under root.
func initBacklog(t *testing.T, root string) {
	t.Helper()
	for _, dir := range stateDirs {
		if err := os.MkdirAll(filepath.Join(root, dir), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, root, "project.md", "---\nslug: ralvadeck\nname: Ralvadeck\nsections: [api]\n---\n")
}

// newBacklog creates a backlog that is not in a git repository.
func newBacklog(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "docs", "backlog")
	initBacklog(t, root)
	return root
}

// initRepo creates a git repository whose docs/backlog is empty, so the dates of
// an item come from real commits.
func initRepo(t *testing.T) (repo *git.Repository, root string) {
	t.Helper()
	dir := t.TempDir()
	repo, err := git.PlainInit(dir, false)
	if err != nil {
		t.Fatal(err)
	}
	root = filepath.Join(dir, "docs", "backlog")
	initBacklog(t, root)
	return repo, root
}

// commitAt stages every change (adds, edits, deletes) and commits it at when.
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

// fields marshals an Item and returns its JSON object as raw fields, so a test
// asserts the wire shape rather than the Go struct.
func fields(t *testing.T, item Item) map[string]json.RawMessage {
	t.Helper()
	data, err := json.Marshal(item)
	if err != nil {
		t.Fatal(err)
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(data, &out); err != nil {
		t.Fatal(err)
	}
	return out
}

func fieldNames(fields map[string]json.RawMessage) []string {
	names := make([]string, 0, len(fields))
	for name := range fields {
		names = append(names, name)
	}
	slices.Sort(names)
	return names
}

func TestItemFromBacklog(t *testing.T) {
	t.Parallel()
	created, done := day(1), day(2)
	cases := []struct {
		name string
		in   backlog.Item
		want map[string]string
	}{
		{
			name: "every field",
			in: backlog.Item{
				ID:         "k7f3qz",
				Project:    "ralvadeck",
				Title:      "Export backlog to JSON",
				Priority:   backlog.P1,
				Section:    "api",
				State:      backlog.StateArchive,
				Resolution: "dropped",
				Path:       "archive/k7f3qz-export-json.md",
				Topics:     []string{"push", "backlog"},
				BlockedBy:  []string{"aaaaaa", "other#bbbbbb"},
				Related:    []string{"ralvadeck#cccccc"},
				Body:       "Body that stays data.\n",
				Blocked:    true,
				CreatedAt:  created,
				DoneAt:     done,
			},
			want: map[string]string{
				"id":         `"k7f3qz"`,
				"project":    `"ralvadeck"`,
				"title":      `"Export backlog to JSON"`,
				"priority":   `"p1"`,
				"section":    `"api"`,
				"state":      `"archive"`,
				"resolution": `"dropped"`,
				"path":       `"archive/k7f3qz-export-json.md"`,
				"topics":     `["push","backlog"]`,
				"blocked_by": `["aaaaaa","other#bbbbbb"]`,
				"related":    `["ralvadeck#cccccc"]`,
				"body":       `"Body that stays data.\n"`,
				"blocked":    `true`,
				"created_at": `"2026-01-01T10:00:00Z"`,
				"done_at":    `"2026-01-02T10:00:00Z"`,
			},
		},
		{
			name: "uncommitted pending item",
			in: backlog.Item{
				ID:       "aaaaaa",
				Project:  "ralvadeck",
				Title:    "New",
				Priority: backlog.P2,
				Section:  "api",
				State:    backlog.StatePending,
				Path:     "pending/aaaaaa-new.md",
				Body:     "Body.\n",
			},
			want: map[string]string{
				"id":         `"aaaaaa"`,
				"project":    `"ralvadeck"`,
				"title":      `"New"`,
				"priority":   `"p2"`,
				"section":    `"api"`,
				"state":      `"pending"`,
				"resolution": `""`,
				"path":       `"pending/aaaaaa-new.md"`,
				"topics":     `[]`,
				"blocked_by": `[]`,
				"related":    `[]`,
				"body":       `"Body.\n"`,
				"blocked":    `false`,
				"created_at": `null`,
				"done_at":    `null`,
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got := fields(t, ItemFromBacklog(tc.in))
			if len(got) != len(tc.want) {
				t.Fatalf("got fields %v, want %d fields", fieldNames(got), len(tc.want))
			}
			for name, want := range tc.want {
				raw, ok := got[name]
				if !ok {
					t.Errorf("missing field %q", name)
					continue
				}
				if string(raw) != want {
					t.Errorf("%s = %s, want %s", name, raw, want)
				}
			}
		})
	}
}

// A forbidden key is rejected while reading the item, so it never reaches the
// mapping and can never be pushed: only the folder sets the state and only git
// sets the dates.
func TestForbiddenFrontmatterKeysNeverReachTheItem(t *testing.T) {
	t.Parallel()
	cases := []struct{ name, line string }{
		{"status", "status: active\n"},
		{"created_at", "created_at: 2026-01-01T10:00:00Z\n"},
		{"done_at", "done_at: 2026-01-01T10:00:00Z\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := newBacklog(t)
			doc := "---\ntitle: x\npriority: p0\nsection: api\n" + tc.line + "---\n"
			writeFile(t, root, "pending/aaaaaa-x.md", doc)
			_, err := backlog.ListItems(t.Context(), root, backlog.Filter{})
			if !errors.Is(err, backlog.ErrInvalidFrontmatter) {
				t.Fatalf("ListItems = %v, want ErrInvalidFrontmatter", err)
			}
		})
	}
}

// A transition is a rename. The mapping takes the new state and path from the
// folder, keeps created_at from the first commit, and takes done_at from the
// move, because git follows the rename.
func TestRenameMapsTheNewStateAndBothDates(t *testing.T) {
	t.Parallel()
	repo, root := initRepo(t)
	const body = "---\ntitle: Ship it\npriority: p1\nsection: api\ntopics: [push]\n---\n" +
		"Body that stays the same across the move.\n"
	pending := filepath.Join(root, "pending", "k7f3qz-ship-it.md")

	writeFile(t, root, "pending/k7f3qz-ship-it.md", body)
	commitAt(t, repo, day(1))

	if err := os.Remove(pending); err != nil {
		t.Fatal(err)
	}
	writeFile(t, root, "done/k7f3qz-ship-it.md", body)
	commitAt(t, repo, day(2))

	items, err := backlog.ListItems(t.Context(), root, backlog.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	got := ItemFromBacklog(items[0])
	if got.State != "done" {
		t.Errorf("State = %q, want done", got.State)
	}
	if got.Path != "done/k7f3qz-ship-it.md" {
		t.Errorf("Path = %q, want the new folder", got.Path)
	}
	if got.CreatedAt == nil || !got.CreatedAt.Equal(day(1)) {
		t.Errorf("CreatedAt = %v, want the first commit %v", got.CreatedAt, day(1))
	}
	if got.DoneAt == nil || !got.DoneAt.Equal(day(2)) {
		t.Errorf("DoneAt = %v, want the move %v", got.DoneAt, day(2))
	}
	if got.Body != "Body that stays the same across the move.\n" {
		t.Errorf("Body = %q, want it verbatim", got.Body)
	}
	if !slices.Equal(got.Topics, []string{"push"}) {
		t.Errorf("Topics = %v, want [push]", got.Topics)
	}
}
