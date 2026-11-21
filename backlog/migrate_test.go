package backlog

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const legacyList = `# finance-platform-bus backlog

## Doing

- [ ] Wire the outbox relay  #bus  P1

## Next

- [ ] Deploy the bus features per environment  #bus  P2
  change: [fresh windows](../../libraries/go/identity/docs/changes/fresh.md)
- [ ] Clean up stale fixtures  P3
- [ ] Write the runbook for NATS credentials  #ops  #bus  P2

## Done

- [x] Ported the bus features on master  #bus  P2 — done 2026-11-01
`

func TestParseListStatesPrioritiesAndTopics(t *testing.T) {
	t.Parallel()
	items, err := ParseList(legacyList)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 5 {
		t.Fatalf("got %d items, want 5", len(items))
	}
	relay := items[0]
	if relay.State != StateActive || relay.Priority != P1 || relay.Title != "Wire the outbox relay" {
		t.Fatalf("doing item: %+v", relay)
	}
	deploy := items[1]
	if deploy.State != StatePending || deploy.Priority != P2 ||
		deploy.Title != "Deploy the bus features per environment" {
		t.Fatalf("next item: %+v", deploy)
	}
	if !strings.Contains(deploy.Body, "change: [fresh windows]") {
		t.Fatalf("continuation line not kept as body: %q", deploy.Body)
	}
	stale := items[2]
	if stale.Priority != P3 || len(stale.Topics) != 0 {
		t.Fatalf("item without topic: %+v", stale)
	}
	ops := items[3]
	if len(ops.Topics) != 2 || ops.Topics[0] != "ops" || ops.Title != "Write the runbook for NATS credentials" {
		t.Fatalf("multiple topics: %+v", ops)
	}
	done := items[4]
	if done.State != StateDone || done.Title != "Ported the bus features on master" {
		t.Fatalf("done item (date suffix must be stripped): %+v", done)
	}
}

func TestParseListRejectsBadInput(t *testing.T) {
	t.Parallel()
	cases := map[string]string{
		"item before a section": "- [ ] orphan  P2\n",
		"unknown section":       "## Whenever\n\n- [ ] x  P2\n",
		"empty title":           "## Next\n\n- [ ] #bus  P2\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			if _, err := ParseList(src); err == nil {
				t.Fatal("ParseList accepted bad input")
			}
		})
	}
}

func TestWriteMigrationCreatesAValidBacklog(t *testing.T) {
	t.Parallel()
	items, err := ParseList(legacyList)
	if err != nil {
		t.Fatal(err)
	}
	root := newBacklog(t)
	if err := os.Remove(filepath.Join(root, "project.md")); err != nil {
		t.Fatal(err)
	}
	created, err := WriteMigration(root, "finance", "Finance platform bus", items)
	if err != nil {
		t.Fatal(err)
	}
	if len(created) != 5 {
		t.Fatalf("created %d items, want 5", len(created))
	}
	projects, err := ListProjects(root)
	if err != nil {
		t.Fatal(err)
	}
	if projects[0].Slug != "finance" || strings.Join(projects[0].Sections, ",") != "bus,ops,unsorted" {
		t.Fatalf("project: %+v", projects[0])
	}
	all, err := ListItems(t.Context(), root, Filter{})
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 5 {
		t.Fatalf("listed %d items, want 5", len(all))
	}
	if err := Check(root); err != nil {
		t.Fatalf("migrated backlog does not check: %v", err)
	}
}

func TestWriteMigrationRefusesANonEmptyRoot(t *testing.T) {
	t.Parallel()
	items, err := ParseList(legacyList)
	if err != nil {
		t.Fatal(err)
	}
	root := newBacklog(t) // already has project.md
	if _, err := WriteMigration(root, "finance", "Finance", items); !errors.Is(err, ErrRootNotEmpty) {
		t.Fatalf("got %v, want ErrRootNotEmpty", err)
	}
}

func TestCheckFlagsAStrayEntryWithItsType(t *testing.T) {
	t.Parallel()
	root := newBacklog(t)
	writeFile(t, root, "notes.md", "stray")
	if err := Check(root); !errors.Is(err, ErrUnexpectedEntry) {
		t.Fatalf("got %v, want ErrUnexpectedEntry", err)
	}
}

func TestParseListLaterIsPending(t *testing.T) {
	t.Parallel()
	items, err := ParseList("## Later\n\n- [ ] Someday item  #ops  P3\n")
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 || items[0].State != StatePending || items[0].Priority != P3 {
		t.Fatalf("Later item: %+v", items)
	}
}

