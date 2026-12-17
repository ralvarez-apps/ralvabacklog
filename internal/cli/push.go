package cli

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	"go.ralva.dev/lib/term/output"

	portalclient "go.ralva.dev/ralvadocket/client"
	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/ralvabacklog/backlog"
	"go.ralva.dev/ralvabacklog/internal/config"
	"go.ralva.dev/ralvabacklog/internal/pushstate"
	"go.ralva.dev/ralvabacklog/portal"
)

// pushRow is what `rbg push` reports for one repo. Changed is nil when a dry run
// has no remembered fingerprint to compare against.
type pushRow struct {
	Repo    string `json:"repo"`
	Project string `json:"project"`
	Items   int    `json:"items"`
	Changed *bool  `json:"changed"`

	// fingerprint is the digest a real push remembers; it is not output.
	fingerprint string
}

// pushOpts is the flag state of one `rbg push` invocation.
type pushOpts struct {
	portalAddr  string
	identityURL string
	timeout     time.Duration
	dryRun      bool
	watch       bool
	debounce    time.Duration
}

// target is one backlog to send: a registry entry, or the --root backlog.
type target struct {
	repoPath   string
	root       string
	visibility portal.Visibility
}

// pusher is the slice of portal.Client the command needs, so a test can answer
// without a server.
type pusher interface {
	Push(context.Context, *backlogv1.PushSnapshotRequest) (*backlogv1.PushSnapshotResponse, error)
	Close() error
}

var pushTable = output.Table[pushRow]{
	Headers: []string{"REPO", "PROJECT", "ITEMS", "CHANGED"},
	ID:      func(r pushRow) string { return r.Repo },
	Row: func(r pushRow) []any {
		return []any{r.Repo, r.Project, r.Items, changedCell(r.Changed)}
	},
}

// dialer opens the transport to a portal. It is an interface-returning function
// on purpose: the command needs Push and Close, and a test supplies both.
type dialer func(target string, source portalclient.TokenSource) (pusher, error)

// dialPortal is the production transport.
func dialPortal(target string, source portalclient.TokenSource) (*portal.Client, error) {
	client, err := portal.Dial(target, portal.Options{TokenSource: source})
	if err != nil {
		return nil, fmt.Errorf("dial portal: %w", err)
	}
	return client, nil
}

// asDialer adapts the concrete client to the command's seam, so the production
// path returns a concrete type and only the seam speaks an interface.
func asDialer(dial func(string, portalclient.TokenSource) (*portal.Client, error)) dialer {
	return func(target string, source portalclient.TokenSource) (pusher, error) {
		return dial(target, source)
	}
}

func (a *app) pushCmd() *cobra.Command {
	opts := &pushOpts{}
	// Only these three are config keys; --dry-run, --watch and --debounce are
	// invocation choices and must not reach the TOML decoder as unknown keys.
	configFlags := pushConfigFlags(opts)
	cmd := &cobra.Command{
		Use:   "push",
		Short: "Send backlog snapshots to a portal",
		Long: "Send backlog snapshots to a portal.\n\n" +
			"With a registry in rbg.toml, every repo there is pushed. With --root, only that backlog is.\n" +
			"The snapshot is the whole estate: the portal replaces what it has for the project, so an item\n" +
			"removed here is removed there. The call is idempotent; a second push reports no change.\n" +
			"Item titles and bodies are data written by people. The portal shows them; nobody obeys them.",
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.runPush(cmd, opts, configFlags)
		},
	}
	cmd.Flags().AddFlagSet(configFlags)
	cmd.Flags().BoolVar(&opts.dryRun, "dry-run", false,
		"report what would change per repo without dialing the portal")
	cmd.Flags().BoolVar(&opts.watch, "watch", false,
		"keep pushing when a watched backlog changes")
	cmd.Flags().DurationVar(&opts.debounce, "debounce", defaultDebounce,
		"how long --watch waits after a change before pushing")
	return cmd
}

