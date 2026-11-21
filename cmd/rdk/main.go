// Command rdk is the backlog CLI. It is a thin layer over backlog: parsing,
// validation, and transitions all live in the library.
package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"runtime/debug"
	"strings"

	"github.com/spf13/cobra"
	"go.ralva.dev/lib/errkind"
	"go.ralva.dev/lib/term/cli"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.ralva.dev/autobacklog/backlog"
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
	// shortRevision is how many characters of the VCS revision --version shows.
	shortRevision = 7
)

// usageError marks a bad invocation, so the exit code is 2 and not a data error.
type usageError struct{ err error }

func (e usageError) Error() string { return e.err.Error() }
func (e usageError) Unwrap() error { return e.err }

// commitError marks a --commit that could not be made. The file changes are already on disk.
type commitError struct{ err error }

func (e commitError) Error() string { return "commit: " + e.err.Error() }
func (e commitError) Unwrap() error { return e.err }

// portalError marks a failure talking to the portal: the snapshot was built, but
// the transport or the server refused it.
type portalError struct{ err error }

func (e portalError) Error() string { return "portal: " + e.err.Error() }
func (e portalError) Unwrap() error { return e.err }

// run executes the CLI and returns the process exit code.
func run(args []string, stdout, stderr io.Writer) int {
	return runWith(asDialer(dialPortal), args, stdout, stderr)
}

// runWith executes the CLI with the given transport, which is how a test answers
// without a server.
func runWith(dial dialer, args []string, stdout, stderr io.Writer) int {
	root := newRootCmdWith(dial)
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
	//nolint:errcheck // AsType returns the match and the boolean; the boolean is the check.
	if _, ok := errors.AsType[portalError](err); ok {
		return portalExitCode(err)
	}
	kind, ok := errkind.KindOf(backlog.Classify(err))
	if !ok {
		return exitInternal
	}
	switch kind {
	case errkind.KindInvalid:
		return exitInvalid
	case errkind.KindNotFound:
		return exitNotFound
	case errkind.KindConflict, errkind.KindPrecondition:
		return exitConflict
	case errkind.KindUnavailable:
		return exitUnavailable
	default:
		return exitInternal
	}
}

// portalExitCode maps a gRPC status to the CLI's exit codes. A rejected snapshot
// is a data error, a missing project is a not-found, and anything the same
// request could survive (a lock, a closed portal) is unavailable.
func portalExitCode(err error) int {
	switch status.Code(err) {
	case codes.InvalidArgument, codes.FailedPrecondition:
		return exitInvalid
	case codes.NotFound:
		return exitNotFound
	case codes.AlreadyExists, codes.Aborted:
		return exitConflict
	case codes.Unavailable, codes.DeadlineExceeded, codes.Unauthenticated, codes.PermissionDenied:
		return exitUnavailable
	default:
		return exitInternal
	}
}

// buildVersion reports the module version and the VCS revision that
// debug.ReadBuildInfo records. A build from a checkout says "(devel)" and may
// carry a revision; a binary installed from a version tag carries the tag and no
// revision.
func buildVersion() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "(devel)"
	}
	version := strings.TrimSuffix(info.Main.Version, "+dirty")
	if version == "" {
		version = "(devel)"
	}
	if revision := vcsRevision(info); revision != "" {
		return version + " (" + revision + ")"
	}
	return version
}

// vcsRevision returns the short revision, marked as dirty when the work tree had
// uncommitted changes at build time.
func vcsRevision(info *debug.BuildInfo) string {
	var revision string
	var dirty bool
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.modified":
			dirty = setting.Value == "true"
		}
	}
	if len(revision) > shortRevision {
		revision = revision[:shortRevision]
	}
	if dirty {
		revision += "-dirty"
	}
	return revision
}

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

// app holds the flags shared by every command and the dependencies a test
// replaces, so no package-level mutable state is needed.
type app struct {
	root    string
	printer *cli.Printer
	dial    dialer
}

// newRootCmdWith builds the command tree with the given transport, which is how
// a test answers a push without a server.
func newRootCmdWith(dial dialer) *cobra.Command {
	a := &app{printer: cli.NewPrinter(cli.OutputConfig{Persistent: true}), dial: dial}
	envRoot := os.Getenv("RDK_ROOT")
	if envRoot == "" {
		envRoot = defaultRoot
	}
	root := &cobra.Command{
		Use:           commandName,
		Short:         "Manage the per-item markdown backlog of a repo",
		Version:       buildVersion(),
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
		a.pushCmd(),
	)
	return root
}
