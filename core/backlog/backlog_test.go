package backlog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const firstItem = "---\ntitle: Export backlog to JSON\npriority: p1\nsection: api\ntopics: [export]\nblocked_by: [bbbbbb]\n---\nFirst body.\n"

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

func readFile(t *testing.T, root, rel string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, rel))
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// newBacklog creates an empty backlog root with a valid project.md.
func newBacklog(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "docs", "backlog")
	for _, d := range []string{"pending", "active", "done", "archive"} {
		if err := os.MkdirAll(filepath.Join(root, d), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	writeFile(t, root, "project.md", "---\nslug: ralvadeck\nname: Ralvadeck\nsections: [api, ui]\n---\nProject body.\n")
	return root
}

// fixture is a backlog with one item in each state. aaaaaa is blocked by bbbbbb.
func fixture(t *testing.T) string {
	t.Helper()
	root := newBacklog(t)
	writeFile(t, root, "pending/aaaaaa-export-json.md", firstItem)
	writeFile(t, root, "pending/bbbbbb-second.md", "---\ntitle: Second\npriority: p2\nsection: api\n---\n")
	writeFile(t, root, "done/cccccc-third.md", "---\ntitle: Third\npriority: p0\nsection: ui\ntopics: [cli]\n---\n")
	writeFile(
		t,
		root,
		"archive/dddddd-fourth.md",
		"---\ntitle: Fourth\npriority: p3\nsection: api\nblocked_by: [cccccc]\nresolution: dropped\n---\n",
	)
	return root
}

func idsOf(items []Item) string {
	ids := make([]string, len(items))
	for i := range items {
		ids[i] = items[i].ID
	}
	return strings.Join(ids, ",")
}

func TestListProjects(t *testing.T) {
	t.Parallel()
	projects, err := ListProjects(fixture(t))
	if err != nil {
		t.Fatal(err)
	}
	if len(projects) != 1 || projects[0].Slug != "ralvadeck" || len(projects[0].Sections) != 2 {
		t.Fatalf("unexpected projects: %+v", projects)
	}
}

func TestListItemsOrderAndDerivedFields(t *testing.T) {
	t.Parallel()
	items, err := ListItems(t.Context(), fixture(t), Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if got := idsOf(items); got != "aaaaaa,bbbbbb,cccccc,dddddd" {
		t.Fatalf("order = %s, want state order then id", got)
	}
	wantBlocked := map[string]bool{"aaaaaa": true, "bbbbbb": false, "cccccc": false, "dddddd": false}
	for _, it := range items {
		if it.Blocked != wantBlocked[it.ID] {
			t.Errorf("%s: Blocked = %v, want %v", it.ID, it.Blocked, wantBlocked[it.ID])
		}
		if it.Project != "ralvadeck" {
			t.Errorf("%s: Project = %q", it.ID, it.Project)
		}
		if !it.CreatedAt.IsZero() {
			t.Errorf("%s: uncommitted file should have zero CreatedAt", it.ID)
		}
	}
	first := items[0]
	if first.State != StatePending || first.Path != "pending/aaaaaa-export-json.md" || first.Body != "First body.\n" {
		t.Fatalf("unexpected first item: %+v", first)
	}
}

func TestListItemsFilters(t *testing.T) {
	t.Parallel()
	root := fixture(t)
	blocked := true
	cases := []struct {
		name string
		f    Filter
		want string
	}{
		{"pending only", Filter{States: []State{StatePending}}, "aaaaaa,bbbbbb"},
		{"blocked", Filter{Blocked: &blocked}, "aaaaaa"},
		{"topic", Filter{Topic: "cli"}, "cccccc"},
		{"priority", Filter{Priorities: []Priority{P0}}, "cccccc"},
		{"section", Filter{Section: "api"}, "aaaaaa,bbbbbb,dddddd"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			items, err := ListItems(t.Context(), root, tc.f)
			if err != nil {
				t.Fatal(err)
			}
			if got := idsOf(items); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestGetItem(t *testing.T) {
	t.Parallel()
	root := fixture(t)
	it, err := GetItem(t.Context(), root, Ref{ID: "aaaaaa"})
	if err != nil || it.Title != "Export backlog to JSON" || !it.Blocked {
		t.Fatalf("GetItem = %+v, %v", it, err)
	}
	if _, err := GetItem(t.Context(), root, Ref{Project: "ralvadeck", ID: "bbbbbb"}); err != nil {
		t.Fatalf("qualified ref: %v", err)
	}
	if _, err := GetItem(t.Context(), root, Ref{Project: "other", ID: "bbbbbb"}); !errors.Is(err, ErrItemNotFound) {
		t.Fatalf("other project: got %v, want ErrItemNotFound", err)
	}
	if _, err := GetItem(t.Context(), root, Ref{ID: "zzzzzz"}); !errors.Is(err, ErrItemNotFound) {
		t.Fatalf("missing id: got %v, want ErrItemNotFound", err)
	}
}

func TestGetItemDuplicateID(t *testing.T) {
	t.Parallel()
	root := fixture(t)
	writeFile(t, root, "active/bbbbbb-copy.md", "---\ntitle: Copy\npriority: p2\nsection: api\n---\n")
	if _, err := GetItem(t.Context(), root, Ref{ID: "bbbbbb"}); !errors.Is(err, ErrDuplicateID) {
		t.Fatalf("got %v, want ErrDuplicateID", err)
	}
}

func TestMissingRootOrProject(t *testing.T) {
	t.Parallel()
	if _, err := ListProjects(filepath.Join(t.TempDir(), "nope")); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("missing root: got %v", err)
	}
	root := newBacklog(t)
	if err := os.Remove(filepath.Join(root, "project.md")); err != nil {
		t.Fatal(err)
	}
	if _, err := ListItems(t.Context(), root, Filter{}); !errors.Is(err, ErrRootNotFound) {
		t.Fatalf("missing project.md: got %v", err)
	}
}

func TestCheckValidBacklog(t *testing.T) {
	t.Parallel()
	if err := Check(fixture(t)); err != nil {
		t.Fatalf("valid backlog rejected: %v", err)
	}
}

func TestCheckReportsEachProblem(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name   string
		mutate func(root string)
		wantIs error // nil: any error is accepted
	}{
		{"unknown section", func(root string) {
			writeFile(t, root, "pending/eeeeee-x.md", "---\ntitle: x\npriority: p2\nsection: nope\n---\n")
		}, ErrUnknownSection},
		{"unknown blocker", func(root string) {
			writeFile(
				t,
				root,
				"pending/eeeeee-x.md",
				"---\ntitle: x\npriority: p2\nsection: api\nblocked_by: [ffffff]\n---\n",
			)
		}, ErrUnknownBlocker},
		{"duplicate id", func(root string) {
			writeFile(t, root, "active/bbbbbb-copy.md", "---\ntitle: x\npriority: p2\nsection: api\n---\n")
		}, ErrDuplicateID},
		{"status is forbidden", func(root string) {
			writeFile(
				t,
				root,
				"pending/eeeeee-x.md",
				"---\ntitle: x\npriority: p2\nsection: api\nstatus: pending\n---\n",
			)
		}, ErrInvalidFrontmatter},
		{"bad file name", func(root string) {
			writeFile(t, root, "pending/X-bad.md", "---\ntitle: x\npriority: p2\nsection: api\n---\n")
		}, ErrInvalidFrontmatter},
		{"resolution outside archive", func(root string) {
			writeFile(
				t,
				root,
				"pending/eeeeee-x.md",
				"---\ntitle: x\npriority: p2\nsection: api\nresolution: dropped\n---\n",
			)
		}, ErrInvalidFrontmatter},
		{"stray file in root", func(root string) {
			writeFile(t, root, "notes.md", "not an item")
		}, nil},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := fixture(t)
			tc.mutate(root)
			err := Check(root)
			if err == nil {
				t.Fatal("Check accepted a broken backlog")
			}
			if tc.wantIs != nil && !errors.Is(err, tc.wantIs) {
				t.Fatalf("got %v, want %v", err, tc.wantIs)
			}
		})
	}
}

func TestAddCreatesPendingItem(t *testing.T) {
	t.Parallel()
	root := fixture(t)
	const body = "Created body.\n"
	it, err := Add(
		root,
		NewItem{Title: "Export backlog to JSON", Priority: P2, Section: "api", Topics: []string{"export"}, Body: body},
	)
	if err != nil {
		t.Fatal(err)
	}
	if it.State != StatePending || !strings.HasSuffix(it.Path, "-export-backlog-to-json.md") ||
		!strings.HasPrefix(it.Path, "pending/") {
		t.Fatalf("unexpected item: %+v", it)
	}
	if got := readFile(t, root, it.Path); !strings.HasSuffix(got, "\n"+body) {
		t.Fatalf("body not written verbatim: %q", got)
	}
	if err := Check(root); err != nil {
		t.Fatalf("backlog invalid after Add: %v", err)
	}
}

func TestAddRejectsInvalidInput(t *testing.T) {
	t.Parallel()
	cases := []struct {
		name string
		in   NewItem
		want error
	}{
		{"unknown section", NewItem{Title: "x", Priority: P2, Section: "nope"}, ErrUnknownSection},
		{"bad priority", NewItem{Title: "x", Priority: "p9", Section: "api"}, ErrInvalidFrontmatter},
		{"empty title", NewItem{Title: "", Priority: P2, Section: "api"}, ErrInvalidFrontmatter},
		{
			"unknown blocker",
			NewItem{Title: "x", Priority: P2, Section: "api", BlockedBy: []string{"ffffff"}},
			ErrUnknownBlocker,
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			root := fixture(t)
			if _, err := Add(root, tc.in); !errors.Is(err, tc.want) {
				t.Fatalf("got %v, want %v", err, tc.want)
			}
			items, err := ListItems(t.Context(), root, Filter{})
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != 4 {
				t.Fatalf("a rejected Add left %d items, want 4", len(items))
			}
		})
	}
}

