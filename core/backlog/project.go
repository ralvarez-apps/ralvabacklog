package backlog

// Project is the identity of a repo with a backlog (docs/backlog/project.md).
type Project struct {
	Slug     string   `json:"slug"`
	Name     string   `json:"name"`
	Sections []string `json:"sections"`
}