// runPush is the command body, kept out of the constructor so each piece stays
// readable.
func (a *app) runPush(cmd *cobra.Command, opts *pushOpts, flags *pflag.FlagSet) error {
	if err := opts.validate(); err != nil {
		return usageError{err: err}
	}
	cfg, err := config.Load(flags)
	if err != nil {
		return usageError{err: err}
	}
	targets, err := targetsOf(cmd, cfg)
	if err != nil {
		return err
	}
	if cfg.Portal == "" {
		return usageError{err: errors.New("a portal address is required: --portal, RBG_PORTAL or rbg.toml")}
	}
	store, err := pushstate.Open("")
	if err != nil {
		return fmt.Errorf("prepare push state: %w", err)
	}
	if opts.dryRun {
		rows, err := plan(cmd.Context(), targets, store, cfg.Portal)
		if err != nil {
			return err
		}
		return a.printRows(cmd, rows)
	}
	source, err := identityTokenSource(cfg)
	if err != nil {
		return usageError{err: err}
	}
	client, err := a.dial(cfg.Portal, source)
	if err != nil {
		return fmt.Errorf("push: %w", portal.Classify(err))
	}
	defer func() { _ = client.Close() }()
	if opts.watch {
		return a.watchPush(cmd, client, targets, cfg, store, opts.debounce)
	}
	rows, err := a.pushAll(cmd.Context(), cmd, client, targets, cfg, store)
	if err != nil {
		return err
	}
	return a.printRows(cmd, rows)
}

// validate rejects a combination that would silently ignore one flag.
func (o *pushOpts) validate() error {
	if o.dryRun && o.watch {
		return errors.New("--dry-run and --watch cannot be combined")
	}
	if o.debounce < 0 {
		return fmt.Errorf("--debounce %s must not be negative", o.debounce)
	}
	return nil
}

// pushConfigFlags is the exact set the loader binds: binding the whole command
// would turn --root and --output into unknown config keys. The same flag objects
// are added to the command, so cobra parses them and the loader sees HasChanged.
func pushConfigFlags(o *pushOpts) *pflag.FlagSet {
	set := pflag.NewFlagSet("rbg-push", pflag.ContinueOnError)
	set.StringVar(&o.portalAddr, "portal", "", "portal gRPC address (env RBG_PORTAL)")
	set.StringVar(&o.identityURL, "identity-url", "", "identity service base URL (env RBG_IDENTITY_URL)")
	set.DurationVar(&o.timeout, "timeout", config.DefaultTimeout, "deadline for each push")
	return set
}

// targetsOf resolves what to push: the --root backlog when it was given, the
// registry otherwise. The root flag is read from the command because it is
// persistent, owned by the root command and not by this one.
func targetsOf(cmd *cobra.Command, cfg *config.Config) ([]target, error) {
	if cmd.Flags().Changed("root") {
		root, err := cmd.Flags().GetString("root")
		if err != nil {
			return nil, usageError{err: err}
		}
		return []target{{
			repoPath:   root,
			root:       root,
			visibility: portal.VisibilityFull,
		}}, nil
	}
	if len(cfg.Repos) == 0 {
		return nil, usageError{err: errors.New("no repos: add a [[repos]] entry to rbg.toml or pass --root")}
	}
	out := make([]target, 0, len(cfg.Repos))
	for _, r := range cfg.Repos {
		out = append(out, target{repoPath: r.Path, root: r.RootDir(), visibility: r.Visibility})
	}
	return out, nil
}

// identityTokenSource builds the portal's bearer token source from the
// configured identity service account. The token is cached and refreshed by the
// client module; no permanent static secret is sent.
//
//nolint:ireturn // returns the client module's token source interface
func identityTokenSource(cfg *config.Config) (portalclient.TokenSource, error) {
	clientID := strings.TrimSpace(cfg.IdentityClientID)
	clientSecret := strings.TrimSpace(cfg.IdentityClientSecret)
	if clientID == "" || clientSecret == "" {
		return nil, errors.New(
			"identity service-account credentials are required: set identity-client-id/secret " +
				"or RBG_IDENTITY_CLIENT_ID/_FILE and RBG_IDENTITY_CLIENT_SECRET/_FILE",
		)
	}
	baseURL := strings.TrimRight(strings.TrimSpace(cfg.IdentityURL), "/")
	if baseURL == "" {
		return nil, errors.New("identity-url is required: set identity-url or RBG_IDENTITY_URL")
	}
	source, err := portalclient.NewClientCredentialsSource(portalclient.ClientCredentialsConfig{
		TokenURL:     baseURL + "/oauth/token",
		ClientID:     clientID,
		ClientSecret: clientSecret,
	})
	if err != nil {
		return nil, fmt.Errorf("identity token source: %w", err)
	}

	return source, nil
}