func TestTransitions(t *testing.T) {
	t.Parallel()
	root := fixture(t)
	ref := Ref{ID: "aaaaaa"}
	original := firstItem
	assertState := func(step string, want State) {
		t.Helper()
		it, err := GetItem(t.Context(), root, ref)
		if err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		if it.State != want {
			t.Fatalf("%s: state = %s, want %s", step, it.State, want)
		}
	}
	mustFail := func(step string, err error, want error) {
		t.Helper()
		if !errors.Is(err, want) {
			t.Fatalf("%s: got %v, want %v", step, err, want)
		}
	}

	if _, err := Start(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("start", StateActive)
	if got := readFile(t, root, "active/aaaaaa-export-json.md"); got != original {
		t.Fatalf("a pure rename must keep the bytes; got %q", got)
	}
	_, err := Start(root, ref)
	mustFail("start twice", err, ErrInvalidTransition)

	if _, err := Done(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("done", StateDone)

	if _, err := Reopen(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("reopen from done", StatePending)

	if _, err := Archive(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("archive", StateArchive)
	_, err = Archive(root, ref)
	mustFail("archive twice", err, ErrInvalidTransition)

	if _, err := Reopen(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("reopen from archive", StatePending)

	if _, err := Drop(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("drop", StateArchive)
	if got := readFile(t, root, "archive/aaaaaa-export-json.md"); !strings.Contains(got, "resolution: dropped") {
		t.Fatalf("drop did not record resolution: %q", got)
	}
	_, err = Drop(root, ref)
	mustFail("drop from archive", err, ErrInvalidTransition)

	if _, err := Reopen(root, ref); err != nil {
		t.Fatal(err)
	}
	assertState("reopen after drop", StatePending)
	if got := readFile(t, root, "pending/aaaaaa-export-json.md"); strings.Contains(got, "resolution") {
		t.Fatalf("reopen must clear resolution: %q", got)
	}
	if err := Check(root); err != nil {
		t.Fatalf("backlog invalid after transitions: %v", err)
	}
}

func TestTransitionUnknownItem(t *testing.T) {
	t.Parallel()
	if _, err := Start(fixture(t), Ref{ID: "zzzzzz"}); !errors.Is(err, ErrItemNotFound) {
		t.Fatalf("got %v, want ErrItemNotFound", err)
	}
}

func TestSetKeepsBodyAndValidates(t *testing.T) {
	t.Parallel()
	root := fixture(t)
	p0 := P0
	topics := []string{"a", "b"}
	it, err := Set(root, Ref{ID: "aaaaaa"}, Patch{Priority: &p0, Topics: &topics})
	if err != nil {
		t.Fatal(err)
	}
	if it.Priority != P0 || strings.Join(it.Topics, ",") != "a,b" || it.Body != "First body.\n" ||
		it.State != StatePending {
		t.Fatalf("unexpected item after Set: %+v", it)
	}

	before := readFile(t, root, "pending/aaaaaa-export-json.md")
	nope := "nope"
	if _, err := Set(root, Ref{ID: "aaaaaa"}, Patch{Section: &nope}); !errors.Is(err, ErrUnknownSection) {
		t.Fatalf("got %v, want ErrUnknownSection", err)
	}
	if after := readFile(t, root, "pending/aaaaaa-export-json.md"); after != before {
		t.Fatal("a rejected Set changed the file")
	}
}

//nolint:paralleltest // it shortens the package's lock timing for its own run.
func TestWritesWaitForTheLock(t *testing.T) {
	prevTimeout, prevPoll := lockTimeout, lockPoll
	t.Cleanup(func() { lockTimeout, lockPoll = prevTimeout, prevPoll })
	lockTimeout, lockPoll = 60*time.Millisecond, 5*time.Millisecond

	root := fixture(t)
	release, err := acquireLock(root)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if _, err := Start(root, Ref{ID: "aaaaaa"}); !errors.Is(err, ErrLockTimeout) {
		t.Fatalf("got %v, want ErrLockTimeout", err)
	}
	if _, err := os.Stat(filepath.Join(root, "pending", "aaaaaa-export-json.md")); err != nil {
		t.Fatal("a timed-out write must not move the file")
	}
}

func TestAddRequiresExistingRoot(t *testing.T) {
	t.Parallel()
	if _, err := Add(
		filepath.Join(t.TempDir(), "nope"),
		NewItem{Title: "x", Priority: P2, Section: "api"},
	); !errors.Is(
		err,
		ErrRootNotFound,
	) {
		t.Fatalf("got %v, want ErrRootNotFound", err)
	}
}
