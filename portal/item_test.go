package portal

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing/object"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/ralvabacklog/backlog"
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
	if _, err := wt.Commit("snapshot", &git.CommitOptions{Author: sig, Committer: sig}); err != nil {
		t.Fatal(err)
	}
}

// TestNewItem covers every field of the wire message, including the enums and the
// two timestamps, so a field added to backlog.Item and not mapped here fails.
func TestNewItem(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   backlog.Item
		want *backlogv1.Item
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
				CreatedAt:  day(1),
				DoneAt:     day(2),
			},
			want: &backlogv1.Item{
				Id:         "k7f3qz",
				Project:    "ralvadeck",
				Title:      "Export backlog to JSON",
				Priority:   backlogv1.Priority_PRIORITY_P1,
				Section:    "api",
				State:      backlogv1.State_STATE_ARCHIVE,
				Resolution: "dropped",
				Path:       "archive/k7f3qz-export-json.md",
				Topics:     []string{"push", "backlog"},
				BlockedBy:  []string{"aaaaaa", "other#bbbbbb"},
				Related:    []string{"ralvadeck#cccccc"},
				Body:       "Body that stays data.\n",
				Blocked:    true,
				CreatedAt:  timestamppb.New(day(1)),
				DoneAt:     timestamppb.New(day(2)),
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
			want: &backlogv1.Item{
				Id:       "aaaaaa",
				Project:  "ralvadeck",
				Title:    "New",
				Priority: backlogv1.Priority_PRIORITY_P2,
				Section:  "api",
				State:    backlogv1.State_STATE_PENDING,
				Path:     "pending/aaaaaa-new.md",
				Body:     "Body.\n",
			},
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			got, err := NewItem(tc.in, VisibilityFull)
			if err != nil {
				t.Fatalf("NewItem: %v", err)
			}
			if !proto.Equal(got, tc.want) {
				t.Errorf("NewItem = %v, want %v", got, tc.want)
			}
		})
	}
}

// An enum the wire does not name fails here rather than reaching the portal as
// STATE_UNSPECIFIED, where the error would name the snapshot and not the item.
func TestNewItemRejectsUnknownEnums(t *testing.T) {
	t.Parallel()
	base := backlog.Item{ID: "aaaaaa", Title: "x", Section: "api"}
	unknownPriority := base
	unknownPriority.Priority = "p9"
	unknownPriority.State = backlog.StatePending
	unknownState := base
	unknownState.Priority = backlog.P0
	unknownState.State = "frozen"
	for name, in := range map[string]backlog.Item{
		"priority": unknownPriority,
		"state":    unknownState,
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := NewItem(in, VisibilityFull); err == nil {
				t.Fatal("NewItem accepted an unknown enum")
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
			_, err := backlog.List(t.Context(), root, backlog.Filter{})
			if !errors.Is(err, backlog.ErrInvalidFrontmatter) {
				t.Fatalf("List = %v, want ErrInvalidFrontmatter", err)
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

	items, err := backlog.List(t.Context(), root, backlog.Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items, want 1", len(items))
	}
	got, err := NewItem(items[0], VisibilityFull)
	if err != nil {
		t.Fatal(err)
	}
	if got.GetState() != backlogv1.State_STATE_DONE {
		t.Errorf("State = %v, want STATE_DONE", got.GetState())
	}
	if got.GetPath() != "done/k7f3qz-ship-it.md" {
		t.Errorf("Path = %q, want the new folder", got.GetPath())
	}
	if !got.GetCreatedAt().AsTime().Equal(day(1)) {
		t.Errorf("CreatedAt = %v, want the first commit %v", got.GetCreatedAt(), day(1))
	}
	if !got.GetDoneAt().AsTime().Equal(day(2)) {
		t.Errorf("DoneAt = %v, want the move %v", got.GetDoneAt(), day(2))
	}
	if got.GetBody() != "Body that stays the same across the move.\n" {
		t.Errorf("Body = %q, want it verbatim", got.GetBody())
	}
	if !slices.Equal(got.GetTopics(), []string{"push"}) {
		t.Errorf("Topics = %v, want [push]", got.GetTopics())
	}
}

// A titles-only project sends no body: the field is empty on the wire, which is
// the only version of "redacted" that cannot leak.
func TestTitlesOnlySendsNoBody(t *testing.T) {
	t.Parallel()
	in := backlog.Item{
		ID: "aaaaaa", Project: "private", Title: "Visible title", Priority: backlog.P1,
		Section: "api", State: backlog.StatePending, Path: "pending/aaaaaa-x.md",
		Body: "Text that must not leave the repo.\n",
	}
	full, err := NewItem(in, VisibilityFull)
	if err != nil {
		t.Fatal(err)
	}
	if full.GetBody() == "" {
		t.Fatal("a full project lost its body")
	}
	hidden, err := NewItem(in, VisibilityTitlesOnly)
	if err != nil {
		t.Fatal(err)
	}
	if hidden.GetBody() != "" {
		t.Errorf("titles-only body = %q, want empty", hidden.GetBody())
	}
	if hidden.GetTitle() != in.Title {
		t.Errorf("titles-only title = %q, want it kept", hidden.GetTitle())
	}
}
