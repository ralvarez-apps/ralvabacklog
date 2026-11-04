package main

import (
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/go-git/go-git/v5"
	"github.com/go-git/go-git/v5/config"
	"github.com/go-git/go-git/v5/plumbing/object"

	"github.com/ralvarez-apps/autobacklog/core/gitdates"
)

// commitBacklog stages everything under root and commits it with message.
// It refuses when files outside root are already staged, so the commit holds
// only backlog changes. A root with no changes makes no commit.
func commitBacklog(root, message string) error {
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	top, ok := gitdates.WorktreeRoot(abs)
	if !ok {
		return errors.New("the backlog root is not inside a git repository")
	}
	repo, err := git.PlainOpen(top)
	if err != nil {
		return err
	}
	wt, err := repo.Worktree()
	if err != nil {
		return err
	}
	rel, err := filepath.Rel(top, abs)
	if err != nil {
		return err
	}
	rel = filepath.ToSlash(rel)

	status, err := wt.Status()
	if err != nil {
		return err
	}
	for path, st := range status {
		if st.Staging != git.Unmodified && !inside(path, rel) {
			return fmt.Errorf("%s is staged outside the backlog root; unstage it or commit by hand", path)
		}
	}
	if err := wt.AddWithOptions(&git.AddOptions{Path: rel, All: true}); err != nil {
		return err
	}
	sig, err := author(repo)
	if err != nil {
		return err
	}
	_, err = wt.Commit(message, &git.CommitOptions{Author: sig, Committer: sig})
	if errors.Is(err, git.ErrEmptyCommit) {
		return nil
	}
	return err
}

// inside reports whether path (relative to the repo top) is under rel.
func inside(path, rel string) bool {
	return rel == "." || path == rel || strings.HasPrefix(path, rel+"/")
}

// author reads user.name and user.email. The repo's own config wins over the global one.
func author(repo *git.Repository) (*object.Signature, error) {
	name, email := "", ""
	if global, err := repo.ConfigScoped(config.GlobalScope); err == nil {
		name, email = global.User.Name, global.User.Email
	}
	if local, err := repo.Config(); err == nil {
		if local.User.Name != "" {
			name = local.User.Name
		}
		if local.User.Email != "" {
			email = local.User.Email
		}
	}
	if name == "" || email == "" {
		return nil, errors.New("set user.name and user.email in git config")
	}
	return &object.Signature{Name: name, Email: email, When: time.Now()}, nil
}
