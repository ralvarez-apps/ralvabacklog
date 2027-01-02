package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"go.ralva.dev/lib/errkind"
	"go.ralva.dev/lib/mcpserver"

	"go.ralva.dev/ralvabacklog/backlog"
	mcpschemas "go.ralva.dev/ralvabacklog/contracts/gen/go/mcp"
	"go.ralva.dev/ralvabacklog/internal/hooks"
)

// handlers drive backlog for each tool. Every handler returns its library
// error through backlog.Classify, so the agent sees a corekit kind and not the cause.
type handlers struct {
	root   string
	reader *backlog.Reader
	hooks  *hooks.Runner
}

func mcpHookChange(it backlog.Item) hooks.Change {
	return hooks.Change{
		ID:    it.ID,
		Title: it.Title,
		After: &hooks.ItemMeta{
			State:      string(it.State),
			Priority:   string(it.Priority),
			Section:    it.Section,
			Resolution: it.Resolution,
			Topics:     it.Topics,
			BlockedBy:  it.BlockedBy,
			Related:    it.Related,
		},
	}
}

func (h *handlers) readTools() []tool {
	return []tool{
		{
			spec: mcpserver.ToolSpec{
				Name: "list_projects", Title: "List projects", ReadOnly: true, Idempotent: true,
				Description: "The project of this backlog and its sections.",
			},
			handler: h.listProjects,
		},
		{
			spec: mcpserver.ToolSpec{
				Name:        "list_items",
				Title:       "List items",
				ReadOnly:    true,
				Idempotent:  true,
				Description: "Items of the backlog, filtered by id, state, priority, section, topic or blocked state, in state order then id.",
			},
			handler: h.listItems,
		},
		{
			spec: mcpserver.ToolSpec{
				Name:        "check",
				Title:       "Check backlog",
				ReadOnly:    true,
				Idempotent:  true,
				Description: "Validate the backlog. Fails with the first kind of problem found, not the full list.",
			},
			handler: h.check,
		},
	}
}

const (
	// itemOutputSchema is the shared output schema of every tool that returns one item.
	itemOutputSchema = "item"
	errItemsEmpty    = "items must contain at least one entry"
	errBackendFailed = "The backend failed to handle this item."
)

func (h *handlers) writeTools() []tool {
	return []tool{
		{
			spec: mcpserver.ToolSpec{
				Name:        "add_item",
				Title:       "Add item",
				Description: "Create items in pending with a random id. The section must be declared in project.md. Pass the single fields for one item, or items for a batch that reports one result per element.",
			},
			handler: h.addItem,
			output:  itemOutputSchema,
		},
		{
			spec: mcpserver.ToolSpec{
				Name:        "transition",
				Title:       "Move item",
				Destructive: true,
				Description: "Move items between states; action picks the move and its allowed source states. Pass ref and action for one item, or items for a batch that reports one result per element.",
			},
			handler: h.transition,
			output:  itemOutputSchema,
		},
		{
			spec: mcpserver.ToolSpec{
				Name:        "set",
				Title:       "Set item fields",
				Idempotent:  true,
				Description: "Change priority, section, topics, blockers or related items. Only the fields given change; the body and the state do not. Pass ref and fields for one item, or items for a batch that reports one result per element.",
			},
			handler: h.set,
			output:  itemOutputSchema,
		},
	}
}

func (h *handlers) listProjects(_ context.Context, _ json.RawMessage) (any, error) {
	projects, err := backlog.ListProjects(h.root)
	if err != nil {
		return nil, backlog.Classify(err)
	}
	out := mcpschemas.ListProjectsOutput{
		Projects: make([]mcpschemas.ListProjectsOutputProjectsElem, 0, len(projects)),
	}
	for _, p := range projects {
		out.Projects = append(out.Projects, mcpschemas.ListProjectsOutputProjectsElem{
			Slug: p.Slug, Name: p.Name, Sections: p.Sections,
		})
	}
	return out, nil
}

