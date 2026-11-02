// Package gitdates derives created_at and done_at from the git history.
// The md does not store dates (portal-design.md, §6).
package gitdates

import (
	"bytes"
	"errors"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Dates are the dates of one backlog file. Zero values mean no commit touches it.
type Dates struct {
	CreatedAt time.Time // first commit that added the file
	DoneAt    time.Time // latest commit that added or renamed the file to its current path
}

// ForFile returns the dates of file. A file outside a git work tree, or one that
// is not committed yet, returns zero Dates and no error.
func ForFile(file string) (Dates, error) {
	dir, base := filepath.Dir(file), filepath.Base(file)
	var exitErr *exec.ExitError
	prefix, err := git(dir, "rev-parse", "--show-prefix")
	if err != nil {
		if errors.As(err, &exitErr) {
			return Dates{}, nil // not a git work tree
		}
		return Dates{}, err
	}
	// Git prints paths from the top of the work tree, so compare against the full path.
	want := strings.TrimRight(prefix, "\n") + base

	// A repo with no commits yet has no history to read.
	if _, err := git(dir, "rev-parse", "--verify", "--quiet", "HEAD"); err != nil {
		if errors.As(err, &exitErr) {
			return Dates{}, nil
		}
		return Dates{}, err
	}

	out, err := git(dir, "log", "--follow", "--name-status", "--format=%x1e%cI", "--", base)
	if err != nil {
		return Dates{}, err
	}
	return parseLog(out, want)
}

// parseLog reads the output of `git log --name-status` with commits newest first.
func parseLog(out, want string) (Dates, error) {
	var dates Dates
	for _, rec := range strings.Split(out, "\x1e") {
		lines := strings.Split(strings.TrimSpace(rec), "\n")
		if lines[0] == "" {
			continue
		}
		when, err := time.Parse(time.RFC3339, lines[0])
		if err != nil {
			return Dates{}, fmt.Errorf("gitdates: parse commit date %q: %w", lines[0], err)
		}
		for _, line := range lines[1:] {
			fields := strings.Split(line, "\t")
			if len(fields) < 2 {
				continue
			}
			status, dest := fields[0], fields[len(fields)-1]
			added := strings.HasPrefix(status, "A")
			if added {
				// Newest first, so the last add seen is the oldest one.
				dates.CreatedAt = when
			}
			arrived := added || strings.HasPrefix(status, "R")
			if arrived && dest == want && dates.DoneAt.IsZero() {
				// Newest first, so the first arrival at the current path is the latest.
				dates.DoneAt = when
			}
		}
	}
	return dates, nil
}

// git runs a git command in dir and returns its standard output.
func git(dir string, args ...string) (string, error) {
	cmd := exec.Command("git", append([]string{"-C", dir}, args...)...)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("gitdates: git %s: %w: %s", args[0], err, strings.TrimSpace(stderr.String()))
	}
	return string(out), nil
}
