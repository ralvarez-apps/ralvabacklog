// Package gitdates derives created_at and done_at from the git history, using
// go-git (no git binary needed). The md does not store dates (portal-design.md, §6).
package gitdates

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Dates are the dates of one file. Zero values mean no commit touches it.
type Dates struct {
	CreatedAt time.Time // first commit that added the file
	DoneAt    time.Time // latest commit that added or renamed the file to its current path
}

// fileChange is one file-level change in a commit, by name. An empty from means
// the file was added; an empty to means it was deleted.
type fileChange struct {
	from, to string
}

// ForFile returns the dates of file, following renames backwards like
// `git log --follow`. A file outside a git work tree, in a repo without commits,
// or not committed yet returns zero Dates and no error.
//
// It walks the whole history for the one name, so a rename from anywhere in the
// tree is followed. A listing wants ForTree instead: this one costs a diff per
// commit per file, which is the cost ForTree exists to avoid.
func ForFile(file string) (Dates, error) {
	abs, err := filepath.Abs(file)
	if err != nil {
		return Dates{}, err
	}
	root, ok := WorktreeRoot(filepath.Dir(abs))
	if !ok {
		return Dates{}, nil
	}
	repo, err := git.PlainOpen(root)
	if err != nil {
		return Dates{}, err
	}
	head, err := repo.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return Dates{}, nil
	}
	if err != nil {
		return Dates{}, err
	}
	rel, err := filepath.Rel(root, abs)
	if err != nil {
		return Dates{}, err
	}
	return follow(repo, head.Hash(), filepath.ToSlash(rel))
}

// follow walks history from `from` backwards, one diff per commit against its
// first parent, and tracks one file's name through renames. The walk runs to the
// root commit, so an earlier add of the same name still counts for created_at,
// as `git log --follow --diff-filter=A` does.
func follow(repo *git.Repository, from plumbing.Hash, name string) (Dates, error) {
	commits, err := repo.Log(&git.LogOptions{From: from, Order: git.LogOrderCommitterTime})
	if err != nil {
		return Dates{}, err
	}
	defer commits.Close()

	var dates Dates
	current := name // the file's name at this point in history
	err = commits.ForEach(func(c *object.Commit) error {
		changes, err := fileChanges(c, "")
		if err != nil {
			return err
		}
		when := c.Committer.When
		for _, ch := range changes {
			// Arrival at the current path: an add or a rename into it. Newest first, so the first one wins.
			if ch.to == name && ch.from != ch.to && dates.DoneAt.IsZero() {
				dates.DoneAt = when
			}
			if ch.to != current {
				continue
			}
			switch {
			case ch.from == "":
				dates.CreatedAt = when // the last add seen is the oldest one
			case ch.from != ch.to:
				current = ch.from // this commit renamed the file from ch.from
			}
		}
		return nil
	})
	return dates, err
}

// ForTree returns the dates of every file under dir, keyed by the path relative
// to dir. It walks the history once, so a listing costs one diff per commit
// instead of one per file and commit — which is the difference between a second
// and an hour on a repo with a long history.
//
// Renames are followed while both names are under dir, which is where a backlog
// item moves (pending/ to done/, say). A file that entered dir by a rename from
// outside it starts its history at the rename: ForFile is the precise tool for
// the single-file case.
//
// A dir outside a git work tree, or a repo without commits, returns an empty map
// and no error. Files that no commit touches are absent from the map.
func ForTree(dir string) (map[string]Dates, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	root, ok := WorktreeRoot(abs)
	if !ok {
		return map[string]Dates{}, nil
	}
	repo, err := git.PlainOpen(root)
	if err != nil {
		return nil, err
	}
	head, err := repo.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return map[string]Dates{}, nil
	}
	if err != nil {
		return nil, err
	}
	prefix, err := filepath.Rel(root, abs)
	if err != nil {
		return nil, err
	}
	prefix = filepath.ToSlash(prefix)
	if prefix == "." {
		prefix = ""
	}

	tracked, err := walk(repo, head.Hash(), prefix)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Dates, len(tracked))
	for path, dates := range tracked {
		rel, ok := underPrefix(path, prefix)
		if !ok {
			continue
		}
		out[rel] = dates
	}
	return out, nil
}

// underPrefix reports whether path is under prefix and returns it relative to
// prefix. An empty prefix keeps every path.
func underPrefix(path, prefix string) (string, bool) {
	if prefix == "" {
		return path, true
	}
	rel, ok := strings.CutPrefix(path, prefix+"/")
	return rel, ok
}

// WorktreeRoot returns the nearest directory at or above dir that holds a .git entry.
func WorktreeRoot(dir string) (string, bool) {
	for {
		if _, err := os.Stat(filepath.Join(dir, ".git")); err == nil {
			return dir, true
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", false
		}
		dir = parent
	}
}

