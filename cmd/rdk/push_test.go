package main

import (
	"context"
	"strings"
	"testing"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// fakePusher answers like a portal and records what it was asked to store.
type fakePusher struct {
	got     *backlogv1.PushSnapshotRequest
	changed bool
}

func (f *fakePusher) Push(
	_ context.Context,
	req *backlogv1.PushSnapshotRequest,
) (*backlogv1.PushSnapshotResponse, error) {
	f.got = req
	return &backlogv1.PushSnapshotResponse{Project: &backlogv1.Project{
		Slug: req.GetProject().GetSlug(),
		Name: req.GetProject().GetName(),
	}, Changed: f.changed}, nil
}

func (f *fakePusher) Close() error { return nil }

// TestPushSendsTheSnapshot runs the command against a fake transport: the
// backlog root becomes one snapshot request, and the row reports the project,
// the item count and the portal's answer.
func TestPushSendsTheSnapshot(t *testing.T) {
	root := newRoot(t)
	if code, _, errOut := rdk(t, "add", "First", "--section", "api", "--root", root); code != exitOK {
		t.Fatalf("add exit = %d, %s", code, errOut)
	}
	fake := &fakePusher{changed: true}
	original := dialPortal
	dialPortal = func(_, _ string) (pusher, error) { return fake, nil }
	t.Cleanup(func() { dialPortal = original })

	code, out, errOut := rdk(t, "push", "--portal", "portal.test:443", "--root", root)
	if code != exitOK {
		t.Fatalf("push exit = %d, stderr = %s", code, errOut)
	}
	if len(fake.got.GetItems()) != 1 {
		t.Fatalf("pushed %d items, want 1", len(fake.got.GetItems()))
	}
	if fake.got.GetProject().GetSlug() == "" {
		t.Error("snapshot carries no project slug")
	}
	for _, want := range []string{"PROJECT", "ITEMS", "CHANGED", "yes"} {
		if !strings.Contains(out, want) {
			t.Errorf("output %q does not contain %q", out, want)
		}
	}
}

// TestPushNeedsAPortal: without an address there is nowhere to send, and that is
// a usage error rather than a data one.
func TestPushNeedsAPortal(t *testing.T) {
	t.Setenv(portalEnv, "")
	root := newRoot(t)
	if code, _, _ := rdk(t, "push", "--root", root); code != exitUsage {
		t.Fatalf("exit = %d, want %d", code, exitUsage)
	}
}
