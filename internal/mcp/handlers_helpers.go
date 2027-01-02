package mcp

import (
	"encoding/json"
	"fmt"
	"strings"

	"go.ralva.dev/lib/errkind"

	"go.ralva.dev/ralvabacklog/backlog"
	mcpschemas "go.ralva.dev/ralvabacklog/contracts/gen/go/mcp"
)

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
