package portal

import (
	"context"
	"net"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// fakeGest is the ingest service the transport test talks to. It records what
// arrived and answers with the idempotency rule the portal implements: changed
// is true only when the payload differs from the last one.
type fakeIngest struct {
	backlogv1.UnimplementedBacklogIngestServiceServer
	last    *backlogv1.PushSnapshotRequest
	tokens  []string
	changed int
}

func (f *fakeIngest) PushSnapshot(
	ctx context.Context,
	req *backlogv1.PushSnapshotRequest,
) (*backlogv1.PushSnapshotResponse, error) {
	if md, ok := metadata.FromIncomingContext(ctx); ok {
		f.tokens = append(f.tokens, md.Get("authorization")...)
	}
	changed := f.last == nil || !equalSnapshot(f.last, req)
	f.last = req
	if changed {
		f.changed++
	}
	return &backlogv1.PushSnapshotResponse{Project: &backlogv1.Project{
		Slug: req.GetProject().GetSlug(),
		Name: req.GetProject().GetName(),
	}, Changed: changed}, nil
}

// equalSnapshot compares the two requests the way the portal decides
// idempotency: the same items in the same order are the same snapshot.
func equalSnapshot(a, b *backlogv1.PushSnapshotRequest) bool {
	if a.GetHeadCommit() != b.GetHeadCommit() || len(a.GetItems()) != len(b.GetItems()) {
		return false
	}
	for i := range a.GetItems() {
		if a.GetItems()[i].String() != b.GetItems()[i].String() {
			return false
		}
	}
	return true
}

// TestPushSendsTheSnapshotAndTheToken drives Client through a real gRPC server
// over a bufconn: the request arrives whole, the service token rides in
// metadata, and the second push of the same estate reports no change.
func TestPushSendsTheSnapshotAndTheToken(t *testing.T) {
	t.Parallel()
	fake := &fakeIngest{}
	srv := grpc.NewServer()
	backlogv1.RegisterBacklogIngestServiceServer(srv, fake)
	var lc net.ListenConfig
	lis, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = srv.Serve(lis) }()
	t.Cleanup(srv.Stop)

	client, err := Dial(lis.Addr().String(), Options{Token: "service-token"})
	if err != nil {
		t.Fatalf("Dial: %v", err)
	}
	t.Cleanup(func() { _ = client.Close() })

	req := &backlogv1.PushSnapshotRequest{
		Project:    &backlogv1.SnapshotProject{Slug: "ralvadeck", Name: "Ralvadeck", Sections: []string{"api"}},
		Source:     backlogv1.Source_SOURCE_MIRROR,
		HeadCommit: "abc123",
		Items:      []*backlogv1.Item{{Id: "aaaaaa", Project: "ralvadeck", Title: "x"}},
	}
	first, err := client.Push(t.Context(), req)
	if err != nil {
		t.Fatalf("Push: %v", err)
	}
	if !first.GetChanged() {
		t.Error("first push reported no change")
	}
	second, err := client.Push(t.Context(), req)
	if err != nil {
		t.Fatalf("second Push: %v", err)
	}
	if second.GetChanged() {
		t.Error("second push of the same estate reported a change")
	}
	if len(fake.tokens) != 2 || fake.tokens[0] != "Bearer service-token" {
		t.Errorf("tokens = %v, want the bearer header twice", fake.tokens)
	}
	if got := fake.last.GetItems(); len(got) != 1 || got[0].GetId() != "aaaaaa" {
		t.Errorf("items arrived as %v", got)
	}
}
