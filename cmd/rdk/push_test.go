package main

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// fakePusher answers like a portal and records what it was asked to store.
type fakePusher struct {
	got     []*backlogv1.PushSnapshotRequest
	changed bool
}

func (f *fakePusher) Push(
	_ context.Context,
	req *backlogv1.PushSnapshotRequest,
) (*backlogv1.PushSnapshotResponse, error) {
	f.got = append(f.got, req)
	return &backlogv1.PushSnapshotResponse{Project: &backlogv1.Project{
		Slug: req.GetProject().GetSlug(),
		Name: req.GetProject().GetName(),
	}, Changed: f.changed}, nil
}

func (f *fakePusher) Close() error { return nil }

// fakeDial is the transport a test injects.
func fakeDial(f *fakePusher) dialer {
	return func(_, _ string) (pusher, error) { return f, nil }
}

// isolateConfig keeps the test off the user's rdk.toml.
func isolateConfig(t *testing.T) {
	t.Helper()
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("CONFIG_FILE_rdk", "")
	t.Setenv("RDK_PORTAL", "")
}

// rdkWith runs the CLI with a test transport.
func rdkWith(t *testing.T, dial dialer, args ...string) (code int, stdout, stderr string) {
	t.Helper()
	var out, errOut bytes.Buffer
	code = runWith(dial, args, &out, &errOut)
	return code, out.String(), errOut.String()
}

// TestPushSendsTheSnapshot runs the command against a fake transport: the
// backlog root becomes one snapshot request, and the row reports the project,
// the item count and the portal's answer.
func TestPushSendsTheSnapshot(t *testing.T) {
	root := newRoot(t)
	if code, _, errOut := rdk(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{changed: true}
	isolateConfig(t)

	code, out, errOut := rdkWith(t, fakeDial(fake), "push", "--portal", "portal.test:443", "--root", root)
	if code != exitOK {
		t.Fatalf("push exit = %d, stderr = %s", code, errOut)
	}
	if len(fake.got) != 1 || len(fake.got[0].GetItems()) != 1 {
		t.Fatalf("pushed %d requests, want one with one item", len(fake.got))
	}
	if fake.got[0].GetProject().GetSlug() == "" {
		t.Error("snapshot carries no project slug")
	}
	for _, want := range []string{"REPO", "PROJECT", "ITEMS", "CHANGED", "yes"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

// TestPushReadsTheRegistry: with no --root, every repo in rdk.toml is pushed, and
// a titles-only repo sends no body.
func TestPushReadsTheRegistry(t *testing.T) {
	private := newRoot(t)
	if code, _, errOut := rdk(t, "add", "Private work", "--section", "api", "--root", private); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{changed: true}
	isolateConfig(t)
	// isolateConfig set XDG_CONFIG_HOME; write the file where the loader looks.
	dir := filepath.Join(os.Getenv("XDG_CONFIG_HOME"), "rdk")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	file := "portal = \"portal.test:443\"\n\n" +
		"[[repos]]\npath = " + strconv.Quote(filepath.Dir(filepath.Dir(private))) + "\nvisibility = \"titles-only\"\n"
	if err := os.WriteFile(filepath.Join(dir, "rdk.toml"), []byte(file), 0o600); err != nil {
		t.Fatal(err)
	}

	code, out, errOut := rdkWith(t, fakeDial(fake), "push")
	if code != exitOK {
		t.Fatalf("push exit = %d, stderr = %s", code, errOut)
	}
	if len(fake.got) != 1 {
		t.Fatalf("pushed %d repos, want 1", len(fake.got))
	}
	items := fake.got[0].GetItems()
	if len(items) != 1 {
		t.Fatalf("items = %d, want 1", len(items))
	}
	if items[0].GetBody() != "" {
		t.Errorf("titles-only repo sent a body: %q", items[0].GetBody())
	}
	if !strings.Contains(out, filepath.Dir(filepath.Dir(private))) {
		t.Errorf("output %q names no repo", out)
	}
}

// TestPushNeedsAPortal: without an address there is nowhere to send, and that is
// a usage error rather than a data one.
func TestPushNeedsAPortal(t *testing.T) {
	isolateConfig(t)
	root := newRoot(t)
	if code, _, _ := rdkWith(t, fakeDial(&fakePusher{}), "push", "--root", root); code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
}
