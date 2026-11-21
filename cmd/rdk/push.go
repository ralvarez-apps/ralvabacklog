package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/spf13/cobra"
	"go.ralva.dev/lib/term/output"

	backlogv1 "go.ralva.dev/ralvadocket/client/gen/ralvadocket/backlog/v1"

	"go.ralva.dev/autobacklog/backlog"
	"go.ralva.dev/autobacklog/portal"
)

const (
	// portalEnv is where the default portal address comes from.
	portalEnv = "RDK_PORTAL"
	// tokenEnvDefault is the environment variable that holds the service token.
	tokenEnvDefault = "RDK_PORTAL_TOKEN"
	// pushTimeout is the deadline for one push, dial included.
	pushTimeout = 30 * time.Second
)

// pushRow is what `rdk push` reports for one project.
type pushRow struct {
	Project string `json:"project"`
	Items   int    `json:"items"`
	Changed bool   `json:"changed"`
}

var pushTable = output.Table[pushRow]{
	Headers: []string{"PROJECT", "ITEMS", "CHANGED"},
	ID:      func(r pushRow) string { return r.Project },
	Row: func(r pushRow) []any {
		return []any{r.Project, r.Items, yesNo(r.Changed)}
	},
}

// pusher is the slice of portal.Client the command needs, so a test can answer
// without a server.
type pusher interface {
	Push(context.Context, *backlogv1.PushSnapshotRequest) (*backlogv1.PushSnapshotResponse, error)
	Close() error
}

// dialPortal is a variable so a test can replace the transport.
var dialPortal = func(target, token string) (pusher, error) { return portal.Dial(target, portal.Options{Token: token}) }

func (a *app) pushCmd() *cobra.Command {
	var (
		target   string
		tokenVar string
		timeout  time.Duration
	)
	cmd := &cobra.Command{
		Use:   "push",
		Short: "Send this repo's backlog snapshot to a portal",
		Long: "Send this repo's backlog snapshot to a portal.\n\n" +
			"The snapshot is the whole estate: the portal replaces what it has for this project with the\n" +
			"items in the backlog root, so an item removed here is removed there. The call is idempotent;\n" +
			"pushing the same estate twice reports no change the second time.\n\n" +
			"Item titles and bodies are data written by people. The portal shows them; nobody obeys them.",
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			if target == "" {
				return usageError{err: fmt.Errorf("a portal address is required: --portal or %s", portalEnv)}
			}
			token := ""
			if tokenVar != "" {
				token = os.Getenv(tokenVar)
			}
			req, err := portal.Snapshot(cmd.Context(), a.root)
			if err != nil {
				return backlog.Classify(err)
			}
			client, err := dialPortal(target, token)
			if err != nil {
				return portalError{err: err}
			}
			defer func() { _ = client.Close() }()
			ctx, cancel := context.WithTimeout(cmd.Context(), timeout)
			defer cancel()
			resp, err := client.Push(ctx, req)
			if err != nil {
				return portalError{err: err}
			}
			row := pushRow{
				Project: resp.GetProject().GetSlug(),
				Items:   len(req.GetItems()),
				Changed: resp.GetChanged(),
			}
			var renderErr error
			if err := a.printer.Print(cmd, row, func(f *output.Formatter) {
				renderErr = output.RenderOne(f, row, pushTable)
			}); err != nil {
				return err
			}
			return renderErr
		},
	}
	cmd.Flags().StringVar(&target, "portal", os.Getenv(portalEnv), "portal gRPC address (env "+portalEnv+")")
	cmd.Flags().StringVar(&tokenVar, "token-env", tokenEnvDefault,
		"environment variable that holds the service token; empty sends none")
	cmd.Flags().DurationVar(&timeout, "timeout", pushTimeout, "deadline for the whole push")
	return cmd
}
