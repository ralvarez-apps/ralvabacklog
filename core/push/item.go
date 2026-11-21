// Package push builds the snapshot of one project that rdk sends to a
// ralvadocket portal. It holds the wire model of the portal's API and the one
// place where that model meets the file model of core/backlog.
package push

import (
	"slices"
	"time"

	"go.ralva.dev/autobacklog/core/backlog"
)

// Item is the portal's view of a backlog item: the Item schema of ralvadocket's
// OpenAPI contract (contracts/openapi/openapi.yaml). It differs from
// backlog.Item only where the wire does: every list is an array in JSON, never
// null, and a date git does not have yet is null.
//
// This copy stands in until ralvadocket publishes its generated client. When it
// does, delete the type and map to the client's Item instead; ItemFromBacklog
// stays the only code that knows both models.
type Item struct {
	ID         string     `json:"id"`
	Project    string     `json:"project"`
	Title      string     `json:"title"`
	Priority   string     `json:"priority"`
	Section    string     `json:"section"`
	State      string     `json:"state"`
	Resolution string     `json:"resolution"`
	Path       string     `json:"path"`
	Topics     []string   `json:"topics"`
	BlockedBy  []string   `json:"blocked_by"`
	Related    []string   `json:"related"`
	Body       string     `json:"body"`
	Blocked    bool       `json:"blocked"`
	CreatedAt  *time.Time `json:"created_at"`
	DoneAt     *time.Time `json:"done_at"`
}

// ItemFromBacklog maps a backlog item to the portal's Item. It is the only
// place the file model and the wire model meet: a field the file has and the
// wire does not is dropped here, and the wire cannot grow a field the file does
// not fill.
func ItemFromBacklog(it backlog.Item) Item {
	return Item{
		ID:         it.ID,
		Project:    it.Project,
		Title:      it.Title,
		Priority:   string(it.Priority),
		Section:    it.Section,
		State:      string(it.State),
		Resolution: it.Resolution,
		Path:       it.Path,
		Topics:     list(it.Topics),
		BlockedBy:  list(it.BlockedBy),
		Related:    list(it.Related),
		Body:       it.Body,
		Blocked:    it.Blocked,
		CreatedAt:  moment(it.CreatedAt),
		DoneAt:     moment(it.DoneAt),
	}
}

// list copies a list for the wire and turns nil into the empty array the
// contract requires. The copy keeps the item independent of the caller's slice.
func list(in []string) []string {
	if len(in) == 0 {
		return []string{}
	}
	return slices.Clone(in)
}

// moment turns a zero time into the null the contract allows for an item no
// commit has seen yet, and normalizes a real one to UTC.
func moment(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	utc := t.UTC()
	return &utc
}