func (h *handlers) listItems(ctx context.Context, raw json.RawMessage) (any, error) {
	var a mcpschemas.ListItemsArguments
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	items, err := h.reader.List(ctx, h.root, backlog.Filter{
		IDs:        a.Ids,
		States:     states(a.States),
		Priorities: priorities(a.Priorities),
		Section:    derefString(a.Section),
		Topic:      derefString(a.Topic),
		Blocked:    a.Blocked,
	})
	if err != nil {
		return nil, backlog.Classify(err)
	}
	includeBody := a.IncludeBody != nil && *a.IncludeBody
	out := make([]mcpschemas.ListItemsOutputItemsElem, 0, len(items))
	for i := range items {
		out = append(out, listOutputItem(items[i], includeBody))
	}
	return mcpschemas.ListItemsOutput{Items: out}, nil
}

func (h *handlers) check(_ context.Context, _ json.RawMessage) (any, error) {
	if err := backlog.Check(h.root); err != nil {
		return nil, backlog.Classify(err)
	}
	return mcpschemas.CheckOutput{Ok: true, Root: h.root}, nil
}

func (h *handlers) addItem(ctx context.Context, raw json.RawMessage) (any, error) {
	var a mcpschemas.AddItemArguments
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	return oneOrBatch(writeMode[mcpschemas.AddItemArgumentsItemsElem]{
		items:     a.Items,
		hasSingle: addSingleForm(&a),
		preBatch:  func() error { return h.runPre(ctx, "add") },
		runBatch: func(_ int, in mcpschemas.AddItemArgumentsItemsElem) (backlog.Item, error) {
			return backlog.Add(h.root, addDraft(
				in.Title, in.Section, string(in.Priority), in.Topics, in.BlockedBy, in.Related, derefString(in.Body),
			))
		},
		postBatch: func(res mcpschemas.ItemBatchOutput) { h.postBatch(ctx, "add", res) },
		runSingle: func() (backlog.Item, error) {
			if a.Title == nil || a.Section == nil {
				return backlog.Item{}, invalid("/title", "title and section are required without items")
			}
			if err := h.runPre(ctx, "add"); err != nil {
				return backlog.Item{}, err
			}
			it, err := backlog.Add(
				h.root,
				addDraft(
					*a.Title, *a.Section, string(a.Priority),
					a.Topics, a.BlockedBy, a.Related, derefString(a.Body),
				),
			)
			if err != nil {
				return backlog.Item{}, backlog.Classify(err)
			}
			h.runPost(ctx, "add", it)
			return it, nil
		},
	})
}

// addDraft builds the library draft of one add_item payload, defaulting the
// priority to p2.
func addDraft(title, section, priority string, topics, blockedBy, related []string, body string) backlog.Draft {
	p := backlog.Priority(priority)
	if p == "" {
		p = backlog.P2
	}
	return backlog.Draft{
		Title:     title,
		Priority:  p,
		Section:   section,
		Body:      body,
		Topics:    topics,
		BlockedBy: blockedBy,
		Related:   related,
	}
}

// transitionOps maps the action of the transition tool to its library operation.
var transitionOps = map[mcpschemas.TransitionArgumentsAction]func(string, backlog.Ref) (backlog.Item, error){
	mcpschemas.TransitionArgumentsActionStart:   backlog.Start,
	mcpschemas.TransitionArgumentsActionDone:    backlog.Done,
	mcpschemas.TransitionArgumentsActionReopen:  backlog.Reopen,
	mcpschemas.TransitionArgumentsActionArchive: backlog.Archive,
	mcpschemas.TransitionArgumentsActionDrop:    backlog.Drop,
}

