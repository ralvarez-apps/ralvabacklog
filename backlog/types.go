package backlog

import "time"

// Priority is the priority of an item. P0 is the highest.
type Priority string

const (
	P0 Priority = "p0"
	P1 Priority = "p1"
	P2 Priority = "p2"
	P3 Priority = "p3"
)

// State is the state of an item. The folder defines it, never the frontmatter.
type State string

const (
	StatePending State = "pending"
	StateActive  State = "active"
	StateDone    State = "done"
	StateArchive State = "archive"
)

// Project is the identity of a repo with a backlog (docs/backlog/project.md).
type Project struct {
	Slug     string   `json:"slug"`
	Name     string   `json:"name"`
	Sections []string `json:"sections"`
}

// Item is a <id>-<slug>.md file. Derived fields are computed, not stored.
type Item struct {
	ID         string   `json:"id"`
	Project    string   `json:"project"`
	Title      string   `json:"title"`
	Priority   Priority `json:"priority"`
	Section    string   `json:"section"`
	Resolution string   `json:"resolution"`
	Path       string   `json:"path"`
	Topics     []string `json:"topics"`
	BlockedBy  []string `json:"blocked_by"`
	Related    []string `json:"related"`
	Body       string   `json:"body"`

	// Derived. CreatedAt and DoneAt are zero if the file is not committed.
	State     State     `json:"state"`
	Blocked   bool      `json:"blocked"`
	CreatedAt time.Time `json:"created_at"`
	DoneAt    time.Time `json:"done_at"`
}

// Ref identifies an item: "k7f3qz" within the current project, or "ralvadeck#m4x9pa" globally.
type Ref struct {
	Project string
	ID      string
}

// Filter narrows ListItems. Empty fields do not filter.
type Filter struct {
	States     []State
	Priorities []Priority
	Section    string
	Topic      string
	Blocked    *bool
}

// Draft holds the data to create an item with Add: an item that is not on disk
// yet.
type Draft struct {
	Title     string
	Priority  Priority
	Section   string
	Body      string
	Topics    []string
	BlockedBy []string
	Related   []string
}

// Patch changes frontmatter fields without moving the file. nil means no change.
type Patch struct {
	Priority  *Priority
	Section   *string
	Topics    *[]string
	BlockedBy *[]string
	Related   *[]string
}
