// Package portal builds the snapshot of one project that rdk sends to a
// ralvadocket portal, and carries it over gRPC with the portal's generated
// client. It holds the one place where the file model of backlog meets the wire
// model of the portal.
package portal

import (
	"fmt"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/autobacklog/backlog"
)

// NewItem maps a backlog item to the portal's Item. It is the only place the
// file model and the wire model meet: a field the file has and the wire does not
// is dropped here, and the wire cannot grow a field the file does not fill.
//
// The enums are checked rather than defaulted: an unknown priority or state
// would reach the portal as STATE_UNSPECIFIED and be rejected there, which is a
// worse error than the one this returns.
//
// Visibility decides whether the body travels. A titles-only project sends an
// empty body, not a redacted one: there is nothing to leak if it never leaves.
func NewItem(it backlog.Item, v Visibility) (*backlogv1.Item, error) {
	priority, err := priorityOf(it.Priority)
	if err != nil {
		return nil, fmt.Errorf("item %s: %w", it.ID, err)
	}
	state, err := stateOf(it.State)
	if err != nil {
		return nil, fmt.Errorf("item %s: %w", it.ID, err)
	}
	return &backlogv1.Item{
		Id:         it.ID,
		Project:    it.Project,
		Title:      it.Title,
		Priority:   priority,
		Section:    it.Section,
		State:      state,
		Resolution: it.Resolution,
		Path:       it.Path,
		Topics:     list(it.Topics),
		BlockedBy:  list(it.BlockedBy),
		Related:    list(it.Related),
		Body:       body(it.Body, v.orDefault()),
		Blocked:    it.Blocked,
		CreatedAt:  moment(it.CreatedAt),
		DoneAt:     moment(it.DoneAt),
	}, nil
}

// priorityOf maps the file model's priority to the wire enum.
func priorityOf(p backlog.Priority) (backlogv1.Priority, error) {
	switch p {
	case backlog.P0:
		return backlogv1.Priority_PRIORITY_P0, nil
	case backlog.P1:
		return backlogv1.Priority_PRIORITY_P1, nil
	case backlog.P2:
		return backlogv1.Priority_PRIORITY_P2, nil
	case backlog.P3:
		return backlogv1.Priority_PRIORITY_P3, nil
	default:
		return backlogv1.Priority_PRIORITY_UNSPECIFIED, fmt.Errorf("unknown priority %q", p)
	}
}

// stateOf maps the folder the item lives in to the wire enum.
func stateOf(s backlog.State) (backlogv1.State, error) {
	switch s {
	case backlog.StatePending:
		return backlogv1.State_STATE_PENDING, nil
	case backlog.StateActive:
		return backlogv1.State_STATE_ACTIVE, nil
	case backlog.StateDone:
		return backlogv1.State_STATE_DONE, nil
	case backlog.StateArchive:
		return backlogv1.State_STATE_ARCHIVE, nil
	default:
		return backlogv1.State_STATE_UNSPECIFIED, fmt.Errorf("unknown state %q", s)
	}
}

// body returns the body only when the project may send it.
func body(text string, v Visibility) string {
	if v == VisibilityTitlesOnly {
		return ""
	}
	return text
}

// list copies a list for the wire. A copy keeps the item independent of the
// caller's slice; an empty list stays empty on the wire.
func list(in []string) []string {
	if len(in) == 0 {
		return nil
	}
	return append([]string(nil), in...)
}

// moment turns a zero time into the unset timestamp the contract allows for an
// item no commit has seen yet, and normalizes a real one to UTC.
func moment(t time.Time) *timestamppb.Timestamp {
	if t.IsZero() {
		return nil
	}
	return timestamppb.New(t.UTC())
}
