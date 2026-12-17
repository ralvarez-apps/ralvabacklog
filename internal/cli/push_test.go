package cli

import (
	"bytes"
	"context"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	portalclient "go.ralva.dev/ralvadocket/client"
	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/ralvabacklog/internal/config"
)

// fakePusher answers like a portal and records what it was asked to store.
type fakePusher struct {
	mu      sync.Mutex
	got     []*backlogv1.PushSnapshotRequest
	changed bool
	err     error
	pushed  chan struct{}
}

func (f *fakePusher) Push(
	_ context.Context,
	req *backlogv1.PushSnapshotRequest,
) (*backlogv1.PushSnapshotResponse, error) {
	if f.err != nil {
		return nil, f.err
	}
	f.mu.Lock()
	f.got = append(f.got, req)
	f.mu.Unlock()
	if f.pushed != nil {
		f.pushed <- struct{}{}
	}
	return &backlogv1.PushSnapshotResponse{Project: &backlogv1.Project{
		Slug: req.GetProject().GetSlug(),
		Name: req.GetProject().GetName(),
	}, Changed: f.changed}, nil
}

func (f *fakePusher) Close() error { return nil }

// requests returns a copy of what the portal was asked to store.
func (f *fakePusher) requests() []*backlogv1.PushSnapshotRequest {
	f.mu.Lock()
	defer f.mu.Unlock()
	return append([]*backlogv1.PushSnapshotRequest(nil), f.got...)
}

// fakeDial is the transport a test injects.
func fakeDial(f *fakePusher) dialer {
	return func(_ string, _ portalclient.TokenSource) (pusher, error) { return f, nil }
}

// isolateConfig keeps the test off the user's rbg.toml and push state.
func isolateConfig(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	t.Setenv("CONFIG_FILE_rbg", "")
	t.Setenv("RBG_PORTAL", "")
	t.Setenv("RDK_PORTAL", "")
	t.Setenv("RBG_TIMEOUT", "")
	t.Setenv("RDK_TIMEOUT", "")
	t.Setenv("RBG_IDENTITY_URL", "http://identity.test")
	t.Setenv("RBG_IDENTITY_CLIENT_ID", "test-id")
	t.Setenv("RBG_IDENTITY_CLIENT_ID_FILE", "")
	t.Setenv("RBG_IDENTITY_CLIENT_SECRET", "test-secret")
	t.Setenv("RBG_IDENTITY_CLIENT_SECRET_FILE", "")
}

// rbgWith runs the CLI with a test transport.
func rbgWith(t *testing.T, dial dialer, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	return rbgWithDeps(t, deps{dial: dial, watch: defaultWatch}, args...)
}

