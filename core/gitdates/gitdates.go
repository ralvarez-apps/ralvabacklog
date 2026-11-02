// Package gitdates derives created_at and done_at from the git history, using
// go-git (no git binary needed). The md does not store dates (portal-design.md, §6).
package gitdates

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
	"github.com/go-git/go-git/v5/plumbing/object"
)

// Dates are the dates of one backlog file. Zero values mean no commit touches it.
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

// follow walks history from `from` backwards, one diff per commit against its
// first parent. It tracks the file's name through renames. The walk runs to the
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
		changes, err := fileChanges(c)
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

// fileChanges lists the file-level changes of c against its first parent. The
// root commit has no parent, so every file in it counts as added.
func fileChanges(c *object.Commit) ([]fileChange, error) {
	tree, err := c.Tree()
	if err != nil {
		return nil, err
	}
	if c.NumParents() == 0 {
		var out []fileChange
		err := tree.Files().ForEach(func(f *object.File) error {
			out = append(out, fileChange{to: f.Name})
			return nil
		})
		return out, err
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
