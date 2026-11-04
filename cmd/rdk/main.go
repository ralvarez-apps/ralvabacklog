// Command rdk is the backlog CLI. It is a thin layer over core/backlog: parsing,
// validation, and transitions all live in the library.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"go.ralvarez.dev/corekit"
	"go.ralvarez.dev/termkit/cli"

	"github.com/ralvarez-apps/autobacklog/core/backlog"
)

// Exit codes. Scripts can branch on them; the message goes to stderr.
const (
	exitOK          = 0
	exitInternal    = 1 // unexpected failure
	exitUsage       = 2 // bad flags or arguments
	exitInvalid     = 3 // the backlog data fails validation
	exitNotFound    = 4 // root or item missing
	exitConflict    = 5 // invalid transition, duplicate id, or a non-empty migration target
	exitUnavailable = 6 // lock held, or the commit could not be made
)

const (
	defaultRoot = "docs/backlog"
	// commandName is the program name, as cobra shows it and clients run it.
	commandName = "rdk"
	// mcpCommandName is the subcommand that serves MCP and the one install
	// registers in a client's config.
	mcpCommandName = "mcp"
)

// usageError marks a bad invocation, so the exit code is 2 and not a data error.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// commitError marks a --commit that could not be made. The file changes are already on disk.
type commitError struct{ err error }

func (e commitError) Error() string { return "commit: " + e.err.Error() }
func (e commitError) Unwrap() error { return e.err }

// run executes the CLI and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	root := newRootCmd()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)
	if err := root.Execute(); err != nil {
		fmt.Fprintln(stderr, "rdk:", err)
		//nolint:errcheck // AsType returns the match and the boolean; the boolean is the check.
		if _, ok := errors.AsType[usageError](err); ok {
			fmt.Fprintln(stderr, "Run 'rdk --help' for usage.")
		}
		return exitCode(err)
	}
	return exitOK
}

// exitCode maps an error to its exit code.
func exitCode(err error) int {
	//nolint:errcheck // AsType returns the match and the boolean; the boolean is the check.
	if _, ok := errors.AsType[usageError](err); ok {
		return exitUsage
	}
	//nolint:errcheck // AsType returns the match and the boolean; the boolean is the check.
	if _, ok := errors.AsType[commitError](err); ok {
		return exitUnavailable
	}
	kind, ok := corekit.KindOf(backlog.Classify(err))
	if !ok {
		return exitInternal
	}
	switch kind {
	case corekit.KindInvalid:
		return exitInvalid
	case corekit.KindNotFound:
		return exitNotFound
	case corekit.KindConflict, corekit.KindPrecondition:
		return exitConflict
	case corekit.KindUnavailable:
		return exitUnavailable
	default:
		return exitInternal
	}
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// app holds the flags shared by every command.
type app struct {
	root    string
	printer *cli.Printer
}

func newRootCmd() *cobra.Command {
	a := &app{printer: cli.NewPrinter(cli.OutputConfig{Persistent: true})}
	envRoot := os.Getenv("RDK_ROOT")
	if envRoot == "" {
		envRoot = defaultRoot
	}
	root := &cobra.Command{
		Use:           commandName,
		Short:         "Manage the per-item markdown backlog of a repo",
		SilenceUsage:  true,
		SilenceErrors: true,
		Args:          usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return usageError{err: errors.New("a subcommand is required")}
		},
	}
	root.PersistentFlags().StringVar(&a.root, "root", envRoot, "backlog root (env RDK_ROOT)")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err: err} })
	a.printer.AddFlag(root)

	root.AddCommand(
		a.addCmd(),
		a.transitionCmd("start", "Move an item from pending to active", backlog.Start),
		a.transitionCmd("done", "Move an item from pending or active to done", backlog.Done),
		a.transitionCmd("reopen", "Move a done or archived item back to pending", backlog.Reopen),
		a.transitionCmd("archive", "Move an item to archive", backlog.Archive),
		a.transitionCmd("drop", "Archive an item as dropped", backlog.Drop),
		a.setCmd(),
		a.listCmd(),
		a.checkCmd(),
		a.migrateCmd(),
		a.mcpCmd(),
	)
	return root
}
