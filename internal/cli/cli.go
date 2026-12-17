// Package cli implements the rbg command line and the deprecated rdk shim.
package cli

import (
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/spf13/cobra"
	"go.ralva.dev/lib/term/cli"

	"go.ralva.dev/ralvabacklog/backlog"
)

// Exit codes. Scripts can branch on them; the message goes to stderr. The
// values are the shared table in term/cli, so a change lands in one place.
const (
	exitOK          = cli.ExitOK
	exitInternal    = cli.ExitError
	exitUsage       = cli.ExitUsage
	exitInvalid     = cli.ExitInvalid
	exitNotFound    = cli.ExitNotFound
	exitConflict    = cli.ExitConflict
	exitUnavailable = cli.ExitUnavailable
)

const (
	defaultRoot = "docs/backlog"
	// commandName is the program name, as cobra shows it and clients run it.
	commandName = "rbg"
	// mcpCommandName is the subcommand that serves MCP and the one install
	// registers in a client's config.
	mcpCommandName = "mcp"
)

// usageError marks a bad invocation, so the exit code is 2 and not a data error.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// ExitCode is the shared usage code, read by term/cli.
func (e usageError) ExitCode() int { return exitUsage }

// commitError marks a --commit that could not be made. The file changes are already on disk.
type commitError struct{ err error }

func (e commitError) Error() string { return "commit: " + e.err.Error() }
func (e commitError) Unwrap() error { return e.err }

// ExitCode marks the failure as a dependency that could not answer, read by
// term/cli.
func (e commitError) ExitCode() int { return exitUnavailable }

// Run executes the rbg CLI and returns the process exit code.
func Run(args []string, stdout, stderr io.Writer) int {
	return runWithDeps(deps{dial: asDialer(dialPortal), watch: defaultWatch}, args, stdout, stderr)
}

// RunShim prints a deprecation warning to stderr and executes the rbg CLI.
func RunShim(args []string, stdout, stderr io.Writer) int {
	fmt.Fprintln(stderr, "rdk: warning: deprecated, use rbg instead")
	return Run(args, stdout, stderr)
}

// runWithDeps executes the CLI with every seam a test replaces.
func runWithDeps(d deps, args []string, stdout, stderr io.Writer) int {
	root := newRootCmd(d)
	return cli.Run(root, args, stdout, stderr, cli.WithClassifier(backlog.Classify))
}

// deps are the seams a test replaces: the portal transport and the filesystem
// watcher.
type deps struct {
	dial  dialer
	watch watchFactory
}

// app holds the flags shared by every command and the dependencies a test
// replaces, so no package-level mutable state is needed.
type app struct {
	root    string
	printer *cli.Printer
	dial    dialer
	watch   watchFactory
}

// newRootCmd builds the command tree with the given seams.
func newRootCmd(d deps) *cobra.Command {
	a := &app{printer: cli.NewPrinter(cli.OutputConfig{Persistent: true}), dial: d.dial, watch: d.watch}
	envRoot := os.Getenv("RBG_ROOT")
	if envRoot == "" {
		envRoot = os.Getenv("RDK_ROOT")
	}
	if envRoot == "" {
		envRoot = defaultRoot
	}
	root := cli.NewRoot(cli.RootConfig{
		Use:     commandName,
		Short:   "Manage the per-item markdown backlog of a repo",
		Version: true,
	})
	root.Args = usageArgs(cobra.NoArgs)
	root.RunE = func(_ *cobra.Command, _ []string) error {
		return usageError{err: errors.New("a subcommand is required")}
	}
	root.PersistentFlags().StringVar(&a.root, "root", envRoot, "backlog root (env RBG_ROOT)")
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
		a.pushCmd(),
	)
	return root
}
