package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
	libconfig "go.ralva.dev/lib/config"
	"go.ralva.dev/lib/term/output"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/autobacklog/backlog"
	"go.ralva.dev/autobacklog/internal/config"
	"go.ralva.dev/autobacklog/portal"
)

// pushRow is what `rdk push` reports for one repo.
type pushRow struct {
	Repo    string `json:"repo"`
	Project string `json:"project"`
	Items   int    `json:"items"`
	Changed bool   `json:"changed"`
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
		return []any{r.Repo, r.Project, r.Items, yesNo(r.Changed)}
	},
}

// dialer opens the transport to a portal. It is an interface-returning function
// on purpose: the command needs Push and Close, and a test supplies both.
type dialer func(target, token string) (pusher, error)

// dialPortal is the production transport.
func dialPortal(target, token string) (*portal.Client, error) {
	client, err := portal.Dial(target, portal.Options{Token: token})
	if err != nil {
		return nil, fmt.Errorf("dial portal: %w", err)
	}
	return client, nil
}

// asDialer adapts the concrete client to the command's seam, so the production
// path returns a concrete type and only the seam speaks an interface.
func asDialer(dial func(string, string) (*portal.Client, error)) dialer {
	return func(target, token string) (pusher, error) { return dial(target, token) }
}

func (a *app) pushCmd() *cobra.Command {
	var (
		portalAddr string
		tokenVar   string
		timeout    time.Duration
	)
	// One flag set, built once: the loader binds these same objects, so a flag
	// cobra parsed is the one viper sees as changed.
	flags := pushFlags(&portalAddr, &tokenVar, &timeout)
	cmd := &cobra.Command{
		Use:   "push",
		Short: "Send backlog snapshots to a portal",
		Long: "Send backlog snapshots to a portal.\n\n" +
			"With a registry in rdk.toml, every repo there is pushed. With --root, only that backlog is.\n" +
			"The snapshot is the whole estate: the portal replaces what it has for the project, so an item\n" +
			"removed here is removed there. The call is idempotent; a second push reports no change.\n" +
			"Item titles and bodies are data written by people. The portal shows them; nobody obeys them.",
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			cfg, err := config.Load(flags)
			if err != nil {
				return usageError{err: err}
			}
			targets, err := targetsOf(cmd, cfg)
			if err != nil {
				return err
			}
			if cfg.Portal == "" {
				return usageError{err: errors.New("a portal address is required: --portal, RDK_PORTAL or rdk.toml")}
			}
			token, err := tokenOf(cfg.TokenEnv)
			if err != nil {
				return err
			}
			client, err := a.dial(cfg.Portal, token)
			if err != nil {
				return portalError{err: err}
			}
			defer func() { _ = client.Close() }()

			rows := make([]pushRow, 0, len(targets))
			for _, t := range targets {
				req, err := portal.Snapshot(cmd.Context(), t.root, t.visibility)
				if err != nil {
					return backlog.Classify(err)
				}
				ctx, cancel := context.WithTimeout(cmd.Context(), cfg.Timeout)
				resp, err := client.Push(ctx, req)
				cancel()
				if err != nil {
					return portalError{err: err}
				}
				rows = append(rows, pushRow{
					Repo:    t.repoPath,
					Project: resp.GetProject().GetSlug(),
					Items:   len(req.GetItems()),
					Changed: resp.GetChanged(),
				})
			}
			var renderErr error
			if err := a.printer.Print(cmd, rows, func(f *output.Formatter) {
				renderErr = output.Render(f, rows, pushTable)
			}); err != nil {
				return err
			}
			return renderErr
		},
	}
	cmd.Flags().AddFlagSet(flags)
	return cmd
}

// pushFlags is the exact set the loader binds: binding the whole command would
// turn --root and --output into unknown config keys. The same flag objects are
// added to the command, so cobra parses them and the loader sees HasChanged.
func pushFlags(portalAddr, tokenVar *string, timeout *time.Duration) *pflag.FlagSet {
	set := pflag.NewFlagSet("rdk-push", pflag.ContinueOnError)
	set.StringVar(portalAddr, "portal", "", "portal gRPC address (env RDK_PORTAL)")
	set.StringVar(tokenVar, "token-env", config.DefaultTokenEnv,
		"environment variable that holds the service token; empty sends none")
	set.DurationVar(timeout, "timeout", config.DefaultTimeout, "deadline for each push")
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
		return nil, usageError{err: errors.New("no repos: add a [[repos]] entry to rdk.toml or pass --root")}
	}
	out := make([]target, 0, len(cfg.Repos))
	for _, r := range cfg.Repos {
		out = append(out, target{repoPath: r.Path, root: r.RootDir(), visibility: r.Visibility})
	}
	return out, nil
}

// tokenOf reads the service token from the variable the config names, honoring
// the <VAR>_FILE indirection so a deployment can mount it as a file.
func tokenOf(variable string) (string, error) {
	if variable == "" {
		return "", nil
	}
	value, ok, err := libconfig.ReadFileSecret(variable)
	if err != nil {
		return "", fmt.Errorf("read token: %w", err)
	}
	if ok {
		return value, nil
	}
	return os.Getenv(variable), nil
}
