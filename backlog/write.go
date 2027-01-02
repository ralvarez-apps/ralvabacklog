package backlog

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"go.ralva.dev/lib/fileio"
)

const maxIDAttempts = 10

// allStates lists every state, for operations that work from any folder.
var allStates = []State{StatePending, StateActive, StateDone, StateArchive}

// Add creates an item in pending/ with a random id, under the write lock.
func Add(root string, in Draft) (Item, error) {
	var out Item
	err := withWriteLock(root, func(proj Project, _ []entry, states map[string]State) error {
		fm := itemFrontmatter{
			Title:     in.Title,
			Priority:  in.Priority,
			Section:   in.Section,
			Topics:    in.Topics,
			BlockedBy: in.BlockedBy,
			Related:   in.Related,
		}
		if err := checkFrontmatter(fm, proj, states); err != nil {
			return err
		}
		doc, err := renderItem(fm, in.Body)
		if err != nil {
			return err
		}
		id, rel, err := allocID(root, StatePending, in.Title, doc, states)
		if err != nil {
			return err
		}
		out = fm.toItem(id, proj.Slug, StatePending, rel, in.Body)
		out.Blocked = isBlocked(out, states)
		return nil
	})
	return out, err
}

// allocID picks a random id not in taken and creates the item file exclusively,
// retrying on collisions in taken or on disk.
func allocID(root string, state State, title, doc string, taken map[string]State) (id, rel string, err error) {
	return allocIDWith(newID, root, state, title, doc, taken)
}

func allocIDWith(
	gen func() (string, error),
	root string,
	state State,
	title, doc string,
	taken map[string]State,
) (id, rel string, err error) {
	slug := slugify(title)
	dir := dirOf(state)
	for range maxIDAttempts {
		id, err = gen()
		if err != nil {
			return "", "", err
		}
		if _, exists := taken[id]; exists {
			continue
		}
		rel = filepath.Join(dir, id+"-"+slug+".md")
		err = createExclusive(filepath.Join(root, rel), doc)
		if errors.Is(err, fs.ErrExist) {
			continue
		}
		if err != nil {
			return "", "", err
		}
		return id, rel, nil
	}
	return "", "", fmt.Errorf("backlog: no free id after %d attempts", maxIDAttempts)
}

// Start moves an item from pending/ to active/.
func Start(root string, ref Ref) (Item, error) {
	return transition(root, ref, []State{StatePending}, StateActive, nil)
}

// Done moves an item from pending/ or active/ to done/.
func Done(root string, ref Ref) (Item, error) {
	return transition(root, ref, []State{StatePending, StateActive}, StateDone, nil)
}

// Reopen moves an item from done/ or archive/ back to pending/ and clears its resolution.
func Reopen(root string, ref Ref) (Item, error) {
	return transition(root, ref, []State{StateDone, StateArchive}, StatePending, func(fm *itemFrontmatter) error {
		fm.Resolution = ""
		return nil
	})
}

// Archive moves an item from pending/, active/, or done/ to archive/.
func Archive(root string, ref Ref) (Item, error) {
	return transition(root, ref, []State{StatePending, StateActive, StateDone}, StateArchive, nil)
}

// Drop archives an item and sets resolution: dropped. An item already in archive/ cannot be dropped.
func Drop(root string, ref Ref) (Item, error) {
	return transition(
		root,
		ref,
		[]State{StatePending, StateActive, StateDone},
		StateArchive,
		func(fm *itemFrontmatter) error {
			fm.Resolution = resolutionDropped
			return nil
		},
	)
}

// Set changes frontmatter fields without moving the file. The body is kept verbatim.
func Set(root string, ref Ref, p Patch) (Item, error) {
	return transition(root, ref, allStates, "", func(fm *itemFrontmatter) error {
		applyPatch(fm, p)
		return nil
	})
}