// walk follows every path in the history backwards once, from the given commit
// to the root commit, and returns the dates of each file under its current name.
// A rename is followed by remembering that the old name became the new one, so a
// path that existed under several names accumulates the oldest add and the
// newest rename.
//
// Commits whose subtree at prefix is unchanged against their first parent are
// skipped without a diff: most commits of a repo touch files outside the
// backlog, and diffing their whole tree is the cost that makes an index slow.
func walk(repo *git.Repository, from plumbing.Hash, prefix string) (map[string]Dates, error) {
	commits, err := repo.Log(&git.LogOptions{From: from, Order: git.LogOrderCommitterTime})
	if err != nil {
		return nil, err
	}
	defer commits.Close()

	created := map[string]time.Time{}
	done := map[string]time.Time{}
	alias := map[string]string{} // historical name -> name in the current tree

	err = commits.ForEach(func(c *object.Commit) error {
		touched, err := subtreeChanged(c, prefix)
		if err != nil {
			return err
		}
		if !touched {
			return nil
		}
		changes, err := fileChanges(c, prefix)
		if err != nil {
			return err
		}
		record(created, done, alias, changes, c.Committer.When)
		return nil
	})
	if err != nil {
		return nil, err
	}

	out := make(map[string]Dates, len(created)+len(done))
	for path, at := range created {
		out[path] = Dates{CreatedAt: at, DoneAt: done[path]}
	}
	for path, at := range done {
		if _, ok := out[path]; !ok {
			out[path] = Dates{DoneAt: at}
		}
	}
	return out, nil
}

// record keeps, for every path the changes touch, the oldest add as created_at
// and the first rename in the walk (the newest in history) as done_at.
func record(
	created, done map[string]time.Time,
	alias map[string]string,
	changes []fileChange,
	when time.Time,
) {
	for _, ch := range changes {
		if ch.to == "" {
			continue // a deletion has no dates to give the current tree
		}
		current := resolve(alias, ch.to)
		switch {
		case ch.from == "":
			// Walking backwards, every earlier add overwrites: the last one seen
			// is the oldest, which is what created_at means.
			created[current] = when
		case ch.from != ch.to:
			if _, seen := done[current]; !seen {
				done[current] = when // newest first: the first rename wins
			}
			alias[ch.from] = current
		}
	}
}

// resolve follows the rename chain of a path to the name it has in the current
// tree, with the map flattened as it goes.
func resolve(alias map[string]string, path string) string {
	current := path
	for {
		next, ok := alias[current]
		if !ok || next == current {
			break
		}
		current = next
	}
	if current != path {
		alias[path] = current
	}
	return current
}

// subtreeChanged reports whether the tree at prefix differs between c and its
// first parent. The root commit always counts as changed.
func subtreeChanged(c *object.Commit, prefix string) (bool, error) {
	if c.NumParents() == 0 {
		return true, nil
	}
	current, hasCurrent, err := subtreeHash(c, prefix)
	if err != nil {
		return false, err
	}
	parent, err := c.Parent(0)
	if err != nil {
		return false, err
	}
	previous, hasPrevious, err := subtreeHash(parent, prefix)
	if err != nil {
		return false, err
	}
	return hasCurrent != hasPrevious || current != previous, nil
}

// subtreeHash is the hash of the tree at prefix, or false when the commit has no
// such directory.
func subtreeHash(c *object.Commit, prefix string) (plumbing.Hash, bool, error) {
	tree, err := c.Tree()
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	if prefix == "" {
		return tree.Hash, true, nil
	}
	entry, err := tree.FindEntry(prefix)
	if errors.Is(err, object.ErrEntryNotFound) || errors.Is(err, object.ErrDirectoryNotFound) {
		return plumbing.ZeroHash, false, nil
	}
	if err != nil {
		return plumbing.ZeroHash, false, err
	}
	return entry.Hash, true, nil
}

// fileChanges lists the file-level changes of c against its first parent. The
// root commit has no parent, so every file under prefix counts as added.
func fileChanges(c *object.Commit, prefix string) ([]fileChange, error) {
	tree, err := c.Tree()
	if err != nil {
		return nil, err
	}
	if c.NumParents() == 0 {
		return rootFiles(tree, prefix)
	}
	parent, err := c.Parent(0)
	if err != nil {
		return nil, err
	}
	parentTree, err := parent.Tree()
	if err != nil {
		return nil, err
	}
	changes, err := object.DiffTreeWithOptions(
		context.Background(),
		parentTree,
		tree,
		&object.DiffTreeOptions{DetectRenames: true},
	)
	if err != nil {
		return nil, err
	}
	out := make([]fileChange, 0, len(changes))
	for _, ch := range changes {
		out = append(out, fileChange{from: ch.From.Name, to: ch.To.Name})
	}
	return out, nil
}

// rootFiles lists the files the root commit adds under prefix. A root commit is
// read once per repo, so listing the tree and filtering is cheap enough, and it
// avoids resolving the subtree object by hand.
func rootFiles(tree *object.Tree, prefix string) ([]fileChange, error) {
	var out []fileChange
	err := tree.Files().ForEach(func(f *object.File) error {
		if _, ok := underPrefix(f.Name, prefix); ok {
			out = append(out, fileChange{to: f.Name})
		}
		return nil
	})
	return out, err
}
