package backlog

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"go.ralva.dev/ralvabacklog/gitdates"
)

const projectFile = "project.md"

// stateDirs lists the state folders in display order. The folder is the state.
var stateDirs = []struct {
	state State
	dir   string
}{
	{StatePending, string(StatePending)},
	{StateActive, string(StateActive)},
	{StateDone, string(StateDone)},
	{StateArchive, string(StateArchive)},
}

// entry is an item file found by its name. Its content is read separately.
type entry struct {
	id    string
	state State
	path  string // as given to the library
	rel   string // relative to the backlog root
}

func dirOf(s State) string {
	for _, sd := range stateDirs {
		if sd.state == s {
			return sd.dir
		}
	}
	return ""
}

func stateRank(s State) int {
	for i, sd := range stateDirs {
		if sd.state == s {
			return i
		}
	}
	return len(stateDirs)
}

func isStateDir(name string) bool {
	for _, sd := range stateDirs {
		if sd.dir == name {
			return true
		}
	}
	return false
}

// readProject reads and validates root/project.md. A missing root and a missing
// project.md both mean that root is not a backlog.
func readProject(root string) (Project, error) {
	info, err := os.Stat(root)
	if err != nil || !info.IsDir() {
		return Project{}, fmt.Errorf("%w: %s", ErrRootNotFound, root)
	}
	data, err := os.ReadFile(filepath.Join(root, projectFile))
	if errors.Is(err, fs.ErrNotExist) {
		return Project{}, fmt.Errorf("%w: %s is missing", ErrRootNotFound, projectFile)
	}
	if err != nil {
		return Project{}, err
	}
	src, _, err := splitFrontmatter(string(data))
	if err != nil {
		return Project{}, fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, projectFile, err)
	}
	pf, err := decodeProject(src)
	if err != nil {
		return Project{}, fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, projectFile, err)
	}
	if err := pf.validate(); err != nil {
		return Project{}, fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, projectFile, err)
	}
	return Project(pf), nil
}

// listEntries finds every item file by name, without reading its content.
// Files whose name is not <id>-<slug>.md are reported as errors.
func listEntries(root string) ([]entry, []error) {
	var entries []entry
	var errs []error
	for _, sd := range stateDirs {
		dir := filepath.Join(root, sd.dir)
		dirEntries, err := os.ReadDir(dir)
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err != nil {
			errs = append(errs, err)
			continue
		}
		for _, de := range dirEntries {
			if de.IsDir() || filepath.Ext(de.Name()) != ".md" {
				continue
			}
			rel := filepath.Join(sd.dir, de.Name())
			m := fileNamePattern.FindStringSubmatch(de.Name())
			if m == nil {
				errs = append(errs, fmt.Errorf("%w: %s: file name must be <id>-<slug>.md", ErrInvalidFrontmatter, rel))
				continue
			}
			entries = append(entries, entry{id: m[1], state: sd.state, path: filepath.Join(dir, de.Name()), rel: rel})
		}
	}
	return entries, errs
}

// stateIndex maps each id to its state, as found in the file names.
func stateIndex(entries []entry) map[string]State {
	m := make(map[string]State, len(entries))
	for _, e := range entries {
		m[e.id] = e.state
	}
	return m
}

// readItem reads and validates one item file. Derived fields are left unset.
func readItem(e entry, project string) (Item, error) {
	data, err := os.ReadFile(e.path)
	if err != nil {
		return Item{}, err
	}
	src, body, err := splitFrontmatter(string(data))
	if err != nil {
		return Item{}, fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, e.rel, err)
	}
	fm, err := decodeItem(src)
	if err != nil {
		return Item{}, fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, e.rel, err)
	}
	if err := fm.validate(); err != nil {
		return Item{}, fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, e.rel, err)
	}
	return fm.toItem(e.id, project, e.state, e.rel, body), nil
}

// isBlocked reports whether a local blocker is still open. A blocker that does
// not exist counts as open, so it blocks. Cross-project references need the
// other repo, so this library does not evaluate them.
func isBlocked(item Item, states map[string]State) bool {
	for _, ref := range item.BlockedBy {
		if !isLocalRef(ref) {
			continue
		}
		st, ok := states[ref]
		if !ok || (st != StateDone && st != StateArchive) {
			return true
		}
	}
	return false
}

// dateSource returns the git dates of every file under a backlog root.
type dateSource func(context.Context, string) (map[string]gitdates.Dates, error)

// datesOf reads the git dates of every file under root in one pass over the
// history. A listing asks once, not once per item: the walk costs a diff per
// commit either way, and per-item walks multiply it by the number of files.
func datesOf(ctx context.Context, root string) (map[string]gitdates.Dates, error) {
	dates, err := gitdates.ForTree(ctx, root)
	if err != nil {
		return nil, fmt.Errorf("git dates: %w", err)
	}
	return dates, nil
}

// finishDates fills created_at and done_at from the dates of the backlog. An
// uncommitted file keeps zero dates.
func finishDates(dates map[string]gitdates.Dates, item *Item) {
	d := dates[item.Path]
	item.CreatedAt = d.CreatedAt
	if item.State == StateDone {
		item.DoneAt = d.DoneAt
	}
}

// findEntry returns the single file for id. Two files with the same id are an error.
func findEntry(entries []entry, id string) (entry, error) {
	var found []entry
	for _, e := range entries {
		if e.id == id {
			found = append(found, e)
		}
	}
	switch len(found) {
	case 0:
		return entry{}, fmt.Errorf("%w: %s", ErrItemNotFound, id)
	case 1:
		return found[0], nil
	default:
		return entry{}, fmt.Errorf("%w: %s in %s and %s", ErrDuplicateID, id, found[0].rel, found[1].rel)
	}
}
