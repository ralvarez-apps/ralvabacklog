package portal

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"google.golang.org/protobuf/proto"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// Fingerprint returns a stable digest of what a push stores. Field order is
// deterministic, so the same estate always has the same fingerprint; rbg keeps
// the last one per project and --dry-run compares against it without dialing.
func Fingerprint(req *backlogv1.PushSnapshotRequest) (string, error) {
	raw, err := proto.MarshalOptions{Deterministic: true}.Marshal(req)
	if err != nil {
		return "", fmt.Errorf("portal: fingerprint: %w", err)
	}
	sum := sha256.Sum256(raw)
	return hex.EncodeToString(sum[:]), nil
}
