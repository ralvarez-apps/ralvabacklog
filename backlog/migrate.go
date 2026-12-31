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

	backlogschema "go.ralva.dev/ralvabacklog/contracts/gen/go/backlog"

	"go.yaml.in/yaml/v3"
)

// unsortedSection holds migrated items that have no topic to take a section from.
const unsortedSection = "unsorted"

// MigrationItem is one item read from a list-style backlog (the format of the
// docs/backlog/<project>.md files that predate the one-file-per-item layout).
type MigrationItem struct {
	State    State
	Title    string
	Priority Priority
	Topics   []string
	Body     string
}

var (
	listItemPattern = regexp.MustCompile(`^- \[([ xX])\] (.+)$`)
	priorityToken   = regexp.MustCompile(`^#?P([0-3])$`)
	topicToken      = regexp.MustCompile(`^#([A-Za-z0-9][A-Za-z0-9-]*)$`)
	doneSuffix      = regexp.MustCompile(`\s+—\s+done\s+\d{4}-\d{2}-\d{2}$`)
)

// ParseList reads a list-style backlog. Each "## " heading sets the state of the
// items under it: Doing is active, Next and Later are pending, Done is done.
//
// A checkbox line starts an item. Its first line is the title, less the trailing
// priority and topic tokens (see parseListItem). The indented lines after it, with
// the blank lines between them, are the body: they are kept verbatim, dedented by
// their common indent. A line that is neither indented nor blank ends the item.
//
//nolint:gocognit // the parser is one pass over the headings and items; splitting it would spread the state.
func ParseList(src string) ([]MigrationItem, error) {
	var items []MigrationItem
	var state State
	inSection := false
	var cur *listDraft
	flush := func() error {
		if cur == nil {
			return nil
		}
		item, err := parseListItem(cur.head, cur.state)
		if err != nil {
			return err
		}
		item.Body = cur.body()
		items = append(items, item)
		cur = nil
		return nil
	}
	for line := range strings.SplitSeq(src, "\n") {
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
		if cur == nil {
			continue
		}
		switch {
		case strings.TrimSpace(line) == "":
			cur.lines = append(cur.lines, "")
		case isIndented(line):
			cur.lines = append(cur.lines, line)
		default:
			if err := flush(); err != nil {
				return nil, err
			}
		}
	}
	if err := flush(); err != nil {
		return nil, err
	}
	return items, nil
}

// listDraft collects one item: its first line, and the raw lines after it. A blank
// line is stored as "".
type listDraft struct {
	state State
	head  string
	lines []string
}

func isIndented(line string) bool {
	return strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
}

// body returns the lines after the first line, without leading or trailing blank
// lines, dedented by their common indent. It ends with a newline, or is empty.
func (d *listDraft) body() string {
	lines := d.lines
	for len(lines) > 0 && lines[0] == "" {
		lines = lines[1:]
	}
	for len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	if len(lines) == 0 {
		return ""
	}
	indent := -1
	for _, l := range lines {
		if l == "" {
			continue
		}
		if n := len(l) - len(strings.TrimLeft(l, " \t")); indent < 0 || n < indent {
			indent = n
		}
	}
	out := make([]string, len(lines))
	for i, l := range lines {
		if l != "" {
			out[i] = l[indent:]
		}
	}
	return strings.Join(out, "\n") + "\n"
}

// listState maps a "## " heading to the state of its items. The match is on the first
// word, ignoring case, so "Closed 2026-09-20 (session x)" and "Done — 2026-10-26" are done.
// Doing and active are active; Next, Later, Someday, blocked, parked and waiting are pending;
// Done and Closed are done; Dropped is archived.
func listState(heading string) (State, error) {
	word := strings.ToLower(strings.TrimSpace(heading))
	if i := strings.IndexFunc(
		word,
		func(r rune) bool { return r == ' ' || r == '\t' || r == '—' || r == '(' },
	); i >= 0 {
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
	return "", fmt.Errorf(
		"backlog: unknown list section %q (want Doing, Next, Later, Someday, Done, Closed or Dropped)",
		heading,
	)
}

// parseListItem reads the title, priority and topics from the first line of an item.
// The trailing tokens of that line are read from the right: "P0"-"P3" or "#P0"-"#P3"
// sets the priority (once), and a topic token adds a topic, until a token of neither
// kind. Tokens earlier in the line, and tokens inside a word such as T#1000h or
// HARDEN-P2, stay in the title. The "— done <date>" suffix is dropped.
func parseListItem(head string, state State) (MigrationItem, error) {
	item := MigrationItem{State: state, Priority: P2}
	fields := strings.Fields(doneSuffix.ReplaceAllString(head, ""))
	var topics []string
	hasPriority := false
	for len(fields) > 0 {
		tok := fields[len(fields)-1]
		if m := priorityToken.FindStringSubmatch(tok); m != nil && !hasPriority {
			item.Priority, hasPriority = Priority("p"+m[1]), true
		} else if name, ok := topicName(tok); ok {
			topics = append(topics, name)
		} else {
			break
		}
		fields = fields[:len(fields)-1]
	}
	slices.Reverse(topics)
	item.Topics = topics
	item.Title = strings.Join(fields, " ")
	if item.Title == "" {
		return MigrationItem{}, fmt.Errorf("backlog: list item has no title: %q", head)
	}
	return item, nil
}

// topicName returns the topic a "#name" token names. Letters are case-folded to
// lowercase. Numbers and hex colors (#8, #007085) and priority tokens are not topics.
func topicName(tok string) (string, bool) {
	m := topicToken.FindStringSubmatch(tok)
	if m == nil || priorityToken.MatchString(tok) || isNumericOrHex(m[1]) {
		return "", false
	}
	return strings.ToLower(m[1]), true
}

// isNumericOrHex reports whether s is all digits, or only hex digits of a color
// length (3, 4, 6 or 8).
func isNumericOrHex(s string) bool {
	if strings.Trim(s, "0123456789") == "" {
		return true
	}
	if !slices.Contains([]int{3, 4, 6, 8}, len(s)) {
		return false
	}
	for _, r := range strings.ToLower(s) {
		if !strings.ContainsRune("0123456789abcdef", r) {
			return false
		}
	}
	return true
}

// WriteMigration creates project.md and one item file per migrated item in root.
// It refuses a root that already holds a project or items. A migrated item takes
// its section from its first topic; items without topics go to "unsorted".
// Bodies are copied as they are, so relative links in them are not rewritten.
func WriteMigration(root, slug, name string, items []MigrationItem) ([]Item, error) {
	if err := ensureEmptyRoot(root); err != nil {
		return nil, err
	}
	sections := migrationSections(items)
	pf := projectFrontmatter{Slug: slug, Name: name, Sections: sections}
	if err := pf.validate(); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidFrontmatter, err)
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
	out, err := yaml.Marshal(backlogschema.Project{
		Slug: pf.Slug, Name: pf.Name, Sections: pf.Sections,
	})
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