func TestParseListWrappedLineIsBodyNotTitle(t *testing.T) {
	t.Parallel()
	src := "## Later\n\n" +
		"- [ ] One module host: move the imports  #ralvadocket\n" +
		"  queue R153 decides the host  P3\n" +
		"  plan: [platform queue](../../identity-service/docs/backlog/platform.md)\n"
	items, err := ParseList(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 1 {
		t.Fatalf("got %d items", len(items))
	}
	it := items[0]
	if it.Title != "One module host: move the imports" {
		t.Fatalf("title = %q", it.Title)
	}
	if it.Priority != P2 || len(it.Topics) != 1 || it.Topics[0] != "ralvadocket" {
		t.Fatalf("only the first line sets priority and topics: %+v", it)
	}
	want := "queue R153 decides the host  P3\nplan: [platform queue](../../identity-service/docs/backlog/platform.md)\n"
	if it.Body != want {
		t.Fatalf("body = %q, want %q", it.Body, want)
	}
}

func TestParseListMultiLineItemKeepsSubBulletsInBody(t *testing.T) {
	t.Parallel()
	src := "## Next\n\n" +
		"- [ ] Ship the portal  #web  P1\n" +
		"  The portal needs the list view first.\n" +
		"\n" +
		"  - sub one with a link [x](y)\n" +
		"    - nested detail\n" +
		"- [ ] Next item  P2\n"
	items, err := ParseList(src)
	if err != nil {
		t.Fatal(err)
	}
	if len(items) != 2 {
		t.Fatalf("got %d items, want 2", len(items))
	}
	it := items[0]
	if it.Title != "Ship the portal" || it.Priority != P1 || len(it.Topics) != 1 || it.Topics[0] != "web" {
		t.Fatalf("first line: %+v", it)
	}
	want := "The portal needs the list view first.\n\n- sub one with a link [x](y)\n  - nested detail\n"
	if it.Body != want {
		t.Fatalf("body = %q, want %q", it.Body, want)
	}
	if items[1].Title != "Next item" || items[1].Body != "" {
		t.Fatalf("the item after a multi-line one: %+v", items[1])
	}
}

func TestParseListTokensAndTitleFirstLine(t *testing.T) {
	t.Parallel()
	cases := []struct {
		line     string
		title    string
		priority Priority
		topics   []string
	}{
		{"- [ ] Check T#1000h budget  #ops  P2", "Check T#1000h budget", P2, []string{"ops"}},
		{"- [ ] Fix HARDEN-P2 timeout  P3", "Fix HARDEN-P2 timeout", P3, nil},
		{"- [ ] Fix HARDEN-P2 timeout", "Fix HARDEN-P2 timeout", P2, nil},
		{"- [ ] Set the banner #007085 for step #8  #ui  P2", "Set the banner #007085 for step #8", P2, []string{"ui"}},
		{"- [ ] Fix the cache  #P3", "Fix the cache", P3, nil},
		{"- [ ] Ship the release  #bus #P1", "Ship the release", P1, []string{"bus"}},
		{"- [ ] Wire the gateway  #API  P2", "Wire the gateway", P2, []string{"api"}},
		{"- [ ] Plain item with no tags", "Plain item with no tags", P2, nil},
	}
	for _, c := range cases {
		t.Run(c.line, func(t *testing.T) {
			t.Parallel()
			items, err := ParseList("## Next\n\n" + c.line + "\n")
			if err != nil {
				t.Fatal(err)
			}
			if len(items) != 1 {
				t.Fatalf("got %d items", len(items))
			}
			it := items[0]
			if it.Title != c.title || it.Priority != c.priority {
				t.Fatalf("title %q priority %q; want %q %q", it.Title, it.Priority, c.title, c.priority)
			}
			if strings.Join(it.Topics, ",") != strings.Join(c.topics, ",") {
				t.Fatalf("topics %v; want %v", it.Topics, c.topics)
			}
			if it.Body != "" {
				t.Fatalf("a one-line item has body %q", it.Body)
			}
		})
	}
}

func TestListStateMapsCommonHeadings(t *testing.T) {
	t.Parallel()
	cases := map[string]State{
		"Doing":                         StateActive,
		"Next":                          StatePending,
		"Later":                         StatePending,
		"Someday":                       StatePending,
		"blocked":                       StatePending,
		"parked":                        StatePending,
		"Done — 2026-10-26":             StateDone,
		"Closed 2026-09-20 (session x)": StateDone,
		"Dropped":                       StateArchive,
	}
	for heading, want := range cases {
		got, err := listState(heading)
		if err != nil || got != want {
			t.Errorf("listState(%q) = %q, %v; want %q", heading, got, err, want)
		}
	}
	if _, err := listState("Maybe"); err == nil {
		t.Error("an unknown heading must still be rejected")
	}
}
