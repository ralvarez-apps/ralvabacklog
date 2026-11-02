package backlog

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"
)

// unsortedSection holds migrated items that have no topic to take a section from.
const unsortedSection = "unsorted"

// MigrationItem is one item read from a list-style backlog (the format of the
// docs/backlog/<project>.md files that predate ADR-0001).
type MigrationItem struct {
	State    State
	Title    string
	Priority Priority
	Topics   []string
	Body     string
}

var (
	listItemPattern = regexp.MustCompile(`^- \[( |x|X)\] (.+)$`)
	priorityTag     = regexp.MustCompile(`\s*\bP([0-3])\b`)
	topicTag        = regexp.MustCompile(`#([a-z0-9][a-z0-9-]*)`)
	doneSuffix      = regexp.MustCompile(`\s+—\s+done\s+\d{4}-\d{2}-\d{2}$`)
)

// ParseList reads a list-style backlog. Each "## " heading sets the state of the
// items under it: Doing is active, Next and Later are pending, Done is done.
//
// A checkbox line starts an item. Indented lines directly after it that are not
// "key:" lines are the rest of its wrapped title, so a priority or a #topic may sit
// on a second line. The first "key:" line (or a blank line) ends the title; the
// indented lines after it are the body.
func ParseList(src string) ([]MigrationItem, error) {
	var items []MigrationItem
	var state State
	inSection := false
	var cur *listDraft
	flush := func() error {
		if cur == nil {
			return nil
		}
		item, err := parseListItem(cur.title(), cur.state)
		if err != nil {
			return err
		}
		item.Body = cur.body()
		items = append(items, item)
		cur = nil
		return nil
	}
	for _, line := range strings.Split(src, "\n") {
		if heading, ok := strings.CutPrefix(line, "## "); ok {
			if err := flush(); err != nil {
				return nil, err
			}
			s, err := listState(heading)
			if err != nil {
				return nil, err
			}
			state, inSection = s, true
			continue
		}
		if m := listItemPattern.FindStringSubmatch(line); m != nil {
			if err := flush(); err != nil {
				return nil, err
			}
			if !inSection {
				return nil, fmt.Errorf("backlog: list item before any ## section: %q", m[2])
			}
			cur = &listDraft{state: state, head: m[2]}
			continue
		}
		if cur == nil || strings.TrimSpace(line) == "" || !strings.HasPrefix(line, "  ") {
			continue
		}
		cur.add(strings.TrimSpace(line))
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return items, nil
}

// listDraft collects the lines of one item before they are parsed.
type listDraft struct {
	state     State
	head      string
	titleText []string
	bodyLines []string
	inTitle   bool
	started   bool
}

// keyLine matches a frontmatter-style "key: value" line, which starts the body.
var keyLine = regexp.MustCompile(`^[a-z_]+:\s`)

func (d *listDraft) add(trimmed string) {
	if !d.started {
		d.started, d.inTitle = true, true
	}
	if d.inTitle && !keyLine.MatchString(trimmed) {
		d.titleText = append(d.titleText, trimmed)
		return
	}
	d.inTitle = false
	d.bodyLines = append(d.bodyLines, trimmed)
}

func (d *listDraft) title() string {
	return strings.Join(append([]string{d.head}, d.titleText...), " ")
}

func (d *listDraft) body() string {
	if len(d.bodyLines) == 0 {
		return ""
	}
	return strings.Join(d.bodyLines, "\n") + "\n"
}

// listState maps a "## " heading to the state of its items. The match is on the first
// word, ignoring case, so "Closed 2026-09-20 (session x)" and "Done — 2026-10-26" are done.
// Doing and active are active; Next, Later, Someday, blocked, parked and waiting are pending;
// Done and Closed are done; Dropped is archived.
func listState(heading string) (State, error) {
	word := strings.ToLower(strings.TrimSpace(heading))
	if i := strings.IndexFunc(word, func(r rune) bool { return r == ' ' || r == '\t' || r == '—' || r == '(' }); i >= 0 {
		word = word[:i]
	}
	switch word {
	case "doing", "active":
		return StateActive, nil
	case "next", "later", "someday", "blocked", "parked", "waiting":
		return StatePending, nil
	case "done", "closed":
		return StateDone, nil
	case "dropped":
		return StateArchive, nil
	}
	return "", fmt.Errorf("backlog: unknown list section %q (want Doing, Next, Later, Someday, Done, Closed or Dropped)", heading)
}

func parseListItem(text string, state State) (MigrationItem, error) {
	item := MigrationItem{State: state, Priority: P2}
	if m := priorityTag.FindAllStringSubmatch(text, -1); len(m) > 0 {
		item.Priority = Priority("p" + m[len(m)-1][1])
	}
	text = priorityTag.ReplaceAllString(text, "")
	for _, m := range topicTag.FindAllStringSubmatch(text, -1) {
		item.Topics = append(item.Topics, m[1])
	}
	text = topicTag.ReplaceAllString(text, "")
	text = doneSuffix.ReplaceAllString(text, "")
	item.Title = strings.Join(strings.Fields(text), " ")
	if item.Title == "" {
		return MigrationItem{}, fmt.Errorf("backlog: list item has no title: %q", text)
	}
	return item, nil
}

// WriteMigration creates project.md and one item file per migrated item in root.
// It refuses a root that already holds a project or items. A migrated item takes
// its section from its first topic; items without topics go to "unsorted".
// Bodies are copied as they are, so relative links in them are not rewritten.
func WriteMigration(root string, slug, name string, items []MigrationItem) ([]Item, error) {
	if err := ensureEmptyRoot(root); err != nil {
		return nil, err
	}
	sections := migrationSections(items)
	pf := projectFrontmatter{Slug: slug, Name: name, Sections: sections}
	if err := pf.validate(); err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidFrontmatter, err)
	}
	if err := writeProject(root, pf); err != nil {
		return nil, err
	}

	created := make([]Item, 0, len(items))
	for _, mi := range items {
		item, err := writeMigrated(root, slug, mi)
		if err != nil {
			return nil, err
		}
		created = append(created, item)
	}
	if err := Check(root); err != nil {
		return nil, fmt.Errorf("backlog: migrated root does not check: %w", err)
	}
	return created, nil
}

