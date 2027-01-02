package hooks

import (
	"path/filepath"

	"github.com/go-git/go-git/v5"

	"go.ralva.dev/ralvabacklog/gitdates"
)

type gitMeta struct {
	Branch     string
	HeadCommit string
	BaseCommit string
	Dirty      bool
}

func worktreeTop(root string) string {
	abs, err := filepath.Abs(root)
	if err != nil {
		return root
	}
	if top, ok := gitdates.WorktreeRoot(abs); ok {
		return top
	}

	return abs
}

func readGitMeta(absRoot string) gitMeta {
	var meta gitMeta
	if head, err := gitdates.Head(absRoot); err == nil {
		meta.HeadCommit = head
	}
	top, ok := gitdates.WorktreeRoot(absRoot)
	if !ok {
		return meta
	}
	repo, err := git.PlainOpen(top)
	if err != nil {
		return meta
	}
	if ref, refErr := repo.Head(); refErr == nil && ref.Name().IsBranch() {
		meta.Branch = ref.Name().Short()
	}
	rel, relErr := filepath.Rel(top, absRoot)
	if relErr != nil {
		return meta
	}
	rel = filepath.ToSlash(rel)
	wt, wtErr := repo.Worktree()
	if wtErr != nil {
		return meta
	}
	status, stErr := wt.Status()
	if stErr != nil {
		return meta
	}
	for path, st := range status {
		if st.Staging == git.Unmodified && st.Worktree == git.Unmodified {
			continue
		}
		if rel == "." || path == rel || (len(path) > len(rel) && path[:len(rel)+1] == rel+"/") {
			meta.Dirty = true
			break
		}
	}

	return meta
}
