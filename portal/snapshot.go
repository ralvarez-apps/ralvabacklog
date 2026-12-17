package portal

import (
	"context"
	"fmt"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/ralvabacklog/backlog"
	"go.ralva.dev/ralvabacklog/gitdates"
)

// Snapshot reads the project under root and every item in it, and returns the
// request that replaces the portal's copy of that project.
//
// It is the whole estate, not a delta: the portal swaps what it has for what the
// request carries, so an item left out here disappears there. An item whose
// folder the wire does not name fails the build of the snapshot instead of
// reaching the portal as unspecified.
func Snapshot(ctx context.Context, root string, v Visibility) (*backlogv1.PushSnapshotRequest, error) {
	projects, err := backlog.ListProjects(root)
	if err != nil {
		return nil, err
	}
	if len(projects) != 1 {
		return nil, fmt.Errorf("portal: expected one project in %s, found %d", root, len(projects))
	}
	proj := projects[0]
	items, err := backlog.List(ctx, root, backlog.Filter{})
	if err != nil {
		return nil, err
	}
	wire := make([]*backlogv1.Item, 0, len(items))
	for i := range items {
		one, err := NewItem(items[i], v)
		if err != nil {
			return nil, err
		}
		wire = append(wire, one)
	}
	head, err := gitdates.Head(root)
	if err != nil {
		return nil, fmt.Errorf("portal: head commit: %w", err)
	}
	return &backlogv1.PushSnapshotRequest{
		Project: &backlogv1.SnapshotProject{
			Slug:     proj.Slug,
			Name:     proj.Name,
			Sections: list(proj.Sections),
		},
		Source:     backlogv1.Source_SOURCE_MIRROR,
		HeadCommit: head,
		Items:      wire,
	}, nil
}
