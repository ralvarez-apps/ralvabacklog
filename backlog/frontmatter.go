package backlog

import (
	"errors"
	"fmt"
	"io"
	"slices"
	"strings"

	backlogschema "go.ralva.dev/ralvabacklog/contracts/gen/go/backlog"

	"go.yaml.in/yaml/v3"
)

const (
	fence             = "---"
	resolutionDropped = "dropped"
)

// itemFrontmatter is the frontmatter of an item . Decoding is strict,
// so keys outside this struct (status, dates, ...) are errors.
type itemFrontmatter struct {
	Title      string   `yaml:"title"`
	Priority   Priority `yaml:"priority"`
	Section    string   `yaml:"section"`
	Topics     []string `yaml:"topics,omitempty"`
	BlockedBy  []string `yaml:"blocked_by,omitempty"`
	Related    []string `yaml:"related,omitempty"`
	Resolution string   `yaml:"resolution,omitempty"`
}

// projectFrontmatter is the frontmatter of docs/backlog/project.md .
type projectFrontmatter struct {
	Slug     string   `yaml:"slug"`
	Name     string   `yaml:"name"`
	Sections []string `yaml:"sections"`
}

// decodeProject reads project.md through the generated contract model, then
// converts to the library's local frontmatter type.
func decodeProject(src string) (projectFrontmatter, error) {
	var generated backlogschema.Project
	if err := decodeStrict(src, &generated); err != nil {
		return projectFrontmatter{}, err
	}
	return projectFrontmatter{
		Slug: generated.Slug, Name: generated.Name, Sections: generated.Sections,
	}, nil
}

// splitFrontmatter separates a document into its YAML frontmatter and its body.
// The frontmatter must open with a "---" line and close with a "---" line.
func splitFrontmatter(doc string) (frontmatter, body string, err error) {
	rest, ok := strings.CutPrefix(doc, fence+"\n")
	if !ok {
		return "", "", errors.New("missing opening ---")
	}
	if strings.HasPrefix(rest, fence+"\n") {
		return "", rest[len(fence)+1:], nil
	}
	if i := strings.Index(rest, "\n"+fence+"\n"); i >= 0 {
		return rest[:i+1], rest[i+len(fence)+2:], nil
	}
	if strings.HasSuffix(rest, "\n"+fence) {
		return rest[:len(rest)-len(fence)], "", nil
	}
	return "", "", errors.New("missing closing ---")
}

// decodeStrict decodes YAML into v and rejects keys that v does not declare.
// An empty document decodes to the zero value.
func decodeStrict(src string, v any) error {
	dec := yaml.NewDecoder(strings.NewReader(src))
	dec.KnownFields(true)
	if err := dec.Decode(v); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	return nil
}

// decodeItem parses the frontmatter of an item.
func decodeItem(src string) (itemFrontmatter, error) {
	var fm itemFrontmatter
	err := decodeStrict(src, &fm)
	return fm, err
}

// renderItem writes an item document: frontmatter, then the body verbatim.
func renderItem(fm itemFrontmatter, body string) (string, error) {
	out, err := yaml.Marshal(fm)
	if err != nil {
		return "", err
	}
	return fence + "\n" + string(out) + fence + "\n" + body, nil
}

// toItem builds an Item from its frontmatter. Derived fields are left unset.
func (fm itemFrontmatter) toItem(id, project string, state State, rel, body string) Item {
	return Item{
		ID:         id,
		Project:    project,
		Title:      fm.Title,
		Priority:   fm.Priority,
		Section:    fm.Section,
		Resolution: fm.Resolution,
		Path:       rel,
		Topics:     fm.Topics,
		BlockedBy:  fm.BlockedBy,
		Related:    fm.Related,
		Body:       body,
		State:      state,
	}
}

// ValidatePriority reports whether p is a valid item priority (p0, p1, p2 or p3).
func ValidatePriority(p Priority) error {
	if !validPriority(p) {
		return fmt.Errorf("priority %q must be p0, p1, p2 or p3", p)
	}
	return nil
}

// validate checks the rules that need no other file.
func (fm itemFrontmatter) validate() error {
	if strings.TrimSpace(fm.Title) == "" {
		return errors.New("title is required")
	}
	if err := ValidatePriority(fm.Priority); err != nil {
		return err
	}
	if strings.TrimSpace(fm.Section) == "" {
		return errors.New("section is required")
	}
	for _, ref := range fm.BlockedBy {
		if !validRef(ref) {
			return fmt.Errorf("blocked_by %q is neither an id nor project#id", ref)
		}
	}
	for _, ref := range fm.Related {
		if !projectRefPattern.MatchString(ref) {
			return fmt.Errorf("related %q must be project#id", ref)
		}
	}
	if fm.Resolution != "" && fm.Resolution != resolutionDropped {
		return fmt.Errorf("resolution %q must be empty or %q", fm.Resolution, resolutionDropped)
	}
	return nil
}

// validate checks project.md on its own.
func (pf projectFrontmatter) validate() error {
	if !slugPattern.MatchString(pf.Slug) {
		return fmt.Errorf("slug %q must be lowercase kebab-case", pf.Slug)
	}
	if strings.TrimSpace(pf.Name) == "" {
		return errors.New("name is required")
	}
	if len(pf.Sections) == 0 {
		return errors.New("sections must not be empty")
	}
	seen := make(map[string]bool, len(pf.Sections))
	for _, s := range pf.Sections {
		if strings.TrimSpace(s) == "" {
			return errors.New("sections must not contain empty names")
		}
		if seen[s] {
			return fmt.Errorf("duplicate section %q", s)
		}
		seen[s] = true
	}
	return nil
}

func validPriority(p Priority) bool {
	return slices.Contains([]Priority{P0, P1, P2, P3}, p)
}
