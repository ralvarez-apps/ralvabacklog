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
	if deploy.State != StatePending || deploy.Priority != P2 || deploy.Title != "Deploy the bus features per environment" {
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
	cases := map[string]string{
		"item before a section": "- [ ] orphan  P2\n",
		"unknown section":       "## Later\n\n- [ ] x  P2\n",
		"empty title":           "## Next\n\n- [ ] #bus  P2\n",
	}
	for name, src := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseList(src); err == nil {
				t.Fatal("ParseList accepted bad input")
			}
		})
	}
}

func TestWriteMigrationCreatesAValidBacklog(t *testing.T) {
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
	all, err := ListItems(root, Filter{})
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
	root := newBacklog(t)
	writeFile(t, root, "notes.md", "stray")
	if err := Check(root); !errors.Is(err, ErrUnexpectedEntry) {
		t.Fatalf("got %v, want ErrUnexpectedEntry", err)
	}
}