// ensureEmptyRoot returns ErrRootNotEmpty if root already has project.md or an item.
func ensureEmptyRoot(root string) error {
	if _, err := os.Stat(filepath.Join(root, projectFile)); err == nil {
		return fmt.Errorf("%w: %s already exists", ErrRootNotEmpty, projectFile)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	entries, errs := listEntries(root)
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	if len(entries) > 0 {
		return fmt.Errorf("%w: %d item files found", ErrRootNotEmpty, len(entries))
	}
	return nil
}

func migrationSections(items []MigrationItem) []string {
	seen := map[string]bool{}
	for _, mi := range items {
		seen[sectionOf(mi)] = true
	}
	sections := make([]string, 0, len(seen))
	for s := range seen {
		sections = append(sections, s)
	}
	slices.Sort(sections)
	return sections
}

func sectionOf(mi MigrationItem) string {
	if len(mi.Topics) > 0 {
		return mi.Topics[0]
	}
	return unsortedSection
}

func writeProject(root string, pf projectFrontmatter) error {
	out, err := yaml.Marshal(pf)
	if err != nil {
		return err
	}
	return createExclusive(filepath.Join(root, projectFile), fence+"\n"+string(out)+fence+"\n")
}

func writeMigrated(root, slug string, mi MigrationItem) (Item, error) {
	fm := itemFrontmatter{
		Title:    mi.Title,
		Priority: mi.Priority,
		Section:  sectionOf(mi),
		Topics:   mi.Topics,
	}
	doc, err := renderItem(fm, mi.Body)
	if err != nil {
		return Item{}, err
	}
	for range maxIDAttempts {
		id, err := newID()
		if err != nil {
			return Item{}, err
		}
		rel := filepath.Join(dirOf(mi.State), id+"-"+slugify(mi.Title)+".md")
		err = createExclusive(filepath.Join(root, rel), doc)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return Item{}, err
		}
		return fm.toItem(id, slug, mi.State, rel, mi.Body), nil
	}
	return Item{}, fmt.Errorf("backlog: no free id after %d attempts", maxIDAttempts)
}

// Section returns the section the item gets when it is migrated.
func (mi MigrationItem) Section() string {
	return sectionOf(mi)
}