// transition moves one item between states, with the action picking the move.
func (h *handlers) transition(ctx context.Context, raw json.RawMessage) (any, error) {
	var a mcpschemas.TransitionArguments
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	return oneOrBatch(writeMode[mcpschemas.TransitionArgumentsItemsElem]{
		items:     a.Items,
		hasSingle: a.Ref != nil || a.Action != nil,
		runBatch: func(i int, in mcpschemas.TransitionArgumentsItemsElem) (backlog.Item, error) {
			op, ok := transitionOps[mcpschemas.TransitionArgumentsAction(in.Action)]
			if !ok {
				return backlog.Item{}, invalid(
					fmt.Sprintf("/items/%d/action", i),
					fmt.Sprintf("unknown action %q", in.Action),
				)
			}
			ref, err := parseRefAt(in.Ref, fmt.Sprintf("/items/%d/ref", i))
			if err != nil {
				return backlog.Item{}, err
			}
			if err := h.runPre(ctx, string(in.Action), ref.ID); err != nil {
				return backlog.Item{}, err
			}
			return op(h.root, ref)
		},
		postBatch: func(res mcpschemas.ItemBatchOutput) { h.postBatch(ctx, "transition", res) },
		runSingle: func() (backlog.Item, error) {
			if a.Ref == nil || a.Action == nil {
				return backlog.Item{}, invalid("/ref", "ref and action are required without items")
			}
			op, ok := transitionOps[*a.Action]
			if !ok {
				return backlog.Item{}, invalid("/action", fmt.Sprintf("unknown action %q", *a.Action))
			}
			ref, err := parseRef(*a.Ref)
			if err != nil {
				return backlog.Item{}, err
			}
			actionName := string(*a.Action)
			if err := h.runPre(ctx, actionName, ref.ID); err != nil {
				return backlog.Item{}, err
			}
			it, err := op(h.root, ref)
			if err != nil {
				return backlog.Item{}, backlog.Classify(err)
			}
			h.runPost(ctx, actionName, it)
			return it, nil
		},
	})
}

func (h *handlers) set(ctx context.Context, raw json.RawMessage) (any, error) {
	var a mcpschemas.SetArguments
	if err := decode(raw, &a); err != nil {
		return nil, err
	}
	return oneOrBatch(writeMode[mcpschemas.SetArgumentsItemsElem]{
		items:     a.Items,
		hasSingle: setSingleForm(&a),
		preBatch:  func() error { return h.runPre(ctx, "set") },
		//nolint:contextcheck // writes are short and run under the lock; only a listing is cancelable
		runBatch: func(i int, in mcpschemas.SetArgumentsItemsElem) (backlog.Item, error) {
			ref, err := parseRefAt(in.Ref, fmt.Sprintf("/items/%d/ref", i))
			if err != nil {
				return backlog.Item{}, err
			}
			return backlog.Set(h.root, ref, setPatch(in.Priority, in.Section, in.Topics, in.BlockedBy, in.Related))
		},
		postBatch: func(res mcpschemas.ItemBatchOutput) { h.postBatch(ctx, "set", res) },
		runSingle: func() (backlog.Item, error) {
			if a.Ref == nil {
				return backlog.Item{}, invalid("/ref", "ref is required without items")
			}
			ref, err := parseRef(*a.Ref)
			if err != nil {
				return backlog.Item{}, err
			}
			if err := h.runPre(ctx, "set", ref.ID); err != nil {
				return backlog.Item{}, err
			}
			//nolint:contextcheck // writes are short and run under the lock; only a listing is cancelable
			it, err := backlog.Set(h.root, ref, setPatch(a.Priority, a.Section, a.Topics, a.BlockedBy, a.Related))
			if err != nil {
				return backlog.Item{}, backlog.Classify(err)
			}
			h.runPost(ctx, "set", it)
			return it, nil
		},
	})
}

func (h *handlers) runPre(ctx context.Context, op string, itemIDs ...string) error {
	if err := h.hooks.RunPre(ctx, hooks.Input{
		Op: op, Actor: hooks.ActorMCP, Root: h.root, ItemIDs: itemIDs,
	}); err != nil {
		return invalid("", err.Error())
	}
	return nil
}

func (h *handlers) runPost(ctx context.Context, op string, it backlog.Item) {
	h.hooks.RunPost(ctx, hooks.Input{
		Op: op, Actor: hooks.ActorMCP, Root: h.root,
		ItemIDs: []string{it.ID}, Changes: []hooks.Change{mcpHookChange(it)},
	})
}