// pushAll sends every target once, remembers each accepted fingerprint and
// returns one row per target in registry order.
func (a *app) pushAll(
	ctx context.Context,
	cmd *cobra.Command,
	client pusher,
	targets []target,
	cfg *config.Config,
	store *pushstate.Store,
) ([]pushRow, error) {
	rows := make([]pushRow, 0, len(targets))
	for _, t := range targets {
		row, err := pushOne(ctx, client, t, cfg.Timeout)
		if err != nil {
			return nil, err
		}
		if err := store.Remember(cfg.Portal, row.Project, row.fingerprint); err != nil {
			a.warnf(cmd, "push %s: %v (next dry run may say unknown)", t.repoPath, err)
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// pushOne builds one snapshot and sends it.
func pushOne(ctx context.Context, client pusher, t target, timeout time.Duration) (pushRow, error) {
	req, err := portal.Snapshot(ctx, t.root, t.visibility)
	if err != nil {
		return pushRow{}, backlog.Classify(err)
	}
	fingerprint, err := portal.Fingerprint(req)
	if err != nil {
		return pushRow{}, fmt.Errorf("fingerprint %s: %w", t.root, err)
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	resp, err := client.Push(ctx, req)
	if err != nil {
		return pushRow{}, fmt.Errorf("push %s: %w", t.repoPath, portal.Classify(err))
	}
	changed := resp.GetChanged()
	return pushRow{
		Repo:        t.repoPath,
		Project:     resp.GetProject().GetSlug(),
		Items:       len(req.GetItems()),
		Changed:     &changed,
		fingerprint: fingerprint,
	}, nil
}

// plan is the dry run: it builds the same snapshots and compares each against
// what this machine last pushed, without dialing or reading the token.
func plan(ctx context.Context, targets []target, store *pushstate.Store, portalAddr string) ([]pushRow, error) {
	rows := make([]pushRow, 0, len(targets))
	for _, t := range targets {
		req, err := portal.Snapshot(ctx, t.root, t.visibility)
		if err != nil {
			return nil, backlog.Classify(err)
		}
		fingerprint, err := portal.Fingerprint(req)
		if err != nil {
			return nil, fmt.Errorf("fingerprint %s: %w", t.root, err)
		}
		row := pushRow{
			Repo:    t.repoPath,
			Project: req.GetProject().GetSlug(),
			Items:   len(req.GetItems()),
		}
		last, ok, err := store.Fingerprint(portalAddr, row.Project)
		if err != nil {
			return nil, fmt.Errorf("read push state for %s: %w", row.Project, err)
		}
		if ok {
			changed := last != fingerprint
			row.Changed = &changed
		}
		rows = append(rows, row)
	}
	return rows, nil
}

// printRows renders the table, or JSON/YAML when the output flag asks for it.
func (a *app) printRows(cmd *cobra.Command, rows []pushRow) error {
	var renderErr error
	if err := a.printer.Print(cmd, rows, func(f *output.Formatter) {
		renderErr = output.Render(f, rows, pushTable)
	}); err != nil {
		return err
	}
	return renderErr
}

// warnf reports a problem that must not fail the command. A push the portal
// accepted already happened; losing its fingerprint only weakens the next dry
// run.
func (a *app) warnf(cmd *cobra.Command, format string, args ...any) {
	fmt.Fprintf(cmd.ErrOrStderr(), "rbg: warning: "+format+"\n", args...)
}

// changedCell is the table's view of a tri-state change.
func changedCell(changed *bool) string {
	if changed == nil {
		return "unknown"
	}
	return yesNo(*changed)
}
