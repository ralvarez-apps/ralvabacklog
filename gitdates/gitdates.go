// Package gitdates derives created_at and done_at from the git history, using
// go-git (no git binary needed). The md does not store dates (portal-design.md, §6).
package gitdates

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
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

// cacheKey identifies one tree: its repo root and its prefix in the work tree.
type cacheKey struct {
	root   string
	prefix string
}

// Cache remembers the dates of a tree between calls, keyed by the repo root, the
// prefix and HEAD. A long-lived process (the MCP server) keeps one; a new commit
// moves HEAD and drops the entry, so a cached listing is never stale.
//
// The returned maps are shared: callers must not modify them. The zero value is
// ready to use and safe for concurrent calls.
type Cache struct {
	mu      sync.Mutex
	entries map[cacheKey]cachedTree
}

// cachedTree is the dates of one prefix at one HEAD.
type cachedTree struct {
	head  plumbing.Hash
	dates map[string]Dates
}

// treeRef is where a directory sits: its repo, that repo's HEAD and the prefix
// of the directory in the work tree.
type treeRef struct {
	root   string
	repo   *git.Repository
	head   plumbing.Hash
	prefix string
}

// ForTree returns the dates of every file under dir. It is ForTree with a cache:
// a second call against the same HEAD does no history walk.
func (c *Cache) ForTree(ctx context.Context, dir string) (map[string]Dates, error) {
	ref, ok, err := resolveTree(dir)
	if err != nil {
		return nil, err
	}
	if !ok {
		return map[string]Dates{}, nil
	}
	key := cacheKey{root: ref.root, prefix: ref.prefix}
	c.mu.Lock()
	entry, hit := c.entries[key]
	c.mu.Unlock()
	if hit && entry.head == ref.head {
		return entry.dates, nil
	}
	dates, err := ref.dates(ctx)
	if err != nil {
		return nil, err
	}
	c.mu.Lock()
	if c.entries == nil {
		c.entries = make(map[cacheKey]cachedTree)
	}
	c.entries[key] = cachedTree{head: ref.head, dates: dates}
	c.mu.Unlock()
	return dates, nil
}

// dates walks the history of the tree and returns its files keyed by their path
// relative to its prefix.
func (t treeRef) dates(ctx context.Context) (map[string]Dates, error) {
	tracked, err := walk(ctx, t.repo, t.head, t.prefix)
	if err != nil {
		return nil, err
	}
	out := make(map[string]Dates, len(tracked))
	for path, dates := range tracked {
		rel, ok := underPrefix(path, t.prefix)
		if !ok {
			continue
		}
		out[rel] = dates
	}
	return out, nil
}

// ForFile returns the dates of file, following renames backwards like
// `git log --follow`. A file outside a git work tree, in a repo without commits,
// or not committed yet returns zero Dates and no error.
//
// It walks the whole history for the one name, so a rename from anywhere in the
// tree is followed. A listing wants ForTree instead: this one costs a diff per
// commit per file, which is the cost ForTree exists to avoid.
func ForFile(ctx context.Context, file string) (Dates, error) {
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
	return follow(ctx, repo, head.Hash(), filepath.ToSlash(rel))
}

