package cli

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/spf13/cobra"
	"go.ralva.dev/lib/term/output"

	"go.ralva.dev/ralvabacklog/backlog"
	"go.ralva.dev/ralvabacklog/internal/hooks"
)

const (
	flagCommit   = "commit"
	flagPriority = "priority"
	flagSection  = "section"
	flagTopic    = "topic"
)

// itemTable renders items as rows for the table output.
var itemTable = output.Table[backlog.Item]{
	Headers: []string{"ID", "STATE", "PRIORITY", "SECTION", "BLOCKED", "TITLE"},
	ID:      func(it backlog.Item) string { return it.ID },
	Row: func(it backlog.Item) []any {
		return []any{it.ID, string(it.State), string(it.Priority), it.Section, yesNo(it.Blocked), it.Title}
	},
}

// planRow is one item a migration would create, shown by --dry-run.
type planRow struct {
	State    backlog.State    `json:"state"`
	Priority backlog.Priority `json:"priority"`
	Section  string           `json:"section"`
	Title    string           `json:"title"`
}

var planTable = output.Table[planRow]{
	Headers: []string{"STATE", "PRIORITY", "SECTION", "TITLE"},
	ID:      func(r planRow) string { return r.Title },
	Row: func(r planRow) []any {
		return []any{string(r.State), string(r.Priority), r.Section, r.Title}
	},
}

// usageArgs reports positional-argument errors as usage errors (exit code 2).
func usageArgs(check cobra.PositionalArgs) cobra.PositionalArgs {
	return func(cmd *cobra.Command, args []string) error {
		if err := check(cmd, args); err != nil {
			return usageError{err: err}
		}
		return nil
	}
}

func exactArgs(n int) cobra.PositionalArgs {
	return usageArgs(cobra.ExactArgs(n))
}

func (a *app) addCmd() *cobra.Command {
	var (
		priority  string
		section   string
		topics    []string
		blockedBy []string
		related   []string
		bodyFile  string
		commit    bool
	)
	cmd := &cobra.Command{
		Use:   "add <title>",
		Short: "Create an item in pending",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			if section == "" {
				return usageError{err: errors.New("--section is required")}
			}
			body, err := readBody(bodyFile)
			if err != nil {
				return err
			}
			if err := a.hooks.RunPre(cmd.Context(), hooks.Input{
				Op: "add", Actor: hooks.ActorCLI, Root: a.root,
			}); err != nil {
				return err
			}
			item, err := backlog.Add(a.root, backlog.Draft{
				Title:     args[0],
				Priority:  backlog.Priority(priority),
				Section:   section,
				Body:      body,
				Topics:    topics,
				BlockedBy: blockedBy,
				Related:   related,
			})
			if err != nil {
				return err
			}
			return a.finish(cmd, item, "add", commit)
		},
	}
	cmd.Flags().StringVar(&priority, flagPriority, string(backlog.P2), "priority: p0, p1, p2 or p3")
	cmd.Flags().StringVar(&section, flagSection, "", "section declared in project.md (required)")
	cmd.Flags().StringSliceVar(&topics, flagTopic, nil, "topic; repeatable or comma-separated")
	cmd.Flags().StringSliceVar(&blockedBy, "blocked-by", nil, "blocker: <id> or <project>#<id>")
	cmd.Flags().StringSliceVar(&related, "related", nil, "related item: <project>#<id>")
	cmd.Flags().StringVar(&bodyFile, "body-file", "", "file with the item body, or - for stdin")
	cmd.Flags().BoolVar(&commit, flagCommit, false, "commit the backlog change")
	return cmd
}

// transitionCmd builds a command that moves one item between states.
func (a *app) transitionCmd(name, short string, op func(string, backlog.Ref) (backlog.Item, error)) *cobra.Command {
	var commit bool
	cmd := &cobra.Command{
		Use:   name + " <ref>",
		Short: short,
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseRef(args[0])
			if err != nil {
				return err
			}
			if err := a.hooks.RunPre(cmd.Context(), hooks.Input{
				Op: name, Actor: hooks.ActorCLI, Root: a.root, ItemIDs: []string{ref.ID},
			}); err != nil {
				return err
			}
			item, err := op(a.root, ref)
			if err != nil {
				return err
			}
			return a.finish(cmd, item, name, commit)
		},
	}
	cmd.Flags().BoolVar(&commit, flagCommit, false, "commit the backlog change")
	return cmd
}