// rbgWithDeps runs the CLI with every test seam.
func rbgWithDeps(t *testing.T, d deps, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = runWithDeps(d, args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestPushSendsTheSnapshot runs the command against a fake transport: the
// backlog root becomes one snapshot request, and the row reports the project,
// the item count and the portal's answer.
func TestPushSendsTheSnapshot(t *testing.T) {
	root := newRoot(t)
	if code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{changed: true}
	isolateConfig(t)

	code, out, errOut := rbgWith(t, fakeDial(fake), "push", "--portal", "portal.test:443", "--root", root)
	if code != exitOK {
		t.Fatalf("push exit = %d, stderr = %s", code, errOut)
	}
	got := fake.requests()
	if len(got) != 1 || len(got[0].GetItems()) != 1 {
		t.Fatalf("pushed %d requests, want one with one item", len(got))
	}
	if got[0].GetProject().GetSlug() == "" {
		t.Error("snapshot carries no project slug")
	}
	for _, want := range []string{"REPO", "PROJECT", "ITEMS", "CHANGED", "yes"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

// TestPushReadsTheRegistry: with no --root, every repo in rbg.toml is pushed, and
// a titles-only repo sends no body, whether the file set the visibility or only
// marked the repo as an employer's.
func TestPushReadsTheRegistry(t *testing.T) {
	cases := []struct{ name, stanza string }{
		{name: "explicit visibility", stanza: "visibility = \"titles-only\"\n"},
		{name: "employer default", stanza: "employer = true\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			private := newRoot(t)
			code, _, errOut := rbgRun(t, "add", "Private work", "--section", "api", "--root", private)
			if code != exitOK {
				t.Fatalf("add exit = %d, %s", code, errOut)
			}
			fake := &fakePusher{changed: true}
			isolateConfig(t)
			// isolateConfig set XDG_CONFIG_HOME; write the file where the loader looks.
			dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "rbg")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			file := "portal = \"portal.test:443\"\n\n" +
				"[[repos]]\npath = " + strconv.Quote(filepath.Dir(filepath.Dir(private))) + "\n" + tc.stanza
			if err := os.WriteFile(filepath.Join(dir, "rbg.toml"), []byte(file), 0o600); err != nil {
				t.Fatal(err)
			}

			code, out, errOut := rbgWith(t, fakeDial(fake), "push")
			if code != exitOK {
				t.Fatalf("push exit = %d, stderr = %s", code, errOut)
			}
			got := fake.requests()
			if len(got) != 1 {
				t.Fatalf("pushed %d repos, want 1", len(got))
			}
			items := got[0].GetItems()
			if len(items) != 1 {
				t.Fatalf("items = %d, want 1", len(items))
			}
			if items[0].GetBody() != "" {
				t.Errorf("titles-only repo sent a body: %q", items[0].GetBody())
			}
			if !strings.Contains(out, filepath.Dir(filepath.Dir(private))) {
				t.Errorf("output %q names no repo", out)
			}
		})
	}
}

// TestPushNeedsAPortal: without an address there is nowhere to send, and that is
// a usage error rather than a data one.
func TestPushNeedsAPortal(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	if code, _, _ := rbgWith(t, fakeDial(&fakePusher{}), "push", "--root", root); code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
}

// fakeWatcher is the event source a watch test drives by hand.
type fakeWatcher struct {
	events chan string
	ready  chan struct{}
}

func (f *fakeWatcher) Events() <-chan string { return f.events }
func (f *fakeWatcher) Close() error          { return nil }

// fakeWatchFactory hands the test's watcher to the command and signals that the
// initial push and the subscription are done.
func fakeWatchFactory(w *fakeWatcher) watchFactory {
	return func([]watchRoot) (watcher, error) {
		close(w.ready)
		return w, nil
	}
}

// TestPushDryRunDoesNotDial: a dry run builds the snapshot locally, so a
// transport that would fail the test is never called. With no history, the
// change is unknown rather than guessed.
func TestPushDryRunDoesNotDial(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	if code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	noDial := func(_ string, _ portalclient.TokenSource) (pusher, error) {
		t.Error("dry run dialed the portal")
		return nil, errors.New("dialed")
	}
	code, out, errOut := rbgWithDeps(t, deps{dial: noDial, watch: defaultWatch},
		"push", "--dry-run", "--portal", "portal.test:443", "--root", root)
	if code != exitOK {
		t.Fatalf("dry run exit = %d, stderr = %s", code, errOut)
	}
	for _, want := range []string{"REPO", "PROJECT", "ITEMS", "CHANGED", "ralvadeck", "unknown"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

// TestPushDryRunComparesTheLastPush: a real push remembers its fingerprint, so
// the next dry run says no; a new item makes it say yes.
func TestPushDryRunComparesTheLastPush(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	if code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{changed: true}
	if code, _, errOut := rbgWith(t, fakeDial(fake),
		"push", "--portal", "portal.test:443", "--root", root); code != exitOK {
		t.Fatalf("push exit = %d, stderr = %s", code, errOut)
	}
	noDial := func(_ string, _ portalclient.TokenSource) (pusher, error) {
		t.Error("dry run dialed the portal")
		return nil, errors.New("dialed")
	}
	dry := deps{dial: noDial, watch: defaultWatch}
	code, out, errOut := rbgWithDeps(t, dry, "push", "--dry-run", "--portal", "portal.test:443", "--root", root)
	if code != exitOK {
		t.Fatalf("dry run exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(out, "no") || strings.Contains(out, "unknown") {
		t.Errorf("unchanged dry run = %q, want CHANGED no", out)
	}

	if code, _, errOut := rbgRun(t, "add", "Second", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	code, out, errOut = rbgWithDeps(t, dry, "push", "--dry-run", "--portal", "portal.test:443", "--root", root)
	if code != exitOK {
		t.Fatalf("dry run exit = %d, stderr = %s", code, errOut)
	}
	if !strings.Contains(out, "yes") {
		t.Errorf("changed dry run = %q, want CHANGED yes", out)
	}
}

// TestPushDryRunAndWatchConflict: the two flags ask for opposite things, so the
// command refuses instead of silently ignoring one.
func TestPushDryRunAndWatchConflict(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	code, _, _ := rbgWith(t, fakeDial(&fakePusher{}), "push", "--dry-run", "--watch",
		"--portal", "portal.test:443", "--root", root)
	if code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
}

// TestPushWatchRepushesOnChange: the first push happens before the watch, then a
// path under the backlog triggers exactly one more push.
func TestPushWatchRepushesOnChange(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	if code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{changed: true, pushed: make(chan struct{}, 4)}
	events := make(chan string)
	fw := &fakeWatcher{events: events, ready: make(chan struct{})}
	var out, errOut bytes.Buffer
	done := make(chan int, 1)
	go func() {
		done <- runWithDeps(deps{dial: fakeDial(fake), watch: fakeWatchFactory(fw)},
			[]string{"push", "--watch", "--debounce", "0s", "--portal", "portal.test:443", "--root", root},
			&out, &errOut)
	}()
	waitFor(t, fw.ready, "watcher subscription")
	waitFor(t, fake.pushed, "initial push")

	events <- filepath.Join(root, "pending", "changed.md")
	waitFor(t, fake.pushed, "watch push")

	close(events)
	select {
	case code := <-done:
		if code != exitOK {
			t.Fatalf("watch exit = %d, stderr = %s", code, errOut.String())
		}
	case <-time.After(watchWait):
		t.Fatal("watch did not stop when its event channel closed")
	}
	if got := len(fake.requests()); got != 2 {
		t.Errorf("pushed %d snapshots, want 2", got)
	}
	if !strings.Contains(out.String(), "ralvadeck") {
		t.Errorf("watch printed %q, want a row per push", out.String())
	}
}

// TestPushWatchExitCode keeps a watch's first failure on the same exit code as a
// one-shot push, so systemd can act on it.
func TestPushWatchExitCode(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	if code, _, errOut := rbgRun(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{err: status.Error(codes.Unavailable, "down")}
	code, _, _ := rbgWith(t, fakeDial(fake), "push", "--watch",
		"--portal", "portal.test:443", "--root", root)
	if code != exitUnavailable {
		t.Fatalf("exit = %d, want %d", code, exitUnavailable)
	}
}

// watchWait is a ceiling, never an expected duration: the watch itself is driven
// by the channels above.
const watchWait = 5 * time.Second

// waitFor blocks until the channel fires or the ceiling passes.
func waitFor(t *testing.T, ch <-chan struct{}, what string) {
	t.Helper()
	select {
	case <-ch:
	case <-time.After(watchWait):
		t.Fatalf("timed out waiting for %s", what)
	}
}

// TestPushWatchMissingRoot keeps a watch's root error on the same not-found exit
// code as every other command.
func TestPushWatchMissingRoot(t *testing.T) {
	isolateConfig(t)
	missing := filepath.Join(t.TempDir(), "nope")
	code, _, _ := rbgWith(t, fakeDial(&fakePusher{}), "push", "--watch",
		"--portal", "portal.test:443", "--root", missing)
	if code != exitNotFound {
		t.Fatalf("exit = %d, want %d", code, exitNotFound)
	}
}

func TestIdentityTokenSourceRequiresCredentials(t *testing.T) {
	t.Setenv("RBG_IDENTITY_URL", "http://identity.test")
	t.Setenv("RBG_IDENTITY_CLIENT_ID", "")
	t.Setenv("RBG_IDENTITY_CLIENT_ID_FILE", "")
	t.Setenv("RBG_IDENTITY_CLIENT_SECRET", "")
	t.Setenv("RBG_IDENTITY_CLIENT_SECRET_FILE", "")
	_, err := identityTokenSource(&config.Config{IdentityURL: "http://identity.test"})
	if err == nil {
		t.Fatal("missing identity credentials accepted")
	}
}
