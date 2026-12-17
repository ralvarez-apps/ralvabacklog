package cli

import (
	"context"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/spf13/cobra"

	"go.ralva.dev/ralvabacklog/backlog"
	"go.ralva.dev/ralvabacklog/gitdates"
	"go.ralva.dev/ralvabacklog/internal/config"
	"go.ralva.dev/ralvabacklog/internal/pushstate"
)

const (
	// defaultDebounce coalesces a save that writes several times, and the index
	// churn a commit produces, into one push.
	defaultDebounce = 500 * time.Millisecond
	// eventBuffer keeps a burst from blocking the fsnotify goroutine.
	eventBuffer = 256
)

// watcher turns filesystem notifications into changed paths. The production
// watcher never closes Events on its own; a test closes it to end the loop.
type watcher interface {
	Events() <-chan string
	Close() error
}

// watchFactory builds a watcher for the given directories.
type watchFactory func(roots []watchRoot) (watcher, error)

// watchRoot is one directory in the watch set. recursive adds every directory
// below it; the git directory is watched flat so .git/objects is never walked.
type watchRoot struct {
	path      string
	recursive bool
}

// watchTarget pairs a push target with the roots whose events belong to it.
type watchTarget struct {
	target   target
	prefixes []string
}

// watchLoop owns the state of one --watch run: what changed, and when to flush.
type watchLoop struct {
	app       *app
	cmd       *cobra.Command
	client    pusher
	watched   []watchTarget
	targets   []target
	cfg       *config.Config
	store     *pushstate.Store
	debouncer debouncer
	dirty     map[string]bool
}

// debouncer coalesces a burst of events into one push. A zero delay arms
// nothing, so the caller pushes on the event itself.
type debouncer struct {
	delay time.Duration
	timer *time.Timer
	tick  <-chan time.Time
}

// arm starts or restarts the quiet period.
func (d *debouncer) arm() {
	if d.delay == 0 {
		return
	}
	if d.timer == nil {
		d.timer = time.NewTimer(d.delay)
		d.tick = d.timer.C
		return
	}
	if !d.timer.Stop() {
		select {
		case <-d.timer.C:
		default:
		}
	}
	d.timer.Reset(d.delay)
	d.tick = d.timer.C
}

// fired consumes the tick, so the loop waits for the next arm.
func (d *debouncer) fired() { d.tick = nil }

// stop releases the timer at the end of the run.
func (d *debouncer) stop() {
	if d.timer != nil {
		d.timer.Stop()
	}
}

// defaultWatch is the production factory. It is a variable so a test can supply
// its own through deps.
var defaultWatch watchFactory = func(roots []watchRoot) (watcher, error) {
	return newFSWatcher(roots)
}