func (a *app) setCmd() *cobra.Command {
	var (
		priority  string
		section   string
		topics    []string
		blockedBy []string
		related   []string
		commit    bool
	)
	cmd := &cobra.Command{
		Use:   "set <ref>",
		Short: "Change frontmatter fields without moving the item",
		Long:  "Only the flags given are changed. A flag given with an empty value clears that field.",
		Args:  exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			ref, err := parseRef(args[0])
			if err != nil {
				return err
			}
			var patch backlog.Patch
			changed := false
			if cmd.Flags().Changed(flagPriority) {
				p := backlog.Priority(priority)
				patch.Priority = &p
				changed = true
			}
			if cmd.Flags().Changed(flagSection) {
				patch.Section = &section
				changed = true
			}
			if cmd.Flags().Changed(flagTopic) {
				patch.Topics = &topics
				changed = true
			}
			if cmd.Flags().Changed("blocked-by") {
				patch.BlockedBy = &blockedBy
				changed = true
			}
			if cmd.Flags().Changed("related") {
				patch.Related = &related
				changed = true
			}
			if !changed {
				return usageError{err: errors.New("set needs at least one field flag")}
			}
			if err := a.hooks.RunPre(cmd.Context(), hooks.Input{
				Op: "set", Actor: hooks.ActorCLI, Root: a.root, ItemIDs: []string{ref.ID},
			}); err != nil {
				return err
			}
			item, err := backlog.Set(a.root, ref, patch)
			if err != nil {
				return err
			}
			return a.finish(cmd, item, "set", commit)
		},
	}
	cmd.Flags().StringVar(&priority, flagPriority, "", "priority: p0, p1, p2 or p3")
	cmd.Flags().StringVar(&section, flagSection, "", "section declared in project.md")
	cmd.Flags().StringSliceVar(&topics, flagTopic, nil, "topics; replaces the current list")
	cmd.Flags().StringSliceVar(&blockedBy, "blocked-by", nil, "blockers; replaces the current list")
	cmd.Flags().StringSliceVar(&related, "related", nil, "related items; replaces the current list")
	cmd.Flags().BoolVar(&commit, flagCommit, false, "commit the backlog change")
	return cmd
}

func (a *app) listCmd() *cobra.Command {
	var (
		states     []string
		priorities []string
		section    string
		topic      string
		blocked    bool
	)
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List items, filtered",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			filter := backlog.Filter{Section: section, Topic: topic}
			for _, s := range states {
				st, err := parseState(s)
				if err != nil {
					return usageError{err: err}
				}
				filter.States = append(filter.States, st)
			}
			for _, p := range priorities {
				pr := backlog.Priority(p)
				if !slices.Contains([]backlog.Priority{backlog.P0, backlog.P1, backlog.P2, backlog.P3}, pr) {
					return usageError{err: fmt.Errorf("priority %q must be p0, p1, p2 or p3", p)}
				}
				filter.Priorities = append(filter.Priorities, pr)
			}
			if cmd.Flags().Changed("blocked") {
				filter.Blocked = &blocked
			}
			items, err := backlog.List(cmd.Context(), a.root, filter)
			if err != nil {
				return err
			}
			if items == nil {
				items = []backlog.Item{}
			}
			return a.renderItems(cmd, items)
		},
	}
	cmd.Flags().StringSliceVar(&states, "state", nil, "state filter: pending, active, done or archive")
	cmd.Flags().StringSliceVar(&priorities, flagPriority, nil, "priority filter: p0, p1, p2 or p3")
	cmd.Flags().StringVar(&section, flagSection, "", "section filter")
	cmd.Flags().StringVar(&topic, flagTopic, "", "topic filter")
	cmd.Flags().
		BoolVar(&blocked, "blocked", false, "filter by blocked state: --blocked for blocked items, --blocked=false for unblocked")
	return cmd
}

func (a *app) checkCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "check",
		Short: "Validate the backlog; exit 3 on problems",
		Args:  exactArgs(0),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if err := backlog.Check(a.root); err != nil {
				return err
			}
			fmt.Fprintf(cmd.OutOrStdout(), "%s: ok\n", a.root)
			return nil
		},
	}
}

