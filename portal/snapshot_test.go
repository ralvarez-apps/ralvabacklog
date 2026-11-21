package portal

import (
	"slices"
	"testing"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// TestSnapshot reads the whole estate of one project: identity, the mirror
// source, the HEAD the items were read at, and every item, in the library's
// order.
func TestSnapshot(t *testing.T) {
	t.Parallel()
	repo, root := initRepo(t)
	writeFile(t, root, "pending/k7f3qz-pending.md",
		"---\ntitle: Pending\npriority: p1\nsection: api\n---\nBody.\n")
	writeFile(t, root, "active/aaaaaa-active.md",
		"---\ntitle: Active\npriority: p0\nsection: api\nblocked_by: [k7f3qz]\n---\nBody.\n")
	writeFile(t, root, "done/bbbbbb-done.md",
		"---\ntitle: Done\npriority: p2\nsection: web\n---\nBody.\n")
	commitAt(t, repo, day(1))

	head, err := repo.Head()
	if err != nil {
		t.Fatal(err)
	}

	req, err := Snapshot(t.Context(), root, VisibilityFull)
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	proj := req.GetProject()
	if proj.GetSlug() != "ralvadeck" || proj.GetName() != "Ralvadeck" {
		t.Errorf("project = %q/%q, want ralvadeck/Ralvadeck", proj.GetSlug(), proj.GetName())
	}
	if !slices.Equal(proj.GetSections(), []string{"api"}) {
		t.Errorf("sections = %v, want [api]", proj.GetSections())
	}
	if req.GetSource() != backlogv1.Source_SOURCE_MIRROR {
		t.Errorf("source = %v, want SOURCE_MIRROR", req.GetSource())
	}
	if req.GetHeadCommit() != head.Hash().String() {
		t.Errorf("head = %q, want %q", req.GetHeadCommit(), head.Hash())
	}
	ids := make([]string, 0, len(req.GetItems()))
	for _, it := range req.GetItems() {
		ids = append(ids, it.GetId())
	}
	if !slices.Equal(ids, []string{"k7f3qz", "aaaaaa", "bbbbbb"}) {
		t.Errorf("item ids = %v, want pending, active, done", ids)
	}
	// The active item is blocked by a pending item, and the snapshot says so.
	for _, it := range req.GetItems() {
		if it.GetId() == "aaaaaa" && !it.GetBlocked() {
			t.Error("active item blocked by a pending one is not marked blocked")
		}
	}
}

// An empty project is a valid snapshot with no items: the push then clears the
// portal's copy instead of keeping the last one.
func TestSnapshotOfAnEmptyProject(t *testing.T) {
	t.Parallel()
	root := newBacklog(t)
	req, err := Snapshot(t.Context(), root, VisibilityFull)
	if err != nil {
		t.Fatalf("Snapshot: %v", err)
	}
	if len(req.GetItems()) != 0 {
		t.Errorf("items = %d, want 0", len(req.GetItems()))
	}
	if req.GetHeadCommit() != "" {
		t.Errorf("head = %q, want empty outside a repo", req.GetHeadCommit())
	}
}

// A backlog root without project.md has no identity to push.
func TestSnapshotWithoutProject(t *testing.T) {
	t.Parallel()
	if _, err := Snapshot(t.Context(), t.TempDir(), VisibilityFull); err == nil {
		t.Fatal("Snapshot accepted a root with no project.md")
	}
}