// transition loads one item under the write lock and checks that its state is in
// from. It applies mutate, then moves the file to `to` unless `to` is empty.
// A pure rename keeps the file's bytes; a frontmatter change rewrites the file first.
//
//nolint:gocognit,nestif // one transition walks the four guards and the move; the guards are the point.
func transition(root string, ref Ref, from []State, to State, mutate func(*itemFrontmatter) error) (Item, error) {
	var out Item
	err := withWriteLock(root, func(proj Project, entries []entry, states map[string]State) error {
		e, err := findEntry(entries, ref.ID)
		if err != nil {
			return err
		}
		if !slices.Contains(from, e.state) {
			return fmt.Errorf("%w: %s is in %s/", ErrInvalidTransition, ref.ID, dirOf(e.state))
		}
		if mutate != nil {
			data, err := os.ReadFile(e.path)
			if err != nil {
				return err
			}
			src, body, err := splitFrontmatter(string(data))
			if err != nil {
				return fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, e.rel, err)
			}
			fm, err := decodeItem(src)
			if err != nil {
				return fmt.Errorf("%w: %s: %w", ErrInvalidFrontmatter, e.rel, err)
			}
			if err := mutate(&fm); err != nil {
				return err
			}
			if err := checkFrontmatter(fm, proj, states); err != nil {
				return err
			}
			doc, err := renderItem(fm, body)
			if err != nil {
				return err
			}
			if err := writeAtomic(e.path, doc); err != nil {
				return err
			}
		}
		if to != "" && to != e.state {
			if e, err = moveEntry(root, e, to); err != nil {
				return err
			}
		}
		fresh, errs := listEntries(root)
		if len(errs) > 0 {
			return errors.Join(errs...)
		}
		item, err := readItem(e, proj.Slug)
		if err != nil {
			return err
		}
		item.Blocked = isBlocked(item, stateIndex(fresh))
		// A write is short and runs under the lock; only a listing is worth canceling.
		dates, err := datesOf(context.Background(), root)
		if err != nil {
			return err
		}
		finishDates(dates, &item)
		out = item
		return nil
	})
	return out, err
}

// withWriteLock runs fn under root's write lock. fn sees a backlog that parses cleanly.
func withWriteLock(root string, fn func(proj Project, entries []entry, states map[string]State) error) error {
	if _, err := os.Stat(root); err != nil {
		return fmt.Errorf("%w: %s", ErrRootNotFound, root)
	}
	release, err := acquireLock(root)
	if err != nil {
		return err
	}
	defer release()
	proj, err := readProject(root)
	if err != nil {
		return err
	}
	entries, errs := listEntries(root)
	if len(errs) > 0 {
		return errors.Join(errs...)
	}
	return fn(proj, entries, stateIndex(entries))
}

// checkFrontmatter applies the rules that need project.md and the other items.
func checkFrontmatter(fm itemFrontmatter, proj Project, states map[string]State) error {
	if err := fm.validate(); err != nil {
		return fmt.Errorf("%w: %w", ErrInvalidFrontmatter, err)
	}
	if !slices.Contains(proj.Sections, fm.Section) {
		return fmt.Errorf("%w: %q", ErrUnknownSection, fm.Section)
	}
	for _, ref := range fm.BlockedBy {
		if _, ok := states[ref]; !ok && isLocalRef(ref) {
			return fmt.Errorf("%w: %s", ErrUnknownBlocker, ref)
		}
	}
	return nil
}

func applyPatch(fm *itemFrontmatter, p Patch) {
	if p.Priority != nil {
		fm.Priority = *p.Priority
	}
	if p.Section != nil {
		fm.Section = *p.Section
	}
	if p.Topics != nil {
		fm.Topics = *p.Topics
	}
	if p.BlockedBy != nil {
		fm.BlockedBy = *p.BlockedBy
	}
	if p.Related != nil {
		fm.Related = *p.Related
	}
}

// permDir and permFile are the modes of the folders and files the backlog
// writes: private to the user, since the tree is a checkout only git shares.
const (
	permDir  = 0o750
	permFile = 0o600
)

// moveEntry renames an item file into the folder of state `to`.
func moveEntry(root string, e entry, to State) (entry, error) {
	dir := filepath.Join(root, dirOf(to))
	if err := os.MkdirAll(dir, permDir); err != nil {
		return entry{}, err
	}
	name := filepath.Base(e.path)
	newPath := filepath.Join(dir, name)
	if err := os.Rename(e.path, newPath); err != nil {
		return entry{}, err
	}
	return entry{id: e.id, state: to, path: newPath, rel: filepath.Join(dirOf(to), name)}, nil
}

// createExclusive writes a new file. It fails with fs.ErrExist if the file already exists.
func createExclusive(path, content string) error {
	if err := os.MkdirAll(filepath.Dir(path), permDir); err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, permFile)
	if err != nil {
		return err
	}
	if _, err := f.WriteString(content); err != nil {
		_ = f.Close()
		return err
	}
	return f.Close()
}

// writeAtomic replaces path with content through a temporary file in the same folder.
func writeAtomic(path, content string) error {
	if err := fileio.WriteFileAtomic(path, []byte(content), permFile); err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}
