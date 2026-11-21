package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.ralva.dev/lib/errkind"
	"go.ralva.dev/lib/mcpserver"

	"go.ralva.dev/autobacklog/backlog"
)

// handlers drive backlog for each tool. Every handler returns its library
// error through backlog.Classify, so the agent sees a corekit kind and not the cause.
type handlers struct {
	root   string
	reader *backlog.Reader
}

func (h *handlers) readTools() []tool {
	return []tool{
		{mcpserver.ToolSpec{
			Name: "list_projects", Title: "List projects", ReadOnly: true, Idempotent: true,
			Description: "The project of this backlog and its sections." + dataNote,
		}, h.listProjects},
		{
			mcpserver.ToolSpec{
				Name:        "list_items",
				Title:       "List items",
				ReadOnly:    true,
				Idempotent:  true,
				Description: "Items of the backlog, filtered by state, priority, section, topic or blocked state, in state order then id." + dataNote,
			},
			h.listItems,
		},
		{mcpserver.ToolSpec{
			Name: "get_item", Title: "Get item", ReadOnly: true, Idempotent: true,
			Description: "One item by reference: an id such as k7f3qz, or project#id for another project." + dataNote,
		}, h.getItem},
		{
			mcpserver.ToolSpec{
				Name:        "check",
				Title:       "Check backlog",
				ReadOnly:    true,
				Idempotent:  true,
				Description: "Validate the backlog. Fails with the first kind of problem found, not the full list." + dataNote,
			},
			h.check,
		},
	}
}

func (h *handlers) writeTools() []tool {
	return []tool{
		{
			mcpserver.ToolSpec{
				Name:        "add_item",
				Title:       "Add item",
				Description: "Create an item in pending with a random id. The section must be declared in project.md." + dataNote,
			},
			h.addItem,
		},
		{mcpserver.ToolSpec{
			Name: "start", Title: "Start item",
			Description: "Move an item from pending to active." + dataNote,
		}, h.transition(backlog.Start)},
		{mcpserver.ToolSpec{
			Name: "done", Title: "Finish item",
			Description: "Move an item from pending or active to done." + dataNote,
		}, h.transition(backlog.Done)},
		{mcpserver.ToolSpec{
			Name: "reopen", Title: "Reopen item",
			Description: "Move a done or archived item back to pending and clear its resolution." + dataNote,
		}, h.transition(backlog.Reopen)},
		{mcpserver.ToolSpec{
			Name: "archive", Title: "Archive item",
			Description: "Move an item from pending, active or done to archive." + dataNote,
		}, h.transition(backlog.Archive)},
		{mcpserver.ToolSpec{
			Name: "drop", Title: "Drop item",
			Description: "Archive an item as dropped (resolution: dropped)." + dataNote,
		}, h.transition(backlog.Drop)},
		{
			mcpserver.ToolSpec{
				Name:        "set",
				Title:       "Set item fields",
				Idempotent:  true,
				Description: "Change priority, section, topics, blockers or related items. Only the fields given change; the body and the state do not." + dataNote,
			},
			h.set,
		},
	}
}

// listProjectsOutput is what the tool returns. structuredContent has to be an
// object, so the list travels under a key.
type listProjectsOutput struct {
	Projects []backlog.Project `json:"projects"`
}

func (h *handlers) listProjects(_ context.Context, _ json.RawMessage) (any, error) {
	projects, err := backlog.ListProjects(h.root)
	if err != nil {
		return nil, backlog.Classify(err)
	}
	return listProjectsOutput{Projects: projects}, nil
}

type listItemsArgs struct {
	States     []backlog.State    `json:"states"`
	Priorities []backlog.Priority `json:"priorities"`
	Section    string             `json:"section"`
	Topic      string             `json:"topic"`
	Blocked    *bool              `json:"blocked"`
}

// listItemsOutput is what the tool returns: the same object rule as list_projects.
type listItemsOutput struct {
	Items []backlog.Item `json:"items"`
}

func (h *handlers) listItems(ctx context.Context, raw json.RawMessage) (any, error) {
	var a listItemsArgs
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	items, err := h.reader.List(ctx, h.root, backlog.Filter{
		States:     a.States,
		Priorities: a.Priorities,
		Section:    a.Section,
		Topic:      a.Topic,
		Blocked:    a.Blocked,
	})
	if err != nil {
		return nil, backlog.Classify(err)
	}
	out := make([]backlog.Item, 0, len(items))
	for i := range items {
		out = append(out, outputItem(items[i]))
	}
	return listItemsOutput{Items: out}, nil
}

type refArgs struct {
	Ref string `json:"ref"`
}

func (h *handlers) getItem(ctx context.Context, raw json.RawMessage) (any, error) {
	ref, err := refFrom(raw)
	if err != nil {
		return nil, err
	}
	it, err := h.reader.Get(ctx, h.root, ref)
	if err != nil {
		return nil, backlog.Classify(err)
	}
	return outputItem(it), nil
}