//nolint:gocognit // one command wires the flags, the dry-run plan and the write; the guards are the behavior.
func (a *app) migrateCmd() *cobra.Command {
	var (
		project string
		name    string
		dryRun  bool
		commit  bool
	)
	cmd := &cobra.Command{
		Use:   "migrate <list.md>",
		Short: "Convert a list-style backlog (Doing/Next/Done) into item files",
		Long: "Reads a list-style backlog and writes project.md and one file per item into the root. " +
			"The root must be empty. The source file is left in place; remove it yourself once you are happy.",
		Args: exactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			data, err := os.ReadFile(args[0])
			if err != nil {
				return err
			}
			items, err := backlog.ParseList(string(data))
			if err != nil {
				return usageError{err: err}
			}
			slug := project
			if slug == "" {
				slug = strings.TrimSuffix(filepath.Base(args[0]), ".md")
			}
			if name == "" {
				name = slug
			}
			if dryRun {
				rows := make([]planRow, 0, len(items))
				for _, mi := range items {
					rows = append(
						rows,
						planRow{State: mi.State, Priority: mi.Priority, Section: mi.Section(), Title: mi.Title},
					)
				}
				var renderErr error
				if err := a.printer.Print(cmd, rows, func(f *output.Formatter) {
					renderErr = output.Render(f, rows, planTable)
				}); err != nil {
					return err
				}
				return renderErr
			}
			if err := a.hooks.RunPre(cmd.Context(), hooks.Input{
				Op: "migrate", Actor: hooks.ActorCLI, Root: a.root,
			}); err != nil {
				return err
			}
			created, err := backlog.WriteMigration(a.root, slug, name, items)
			if err != nil {
				return err
			}
			committed := false
			if commit {
				if err := commitBacklog(a.root, "backlog: migrate "+slug+" from "+filepath.Base(args[0])); err != nil {
					return commitError{err: err}
				}
				committed = true
			}
			ids := make([]string, 0, len(created))
			changes := make([]hooks.Change, 0, len(created))
			for _, it := range created {
				ids = append(ids, it.ID)
				changes = append(changes, itemHookChange(it))
			}
			a.hooks.RunPost(cmd.Context(), hooks.Input{
				Op: "migrate", Actor: hooks.ActorCLI, Root: a.root,
				ItemIDs: ids, Changes: changes, Committed: committed,
			})
			return a.renderItems(cmd, created)
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "project slug (default: the file name without .md)")
	cmd.Flags().StringVar(&name, "name", "", "project name (default: the slug)")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "print what would be created and write nothing")
	cmd.Flags().BoolVar(&commit, flagCommit, false, "commit the migrated backlog")
	return cmd
}

// finish optionally commits the change, runs post-hooks, and renders the item.
func (a *app) finish(cmd *cobra.Command, item backlog.Item, verb string, commit bool) error {
	committed := false
	if commit {
		message := fmt.Sprintf("backlog: %s %s %s", verb, item.ID, item.Title)
		if err := commitBacklog(a.root, message); err != nil {
			a.hooks.RunPost(cmd.Context(), hooks.Input{
				Op: verb, Actor: hooks.ActorCLI, Root: a.root,
				ItemIDs: []string{item.ID}, Changes: []hooks.Change{itemHookChange(item)}, Committed: false,
			})
			return commitError{err: err}
		}
		committed = true
	}
	a.hooks.RunPost(cmd.Context(), hooks.Input{
		Op: verb, Actor: hooks.ActorCLI, Root: a.root,
		ItemIDs: []string{item.ID}, Changes: []hooks.Change{itemHookChange(item)}, Committed: committed,
	})
	return a.renderItem(cmd, item)
}

func itemHookChange(it backlog.Item) hooks.Change {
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

func (a *app) renderItem(cmd *cobra.Command, item backlog.Item) error {
	var renderErr error
	err := a.printer.Print(cmd, item, func(f *output.Formatter) {
		renderErr = output.RenderOne(f, item, itemTable)
	})
	if err != nil {
		return err
	}
	return renderErr
}

func (a *app) renderItems(cmd *cobra.Command, items []backlog.Item) error {
	var renderErr error
	err := a.printer.Print(cmd, items, func(f *output.Formatter) {
		renderErr = output.Render(f, items, itemTable)
	})
	if err != nil {
		return err
	}
	return renderErr
}

// parseRef accepts "<id>" or "<project>#<id>".
func parseRef(s string) (backlog.Ref, error) {
	project, id, qualified := strings.Cut(s, "#")
	if !qualified {
		if s == "" {
			return backlog.Ref{}, usageError{err: errors.New("an item reference is required")}
		}
		return backlog.Ref{ID: s}, nil
	}
	if project == "" || id == "" {
		return backlog.Ref{}, usageError{err: fmt.Errorf("reference %q must be <project>#<id>", s)}
	}
	return backlog.Ref{Project: project, ID: id}, nil
}

func parseState(s string) (backlog.State, error) {
	st := backlog.State(s)
	switch st {
	case backlog.StatePending, backlog.StateActive, backlog.StateDone, backlog.StateArchive:
		return st, nil
	}
	return "", fmt.Errorf("state %q must be pending, active, done or archive", s)
}

// readBody reads the item body from a file, or from stdin when path is "-".
func readBody(path string) (string, error) {
	switch path {
	case "":
		return "", nil
	case "-":
		data, err := io.ReadAll(os.Stdin)
		return string(data), err
	default:
		data, err := os.ReadFile(path)
		return string(data), err
	}
}

func yesNo(b bool) string {
	if b {
		return "yes"
	}
	return "no"
}