// follow walks history from `from` backwards, one diff per commit against its
// first parent, and tracks one file's name through renames. The walk runs to the
// root commit, so an earlier add of the same name still counts for created_at,
// as `git log --follow --diff-filter=A` does.
func follow(ctx context.Context, repo *git.Repository, from plumbing.Hash, name string) (Dates, error) {
	commits, err := repo.Log(&git.LogOptions{From: from, Order: git.LogOrderCommitterTime})
	if err != nil {
		return Dates{}, err
	}
	defer commits.Close()

	var dates Dates
	current := name // the file's name at this point in history
	err = commits.ForEach(func(c *object.Commit) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("history walk: %w", err)
		}
		changes, err := fileChanges(ctx, c, "")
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
func ForTree(ctx context.Context, dir string) (map[string]Dates, error) {
	ref, ok, err := resolveTree(dir)
	if err != nil {
		return nil, err
	}
	if !ok {
		return map[string]Dates{}, nil
	}
	return ref.dates(ctx)
}

// resolveTree finds the repo and HEAD that hold dir. ok is false when dir is
// outside a git work tree or the repo has no commits, so there are no dates.
func resolveTree(dir string) (ref treeRef, ok bool, err error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return treeRef{}, false, err
	}
	root, ok := WorktreeRoot(abs)
	if !ok {
		return treeRef{}, false, nil
	}
	repo, err := git.PlainOpen(root)
	if err != nil {
		return treeRef{}, false, err
	}
	head, err := repo.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return treeRef{}, false, nil
	}
	if err != nil {
		return treeRef{}, false, err
	}
	prefix, err := filepath.Rel(root, abs)
	if err != nil {
		return treeRef{}, false, err
	}
	prefix = filepath.ToSlash(prefix)
	if prefix == "." {
		prefix = ""
	}
	return treeRef{root: root, repo: repo, head: head.Hash(), prefix: prefix}, true, nil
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
func walk(ctx context.Context, repo *git.Repository, from plumbing.Hash, prefix string) (map[string]Dates, error) {
	commits, err := repo.Log(&git.LogOptions{From: from, Order: git.LogOrderCommitterTime})
	if err != nil {
		return nil, err
	}
	defer commits.Close()

	created := map[string]time.Time{}
	done := map[string]time.Time{}
	alias := map[string]string{} // historical name -> name in the current tree

	err = commits.ForEach(func(c *object.Commit) error {
		if err := ctx.Err(); err != nil {
			return fmt.Errorf("history walk: %w", err)
		}
		touched, err := subtreeChanged(c, prefix)
		if err != nil {
			return err
		}
		if !touched {
			return nil
		}
		changes, err := fileChanges(ctx, c, prefix)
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

// fileChanges lists the file-level changes of c against its first parent, for
// the files under prefix; names are relative to the repo root. The root commit
// has no parent, so every file under prefix counts as added.
//
// Only the subtree at prefix is diffed. Rename detection compares every added
// file with every deleted one, so diffing the whole tree makes a commit that
// moves thousands of files elsewhere in the repo cost minutes. A rename from
// outside prefix into it is seen as an add, as ForTree documents.
func fileChanges(ctx context.Context, c *object.Commit, prefix string) ([]fileChange, error) {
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
	from, err := subtree(parentTree, prefix)
	if err != nil {
		return nil, err
	}
	to, err := subtree(tree, prefix)
	if err != nil {
		return nil, err
	}
	changes, err := object.DiffTreeWithOptions(ctx, from, to, &object.DiffTreeOptions{DetectRenames: true})
	if err != nil {
		return nil, err
	}
	out := make([]fileChange, 0, len(changes))
	for _, ch := range changes {
		out = append(out, fileChange{from: withPrefix(prefix, ch.From.Name), to: withPrefix(prefix, ch.To.Name)})
	}
	return out, nil
}

// subtree returns the tree at prefix, or nil (an empty tree to the diff) when
// the commit has no such directory. An empty prefix is the whole tree.
func subtree(tree *object.Tree, prefix string) (*object.Tree, error) {
	if prefix == "" {
		return tree, nil
	}
	sub, err := tree.Tree(prefix)
	switch {
	case err == nil:
		return sub, nil
	case errors.Is(err, object.ErrDirectoryNotFound), errors.Is(err, object.ErrEntryNotFound):
		return nil, nil //nolint:nilnil // a nil tree is an empty side of the diff
	default:
		return nil, err
	}
}

// withPrefix puts prefix back on a name relative to it. An empty name stays
// empty: it marks the missing side of an add or a delete.
func withPrefix(prefix, name string) string {
	if prefix == "" || name == "" {
		return name
	}
	return prefix + "/" + name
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
