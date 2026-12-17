package portal

import (
	"context"
	"fmt"

	"google.golang.org/grpc"

	portalclient "go.ralva.dev/ralvadocket/client"
	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"
)

// Client is the transport to a portal: it dials once and sends snapshots. The
// model and the mapping in item.go and snapshot.go stay free of it, so moving
// the conversation to another protocol touches this file only.
type Client struct {
	conn   *grpc.ClientConn
	ingest backlogv1.BacklogIngestServiceClient
}

// Options configures Dial. The dial options are appended after the ones the
// portal's client needs, so a caller can add TLS, a dialer or its own
// interceptors.
type Options struct {
	// Token is the static service token. Empty sends no credentials.
	// Mutually exclusive with TokenSource.
	Token string
	// TokenSource mints or refreshes the identity bearer token per call.
	// Mutually exclusive with Token.
	TokenSource portalclient.TokenSource
	// DialOptions are extra gRPC dial options.
	DialOptions []grpc.DialOption
}

// Dial opens a connection to the portal at target.
func Dial(target string, opts Options) (*Client, error) {
	conn, err := portalclient.Dial(target, portalclient.Options{
		Token:       opts.Token,
		TokenSource: opts.TokenSource,
		DialOptions: opts.DialOptions,
	})
	if err != nil {
		return nil, fmt.Errorf("portal: dial %s: %w", target, err)
	}
	return &Client{
		conn:   conn,
		ingest: backlogv1.NewBacklogIngestServiceClient(conn),
	}, nil
}

// Push replaces the portal's snapshot of one project and reports whether the
// stored copy changed. A second push of the same estate reports false.
func (c *Client) Push(
	ctx context.Context,
	req *backlogv1.PushSnapshotRequest,
) (*backlogv1.PushSnapshotResponse, error) {
	resp, err := c.ingest.PushSnapshot(ctx, req)
	if err != nil {
		return nil, fmt.Errorf("portal: push snapshot: %w", err)
	}
	return resp, nil
}

// Close closes the connection.
func (c *Client) Close() error {
	if err := c.conn.Close(); err != nil {
		return fmt.Errorf("portal: close: %w", err)
	}
	return nil
}
