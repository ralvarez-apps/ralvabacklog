package portal

import (
	"strings"
	"testing"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// TestFingerprint checks the two properties --dry-run relies on: the same estate
// hashes the same, and a changed body hashes differently.
func TestFingerprint(t *testing.T) {
	t.Parallel()
	req := func(body string) *backlogv1.PushSnapshotRequest {
		return &backlogv1.PushSnapshotRequest{
			Project:    &backlogv1.SnapshotProject{Slug: "api", Name: "API"},
			HeadCommit: "abc123",
			Items: []*backlogv1.Item{
				{Id: "k7f3qz", Title: "One", Body: body},
			},
		}
	}

	first, err := Fingerprint(req("body"))
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	second, err := Fingerprint(req("body"))
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	if first != second {
		t.Errorf("same estate hashed %q then %q", first, second)
	}
	if len(first) != 64 || strings.Trim(first, "0123456789abcdef") != "" {
		t.Errorf("fingerprint %q is not a hex sha256", first)
	}

	changed, err := Fingerprint(req("other"))
	if err != nil {
		t.Fatalf("Fingerprint: %v", err)
	}
	if changed == first {
		t.Error("a changed body kept the same fingerprint")
	}
}