// checkOutput is the record the check tool returns.
type checkOutput struct {
	OK   bool   `json:"ok"`
	Root string `json:"root"`
}

func (h *handlers) check(_ context.Context, _ json.RawMessage) (any, error) {
	if err := backlog.Check(h.root); err != nil {
		return nil, backlog.Classify(err)
	}
	return checkOutput{OK: true, Root: h.root}, nil
}

type addItemArgs struct {
	Title     string   `json:"title"`
	Priority  string   `json:"priority"`
	Section   string   `json:"section"`
	Topics    []string `json:"topics"`
	BlockedBy []string `json:"blocked_by"`
	Related   []string `json:"related"`
	Body      string   `json:"body"`
}

func (h *handlers) addItem(_ context.Context, raw json.RawMessage) (any, error) {
	var a addItemArgs
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	priority := backlog.Priority(a.Priority)
	if priority == "" {
		priority = backlog.P2
	}
	it, err := backlog.Add(h.root, backlog.Draft{
		Title:     a.Title,
		Priority:  priority,
		Section:   a.Section,
		Body:      a.Body,
		Topics:    a.Topics,
		BlockedBy: a.BlockedBy,
		Related:   a.Related,
	})
	if err != nil {
		return nil, backlog.Classify(err)
	}
	return outputItem(it), nil
}

// transition builds the handler of a tool that moves one item between states.
func (h *handlers) transition(op func(string, backlog.Ref) (backlog.Item, error)) mcpserver.Handler {
	return func(_ context.Context, raw json.RawMessage) (any, error) {
		ref, err := refFrom(raw)
		if err != nil {
			return nil, err
		}
		it, err := op(h.root, ref)
		if err != nil {
			return nil, backlog.Classify(err)
		}
		return outputItem(it), nil
	}
}

// setArgs uses pointers so an absent field means "no change", and an empty list
// means "clear the field".
type setArgs struct {
	Ref       string    `json:"ref"`
	Priority  *string   `json:"priority"`
	Section   *string   `json:"section"`
	Topics    *[]string `json:"topics"`
	BlockedBy *[]string `json:"blocked_by"`
	Related   *[]string `json:"related"`
}

func (h *handlers) set(_ context.Context, raw json.RawMessage) (any, error) {
	var a setArgs
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	ref, err := parseRef(a.Ref)
	if err != nil {
		return nil, err
	}
	var patch backlog.Patch
	if a.Priority != nil {
		p := backlog.Priority(*a.Priority)
		patch.Priority = &p
	}
	patch.Section = a.Section
	patch.Topics = a.Topics
	patch.BlockedBy = a.BlockedBy
	patch.Related = a.Related
	//nolint:contextcheck // writes are short and run under the lock; only a listing is cancelable
	it, err := backlog.Set(h.root, ref, patch)
	if err != nil {
		return nil, backlog.Classify(err)
	}
	return outputItem(it), nil
}

// refFrom decodes the ref argument of a tool and parses it.
func refFrom(raw json.RawMessage) (backlog.Ref, error) {
	var a refArgs
	if err := decode(raw, &a); err != nil {
		return backlog.Ref{}, err
	}
	return parseRef(a.Ref)
}

// parseRef accepts "<id>" or "<project>#<id>". A malformed reference is an
// input error, reported with its pointer so the agent can fix the argument.
func parseRef(s string) (backlog.Ref, error) {
	project, id, qualified := strings.Cut(s, "#")
	if !qualified {
		if s == "" {
			return backlog.Ref{}, invalid("/ref", "an item reference is required")
		}
		return backlog.Ref{ID: s}, nil
	}
	if project == "" || id == "" {
		return backlog.Ref{}, invalid("/ref", fmt.Sprintf("reference %q must be <project>#<id>", s))
	}
	return backlog.Ref{Project: project, ID: id}, nil
}

// decode unmarshals the arguments. The schema has already validated them, so a
// failure here is an input error on the whole argument object.
func decode(raw json.RawMessage, v any) error {
	if err := json.Unmarshal(raw, v); err != nil {
		return invalid("", fmt.Sprintf("arguments do not match the tool schema: %v", err))
	}
	return nil
}

// invalid returns a corekit KindInvalid error that names the offending argument.
func invalid(pointer, message string) error {
	//nolint:wrapcheck // errkind.Invalid builds the typed error here; there is no cause to wrap
	return errkind.Invalid([]errkind.Issue{{
		Pointer:  pointer,
		Code:     "invalid",
		Message:  message,
		Severity: errkind.SeverityError,
	}})
}

// outputItem gives every list field a non-nil value, so the output matches its schema
// (an array, never null).
func outputItem(it backlog.Item) backlog.Item {
	if it.Topics == nil {
		it.Topics = []string{}
	}
	if it.BlockedBy == nil {
		it.BlockedBy = []string{}
	}
	if it.Related == nil {
		it.Related = []string{}
	}
	return it
}
