package mcp

import (
	"strings"
	"testing"
	"time"

	"go.ralva.dev/ralvabacklog/backlog"
	mcpschemas "go.ralva.dev/ralvabacklog/contracts/gen/go/mcp"
)

func TestListOutputItemReusesNormalization(t *testing.T) {
	t.Parallel()
	loc := time.FixedZone("VET", -4*60*60)
	created := time.Date(2026, 12, 20, 8, 30, 0, 0, loc)
	done := time.Date(2026, 12, 21, 9, 0, 0, 0, loc)
	it := backlog.Item{
		ID:         "aaaaaa",
		Project:    "ralvadeck",
		Title:      "Dropped item",
		Priority:   backlog.P1,
		Section:    "api",
		State:      backlog.StateArchive,
		Resolution: "dropped",
		Path:       "archive/aaaaaa-dropped-item.md",
		Body:       "Details.\n",
		Blocked:    true,
		CreatedAt:  created,
		DoneAt:     done,
	}

	withoutBody := listOutputItem(it, false)
	if withoutBody.Body != "" {
		t.Fatalf("expected empty body when includeBody=false, got %q", withoutBody.Body)
	}
	if withoutBody.Topics == nil || withoutBody.BlockedBy == nil || withoutBody.Related == nil {
		t.Fatalf("slices must be non-nil: %+v", withoutBody)
	}
	if withoutBody.Resolution == nil ||
		*withoutBody.Resolution != mcpschemas.ListItemsOutputItemsElemResolutionDropped {
		t.Fatalf("resolution = %v, want dropped", withoutBody.Resolution)
	}
	if withoutBody.CreatedAt == nil || withoutBody.CreatedAt.Location() != time.UTC ||
		!withoutBody.CreatedAt.Equal(created) {
		t.Fatalf("created_at = %v, want UTC %v", withoutBody.CreatedAt, created.UTC())
	}
	if withoutBody.DoneAt == nil || withoutBody.DoneAt.Location() != time.UTC || !withoutBody.DoneAt.Equal(done) {
		t.Fatalf("done_at = %v, want UTC %v", withoutBody.DoneAt, done.UTC())
	}

	withBody := listOutputItem(it, true)
	if withBody.Body != it.Body {
		t.Fatalf("body = %q, want %q", withBody.Body, it.Body)
	}
}

func TestOneOrBatch(t *testing.T) {
	t.Parallel()
	preErr := invalid("", "blocked by hook")
	got, err := oneOrBatch(writeMode[string]{
		items:    []string{"a"},
		preBatch: func() error { return preErr },
		runBatch: func(_ int, _ string) (backlog.Item, error) {
			t.Fatal("runBatch called after preBatch error")
			return backlog.Item{}, nil
		},
		runSingle: func() (backlog.Item, error) {
			t.Fatal("runSingle called for batch")
			return backlog.Item{}, nil
		},
	})
	if err == nil || got != nil {
		t.Fatalf("expected preBatch error, got (%v, %v)", got, err)
	}

	_, err = oneOrBatch(writeMode[string]{
		items:     []string{"a"},
		hasSingle: true,
	})
	if err == nil || !strings.Contains(err.Error(), "not both") {
		t.Fatalf("mixed form err = %v", err)
	}

	_, err = oneOrBatch(writeMode[string]{
		items: []string{},
	})
	if err == nil || !strings.Contains(err.Error(), errItemsEmpty) {
		t.Fatalf("empty batch err = %v", err)
	}

	posted := false
	res, err := oneOrBatch(writeMode[string]{
		items: []string{"a"},
		runBatch: func(_ int, s string) (backlog.Item, error) {
			return backlog.Item{ID: s, Priority: backlog.P2, State: backlog.StatePending}, nil
		},
		postBatch: func(out mcpschemas.ItemBatchOutput) {
			posted = len(out.Results) == 1 && out.Failed == 0
		},
	})
	if err != nil || !posted {
		t.Fatalf("batch err=%v posted=%v", err, posted)
	}
	batchRes, ok := res.(mcpschemas.ItemBatchOutput)
	if !ok || len(batchRes.Results) != 1 || batchRes.Results[0].Item == nil || batchRes.Results[0].Item.ID != "a" {
		t.Fatalf("unexpected batch output: %#v", res)
	}
}