func (h *handlers) postBatch(ctx context.Context, op string, out mcpschemas.ItemBatchOutput) {
	if h.hooks == nil {
		return
	}
	var ids []string
	var changes []hooks.Change
	for _, r := range out.Results {
		if r.Item == nil {
			continue
		}
		ids = append(ids, r.Item.ID)
		res := ""
		if r.Item.Resolution != nil {
			res = string(*r.Item.Resolution)
		}
		changes = append(changes, hooks.Change{
			ID:    r.Item.ID,
			Title: r.Item.Title,
			After: &hooks.ItemMeta{
				State:      string(r.Item.State),
				Priority:   string(r.Item.Priority),
				Section:    r.Item.Section,
				Resolution: res,
				Topics:     r.Item.Topics,
				BlockedBy:  r.Item.BlockedBy,
				Related:    r.Item.Related,
			},
		})
	}
	if len(ids) == 0 {
		return
	}
	h.hooks.RunPost(ctx, hooks.Input{
		Op: op, Actor: hooks.ActorMCP, Root: h.root, ItemIDs: ids, Changes: changes,
	})
}

// setPatch maps the fields given to a library patch: nil means no change and an
// empty list means clear. The priority type differs per form, so it is generic
// over any string-backed enum.
func setPatch[P ~string](priority *P, section *string, topics, blockedBy, related []string) backlog.Patch {
	var patch backlog.Patch
	if priority != nil {
		p := backlog.Priority(string(*priority))
		patch.Priority = &p
	}
	patch.Section = section
	if topics != nil {
		patch.Topics = &topics
	}
	if blockedBy != nil {
		patch.BlockedBy = &blockedBy
	}
	if related != nil {
		patch.Related = &related
	}
	return patch
}

// writeMode holds the single-item and batch callbacks of a write tool call.
type writeMode[T any] struct {
	items     []T
	hasSingle bool
	preBatch  func() error
	runBatch  func(int, T) (backlog.Item, error)
	postBatch func(mcpschemas.ItemBatchOutput)
	runSingle func() (backlog.Item, error)
}

// oneOrBatch dispatches a write tool call to its batch or single-item form,
// rejecting mixed forms and empty batches.
func oneOrBatch[T any](mode writeMode[T]) (any, error) {
	if mode.items == nil {
		it, err := mode.runSingle()
		if err != nil {
			return nil, err
		}
		return outputItem(it), nil
	}
	if mode.hasSingle {
		return nil, mixedForm()
	}
	if len(mode.items) == 0 {
		return nil, invalid("/items", errItemsEmpty)
	}
	if mode.preBatch != nil {
		if err := mode.preBatch(); err != nil {
			return nil, err
		}
	}
	res := batch(mode.items, mode.runBatch)
	if mode.postBatch != nil {
		mode.postBatch(res)
	}
	return res, nil
}

// batch runs one write per element and keeps every result in input order. A
// failure is recorded in its result instead of ending the call, so the writes
// that succeeded are never lost.
func batch[T any](items []T, run func(int, T) (backlog.Item, error)) mcpschemas.ItemBatchOutput {
	out := mcpschemas.ItemBatchOutput{Results: make([]mcpschemas.ItemBatchResult, 0, len(items))}
	for i, in := range items {
		res := mcpschemas.ItemBatchResult{Index: i, Ok: true}
		it, err := run(i, in)
		if err != nil {
			message := publicError(err)
			res.Ok = false
			res.Error = &message
			out.Failed++
		} else {
			item := outputItem(it)
			res.Item = &item
		}
		out.Results = append(out.Results, res)
	}
	return out
}

// mixedForm rejects an argument object that carries both the single-item
// fields and the batch items array.
func mixedForm() error {
	return invalid("", "use either the single-item fields or items, not both")
}

// addSingleForm reports whether any single-item field of add_item is present.
func addSingleForm(a *mcpschemas.AddItemArguments) bool {
	return a.Title != nil || a.Section != nil || a.Priority != "" ||
		a.Topics != nil || a.BlockedBy != nil || a.Related != nil || a.Body != nil
}

// setSingleForm reports whether any single-item field of set is present.
func setSingleForm(a *mcpschemas.SetArguments) bool {
	return a.Ref != nil || a.Priority != nil || a.Section != nil ||
		a.Topics != nil || a.BlockedBy != nil || a.Related != nil
}