// watchPush pushes once, then pushes again whenever a watched backlog or the
// git refs that date it change. A failed push ends the watch with the same exit
// code a one-shot push would use; a supervisor restarts it.
func (a *app) watchPush(
	cmd *cobra.Command,
	client pusher,
	targets []target,
	cfg *config.Config,
	store *pushstate.Store,
	debounce time.Duration,
) error {
	ctx, stop := signal.NotifyContext(cmd.Context(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	watched, roots, err := buildWatch(targets)
	if err != nil {
		return backlog.Classify(err)
	}
	// Subscribe before the first push: a save that lands while the snapshot is
	// being built is buffered and pushed next, not lost.
	w, err := a.watch(roots)
	if err != nil {
		return err
	}
	defer func() { _ = w.Close() }()
	rows, err := a.pushAll(ctx, cmd, client, targets, cfg, store)
	if err != nil {
		return err
	}
	if err := a.printRows(cmd, rows); err != nil {
		return err
	}
	loop := &watchLoop{
		app:       a,
		cmd:       cmd,
		client:    client,
		watched:   watched,
		targets:   targets,
		cfg:       cfg,
		store:     store,
		debouncer: debouncer{delay: debounce},
		dirty:     make(map[string]bool, len(targets)),
	}
	defer loop.debouncer.stop()
	return loop.run(ctx, w.Events())
}

// buildWatch maps each target to the paths that can change it: its backlog root
// and the git directory whose refs move its dates. The returned roots are what
// the watcher subscribes to.
func buildWatch(targets []target) ([]watchTarget, []watchRoot, error) {
	watched := make([]watchTarget, 0, len(targets))
	roots := make([]watchRoot, 0, len(targets))
	index := make(map[string]int, len(targets))
	for _, t := range targets {
		root, err := filepath.Abs(t.root)
		if err != nil {
			return nil, nil, fmt.Errorf("watch %s: %w", t.root, err)
		}
		if _, err := os.Stat(root); err != nil {
			return nil, nil, fmt.Errorf("%w: %s", backlog.ErrRootNotFound, root)
		}
		one := watchTarget{target: t, prefixes: []string{root}}
		roots = addRoot(roots, index, watchRoot{path: root, recursive: true})
		if worktree, ok := gitdates.WorktreeRoot(root); ok {
			if gitDir, commonDir, found := gitDirs(worktree); found {
				// Only a ref move changes the dates; index churn from `git status`
				// must not cause a push, though the git directory must be watched
				// to see HEAD and packed-refs rewritten.
				one.prefixes = append(one.prefixes,
					filepath.Join(commonDir, "refs"),
					filepath.Join(commonDir, "packed-refs"),
					filepath.Join(gitDir, "HEAD"))
				roots = addIfDir(roots, index, commonDir, false)
				roots = addIfDir(roots, index, filepath.Join(commonDir, "refs"), true)
				if gitDir != commonDir {
					roots = addIfDir(roots, index, gitDir, false)
				}
			}
		}
		watched = append(watched, one)
	}
	return watched, roots, nil
}

// gitDirs returns the private and common git directories of a work tree. A
// linked worktree keeps its HEAD under .git/worktrees/<name> and its refs in the
// main checkout, so both have to be watched. ok is false when there is no .git.
func gitDirs(worktree string) (gitDir, commonDir string, ok bool) {
	dotGit := filepath.Join(worktree, ".git")
	info, err := os.Stat(dotGit)
	if err != nil {
		return "", "", false
	}
	if info.IsDir() {
		return dotGit, dotGit, true
	}
	raw, err := os.ReadFile(dotGit)
	if err != nil {
		return "", "", false
	}
	line, found := strings.CutPrefix(strings.TrimSpace(string(raw)), "gitdir:")
	if !found {
		return "", "", false
	}
	gitDir = strings.TrimSpace(line)
	if !filepath.IsAbs(gitDir) {
		gitDir = filepath.Join(worktree, gitDir)
	}
	if gitInfo, statErr := os.Stat(gitDir); statErr != nil || !gitInfo.IsDir() {
		return "", "", false
	}
	commonDir = gitDir
	if raw, readErr := os.ReadFile(filepath.Join(gitDir, "commondir")); readErr == nil {
		common := strings.TrimSpace(string(raw))
		if !filepath.IsAbs(common) {
			common = filepath.Join(gitDir, common)
		}
		if commonInfo, statErr := os.Stat(common); statErr == nil && commonInfo.IsDir() {
			commonDir = filepath.Clean(common)
		}
	}
	return gitDir, commonDir, true
}

// addIfDir adds a directory only when it exists: a packed repository may have no
// refs directory, and that is not an error.
func addIfDir(roots []watchRoot, index map[string]int, path string, recursive bool) []watchRoot {
	info, err := os.Stat(path)
	if err != nil || !info.IsDir() {
		return roots
	}
	return addRoot(roots, index, watchRoot{path: path, recursive: recursive})
}

// addRoot appends a root once, upgrading it to recursive if a later target
// needs the subtree too.
func addRoot(roots []watchRoot, index map[string]int, root watchRoot) []watchRoot {
	if at, ok := index[root.path]; ok {
		if root.recursive {
			roots[at].recursive = true
		}
		return roots
	}
	index[root.path] = len(roots)
	return append(roots, root)
}

// run is the watch loop: one event marks its target dirty, and the debouncer
// decides when the dirty set is pushed.
func (l *watchLoop) run(ctx context.Context, events <-chan string) error {
	for {
		select {
		case <-ctx.Done():
			return nil
		case path, ok := <-events:
			if !ok {
				return nil
			}
			if err := l.changed(ctx, path); err != nil {
				return err
			}
		case <-l.debouncer.tick:
			l.debouncer.fired()
			if err := l.flush(ctx); err != nil {
				return err
			}
		}
	}
}

// changed records the target a path belongs to and flushes it when there is no
// debounce to wait for.
func (l *watchLoop) changed(ctx context.Context, path string) error {
	t, found := targetFor(l.watched, path)
	if !found {
		return nil
	}
	l.dirty[t.repoPath] = true
	l.debouncer.arm()
	if l.debouncer.delay != 0 {
		return nil
	}
	return l.flush(ctx)
}

// flush pushes the dirty targets in registry order.
func (l *watchLoop) flush(ctx context.Context) error {
	pending := make([]target, 0, len(l.dirty))
	for _, t := range l.targets {
		if l.dirty[t.repoPath] {
			pending = append(pending, t)
		}
	}
	clear(l.dirty)
	if len(pending) == 0 {
		return nil
	}
	rows, err := l.app.pushAll(ctx, l.cmd, l.client, pending, l.cfg, l.store)
	if err != nil {
		return err
	}
	return l.app.printRows(l.cmd, rows)
}

// targetFor finds the target a changed path belongs to.
func targetFor(watched []watchTarget, path string) (target, bool) {
	for _, one := range watched {
		for _, prefix := range one.prefixes {
			if path == prefix || strings.HasPrefix(path, prefix+string(os.PathSeparator)) {
				return one.target, true
			}
		}
	}
	return target{}, false
}

// fsWatcher is the production watcher: fsnotify over the backlog roots and the
// git refs that move HEAD.
type fsWatcher struct {
	notify *fsnotify.Watcher
	events chan string
	done   chan struct{}
	once   sync.Once
}

// newFSWatcher subscribes to every root. A directory created later below a
// recursive root is added when the create event arrives.
func newFSWatcher(roots []watchRoot) (*fsWatcher, error) {
	notify, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("watch: %w", err)
	}
	for _, root := range roots {
		if err := subscribe(notify, root); err != nil {
			_ = notify.Close()
			return nil, err
		}
	}
	w := &fsWatcher{notify: notify, events: make(chan string, eventBuffer), done: make(chan struct{})}
	go w.forward()
	return w, nil
}

// subscribe adds one root, walking it when it is recursive.
func subscribe(notify *fsnotify.Watcher, root watchRoot) error {
	if !root.recursive {
		if err := notify.Add(root.path); err != nil {
			return fmt.Errorf("watch %s: %w", root.path, err)
		}
		return nil
	}
	err := filepath.WalkDir(root.path, func(path string, entry fs.DirEntry, walkErr error) error {
		if walkErr != nil {
			return walkErr
		}
		if !entry.IsDir() {
			return nil
		}
		if addErr := notify.Add(path); addErr != nil {
			return fmt.Errorf("watch %s: %w", path, addErr)
		}
		return nil
	})
	if err != nil {
		return fmt.Errorf("watch %s: %w", root.path, err)
	}
	return nil
}

// Events is the channel of changed paths.
func (w *fsWatcher) Events() <-chan string { return w.events }

// Close releases the inotify handles and stops the forwarding goroutine.
func (w *fsWatcher) Close() error {
	w.once.Do(func() { close(w.done) })
	if err := w.notify.Close(); err != nil {
		return fmt.Errorf("watch: close: %w", err)
	}
	return nil
}

// forward reports changed paths, ignoring chmod-only noise. The channel is not
// closed on Close: the consumer stops on its context, and a test owns its own
// channel.
func (w *fsWatcher) forward() {
	for {
		select {
		case event, ok := <-w.notify.Events:
			if !ok {
				return
			}
			w.addCreatedDir(event)
			if event.Op == fsnotify.Chmod {
				continue
			}
			select {
			case <-w.done:
				return
			case w.events <- event.Name:
			}
		case err, ok := <-w.notify.Errors:
			if !ok {
				return
			}
			// fsnotify reports a full queue here: events were dropped, not lost
			// for good, so say so and let the next change arrive.
			fmt.Fprintf(os.Stderr, "rbg: warning: watch: %v\n", err)
		}
	}
}

// addCreatedDir keeps a recursive watch complete when a directory appears.
func (w *fsWatcher) addCreatedDir(event fsnotify.Event) {
	if event.Op&fsnotify.Create == 0 {
		return
	}
	info, err := os.Stat(event.Name)
	if err != nil || !info.IsDir() {
		return
	}
	// A directory that cannot be added only misses events below it; the rest of
	// the watch keeps working, and the next change above it still triggers.
	if err := subscribe(w.notify, watchRoot{path: event.Name, recursive: true}); err != nil {
		return
	}
}
