// Package backlog is the core library of the backlog: parser, validation,
// operations, and errors. The CLI, the MCP, and the portal indexer all use it,
// so it is the only component that knows the format of docs/backlog/.
//
// root is always the repo's docs/backlog/ folder. Reads never take the write lock.
package backlog

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"
)

// ListProjects returns the project declared in root/project.md.
func ListProjects(root string) ([]Project, error) {
	proj, err := readProject(root)
	if err != nil {
		return nil, err
	}
	return []Project{proj}, nil
}

// ListItems returns the items in root that match f, ordered by state, then id.
func ListItems(ctx context.Context, root string, f Filter) ([]Item, error) {
	proj, err := readProject(root)
	if err != nil {
		return nil, err
	}
	entries, errs := listEntries(root)
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	states := stateIndex(entries)
	dates, err := datesOf(ctx, root)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, e := range entries {
		item, err := readItem(e, proj.Slug)
		if err != nil {
			return nil, err
		}
		item.Blocked = isBlocked(item, states)
		if !matchesFilter(item, f) {
			continue
		}
		finishDates(dates, &item)
		items = append(items, item)
	}
	slices.SortFunc(items, compareItems)
	return items, nil
}

// GetItem returns an item by reference.
func GetItem(ctx context.Context, root string, ref Ref) (Item, error) {
	proj, err := readProject(root)
	if err != nil {
		return Item{}, err
	}
	if ref.Project != "" && ref.Project != proj.Slug {
		return Item{}, fmt.Errorf("%w: %s#%s", ErrItemNotFound, ref.Project, ref.ID)
	}
	entries, errs := listEntries(root)
	if len(errs) > 0 {
		return Item{}, errors.Join(errs...)
	}
	e, err := findEntry(entries, ref.ID)
	if err != nil {
		return Item{}, err
	}
	item, err := readItem(e, proj.Slug)
	if err != nil {
		return Item{}, err
	}
	item.Blocked = isBlocked(item, stateIndex(entries))
	dates, err := datesOf(ctx, root)
	if err != nil {
		return Item{}, err
	}
	finishDates(dates, &item)
	return item, nil
}

// Check validates root and returns every problem it finds, joined with errors.Join.
// Each problem wraps its typed error, so errors.Is works on the result.
func Check(root string) error {
	proj, err := readProject(root)
	if err != nil {
		return err
	}
	errs := checkRootEntries(root)
	entries, scanErrs := listEntries(root)
	errs = append(errs, scanErrs...)
	states := stateIndex(entries)
	seen := make(map[string]entry, len(entries))
	for _, e := range entries {
		if prev, dup := seen[e.id]; dup {
			errs = append(errs, fmt.Errorf("%w: %s and %s", ErrDuplicateID, prev.rel, e.rel))
			continue
		}
		seen[e.id] = e
		item, err := readItem(e, proj.Slug)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		if !slices.Contains(proj.Sections, item.Section) {
			errs = append(errs, fmt.Errorf("%w: %s: %q", ErrUnknownSection, e.rel, item.Section))
		}
		for _, ref := range item.BlockedBy {
			if _, ok := states[ref]; !ok && isLocalRef(ref) {
				errs = append(errs, fmt.Errorf("%w: %s: %s", ErrUnknownBlocker, e.rel, ref))
			}
		}
		if item.Resolution != "" && e.state != StateArchive {
			errs = append(
				errs,
				fmt.Errorf(
					"%w: %s: resolution is only allowed in %s/",
					ErrInvalidFrontmatter,
					e.rel,
					dirOf(StateArchive),
				),
			)
		}
	}
	return errors.Join(errs...)
}

// checkRootEntries reports anything in root other than project.md, the lock file,
// and the state folders.
func checkRootEntries(root string) []error {
	dirEntries, err := os.ReadDir(root)
	if err != nil {
		return []error{err}
	}
	var errs []error
	for _, de := range dirEntries {
		name := de.Name()
		if name == projectFile || name == lockFile || (de.IsDir() && isStateDir(name)) {
			continue
		}
		errs = append(errs, fmt.Errorf("%w: %s", ErrUnexpectedEntry, name))
	}
	return errs
}

func matchesFilter(item Item, f Filter) bool {
	if len(f.States) > 0 && !slices.Contains(f.States, item.State) {
		return false
	}
	if len(f.Priorities) > 0 && !slices.Contains(f.Priorities, item.Priority) {
		return false
	}
	if f.Section != "" && item.Section != f.Section {
		return false
	}
	if f.Topic != "" && !slices.Contains(item.Topics, f.Topic) {
		return false
	}
	if f.Blocked != nil && *f.Blocked != item.Blocked {
		return false
	}
	return true
}

func compareItems(a, b Item) int {
	if d := cmp.Compare(stateRank(a.State), stateRank(b.State)); d != 0 {
		return d
	}
	return strings.Compare(a.ID, b.ID)
}