// publicError is the safe text of a failed batch element: the same kind text a
// single call shows, never the cause.
func publicError(err error) string {
	kind, ok := errkind.KindOf(backlog.Classify(err))
	if !ok {
		return errBackendFailed
	}
	switch kind {
	case errkind.KindInvalid:
		issues := errkind.IssuesOf(err)
		if len(issues) == 0 {
			return backlogMessages.Invalid
		}
		parts := make([]string, 0, len(issues))
		for _, issue := range issues {
			parts = append(parts, issue.Message)
		}
		return backlogMessages.Invalid + " " + strings.Join(parts, "; ")
	case errkind.KindNotFound:
		return backlogMessages.NotFound
	case errkind.KindConflict:
		return backlogMessages.Conflict
	case errkind.KindForbidden:
		return backlogMessages.Forbidden
	case errkind.KindUnauthenticated:
		return backlogMessages.Unauthenticated
	case errkind.KindUnavailable:
		return backlogMessages.Unavailable
	case errkind.KindPrecondition:
		return backlogMessages.Precondition
	default:
		return errBackendFailed
	}
}

// parseRef accepts "<id>" or "<project>#<id>". A malformed reference is an
// input error, reported with its pointer so the agent can fix the argument.
func parseRef(s string) (backlog.Ref, error) {
	return parseRefAt(s, "/ref")
}

// parseRefAt is parseRef with the JSON Pointer of the field, so a batch element
// names its own position.
func parseRefAt(s, pointer string) (backlog.Ref, error) {
	ref, err := backlog.ParseRef(s)
	if err != nil {
		return backlog.Ref{}, invalid(pointer, err.Error())
	}
	return ref, nil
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

// outputItem converts a library item to the generated single-item output model.
// Every list field is non-nil, so the output matches its schema.
func outputItem(it backlog.Item) mcpschemas.ItemOutput {
	out := mcpschemas.ItemOutput{
		ID:        it.ID,
		Project:   it.Project,
		Title:     it.Title,
		Priority:  mcpschemas.ItemOutputPriority(it.Priority),
		Section:   it.Section,
		State:     mcpschemas.ItemOutputState(it.State),
		Path:      it.Path,
		Topics:    nonNil(it.Topics),
		BlockedBy: nonNil(it.BlockedBy),
		Related:   nonNil(it.Related),
		Body:      it.Body,
		Blocked:   it.Blocked,
	}
	if it.Resolution != "" {
		resolution := mcpschemas.ItemOutputResolution(it.Resolution)
		out.Resolution = &resolution
	}
	if !it.CreatedAt.IsZero() {
		created := it.CreatedAt.UTC()
		out.CreatedAt = &created
	}
	if !it.DoneAt.IsZero() {
		done := it.DoneAt.UTC()
		out.DoneAt = &done
	}
	return out
}

// listOutputItem converts a library item to the list wrapper's element type
// via outputItem. The body is left out unless includeBody is set.
func listOutputItem(it backlog.Item, includeBody bool) mcpschemas.ListItemsOutputItemsElem {
	base := outputItem(it)
	out := mcpschemas.ListItemsOutputItemsElem{
		ID:        base.ID,
		Project:   base.Project,
		Title:     base.Title,
		Priority:  mcpschemas.ListItemsOutputItemsElemPriority(base.Priority),
		Section:   base.Section,
		State:     mcpschemas.ListItemsOutputItemsElemState(base.State),
		Path:      base.Path,
		Topics:    base.Topics,
		BlockedBy: base.BlockedBy,
		Related:   base.Related,
		Blocked:   base.Blocked,
		CreatedAt: base.CreatedAt,
		DoneAt:    base.DoneAt,
	}
	if includeBody {
		out.Body = base.Body
	}
	if base.Resolution != nil {
		resolution := mcpschemas.ListItemsOutputItemsElemResolution(*base.Resolution)
		out.Resolution = &resolution
	}
	return out
}

func states(in []mcpschemas.ListItemsArgumentsStatesElem) []backlog.State {
	out := make([]backlog.State, 0, len(in))
	for _, s := range in {
		out = append(out, backlog.State(s))
	}
	return out
}

func priorities(in []mcpschemas.ListItemsArgumentsPrioritiesElem) []backlog.Priority {
	out := make([]backlog.Priority, 0, len(in))
	for _, p := range in {
		out = append(out, backlog.Priority(p))
	}
	return out
}

func derefString(p *string) string {
	if p == nil {
		return ""
	}
	return *p
}

func nonNil(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}
