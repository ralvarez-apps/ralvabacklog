package gitdates

import (
	"errors"
	"path/filepath"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/plumbing"
)

// Head returns the commit HEAD points at in the work tree that holds dir. It
// returns "" and no error when dir is outside a work tree or the repository has
// no commit, which is the same case where an item has no dates yet.
func Head(dir string) (string, error) {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return "", err
	}
	root, ok := WorktreeRoot(abs)
	if !ok {
		return "", nil
	}
	repo, err := git.PlainOpen(root)
	if err != nil {
		return "", err
	}
	head, err := repo.Head()
	if errors.Is(err, plumbing.ErrReferenceNotFound) {
		return "", nil
	}
	if err != nil {
		return "", err
	}
	return head.Hash().String(), nil
}
