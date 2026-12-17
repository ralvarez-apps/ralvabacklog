package cli

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"strings"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"

	"go.ralva.dev/lib/mcpserver/clientconfig"

	rbgmcp "go.ralva.dev/ralvabacklog/internal/mcp"
)

// mcpCmd serves the backlog over MCP, or writes the server into a client's
// config. The server code lives in internal/mcp/; this file is the entry point,
// the same way `rsk mcp` is the entry point of the rsk server.
func (a *app) mcpCmd() *cobra.Command {
	var readOnly bool
	cmd := &cobra.Command{
		Use:   mcpCommandName,
		Short: "Serve the backlog over MCP on stdio",
		Long: `Serve the backlog over the Model Context Protocol on stdio.

An MCP client such as Claude Code or OpenCode launches it; stdin and stdout
carry JSON-RPC, so every log line goes to stderr. The root is the backlog of
the directory the client starts it in (or --root / RBG_ROOT).

With --read-only only the tools that read the backlog are registered.

To write the server into a client's project config, use 'rbg mcp install'.`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			return a.serveMCP(cmd.Context(), readOnly)
		},
	}
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "register only the read tools")
	cmd.AddCommand(a.mcpInstallCmd())
	return cmd
}

// serveMCP runs the server until the process is interrupted.
func (a *app) serveMCP(ctx context.Context, readOnly bool) error {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	srv, err := rbgmcp.NewServer(rbgmcp.Options{Root: a.root, ReadOnly: readOnly, Logger: logger})
	if err != nil {
		return err
	}

	ctx, stop := signal.NotifyContext(ctx, os.Interrupt)
	defer stop()
	if err = srv.SDK().Run(ctx, &sdk.StdioTransport{}); err != nil {
		return fmt.Errorf("serve mcp: %w", err)
	}
	return nil
}

// mcpInstallCmd writes the server into .mcp.json and/or opencode.json.
func (a *app) mcpInstallCmd() *cobra.Command {
	var (
		tools    string
		name     string
		readOnly bool
	)
	cmd := &cobra.Command{
		Use:   "install",
		Short: "Write the server into the project's Claude Code and OpenCode configs",
		Long: `Write the rbg MCP server into the project config the clients read:
.mcp.json for Claude Code (under "mcpServers") and opencode.json for OpenCode
(under "mcp"). Other servers and keys are preserved, and running it twice
changes nothing.

--for picks the target (claude-code, opencode or all, the default); --read-only
registers the server with --read-only; --name changes the key it is registered
under (rbg by default).`,
		Args: usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			dir, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("get working directory: %w", err)
			}
			paths, err := clientconfig.Install(dir, clientTools(tools), clientconfig.Server{
				Name: name, Command: serverCommand(readOnly),
			})
			if err != nil {
				return usageError{err: err}
			}
			fmt.Fprintf(cmd.OutOrStdout(), "registered the rbg MCP server (%s)\n", strings.Join(paths, ", "))
			return nil
		},
	}
	cmd.Flags().StringVar(&tools, "for", "all", "tools to configure: claude-code, opencode or all")
	cmd.Flags().StringVar(&name, "name", commandName, "key the server is registered under")
	cmd.Flags().BoolVar(&readOnly, "read-only", false, "register the server with --read-only")
	return cmd
}

// clientTools maps --for to the configs to write; an unknown value means both,
// as the flag's help says.
func clientTools(forFlag string) []clientconfig.Tool {
	switch forFlag {
	case string(clientconfig.ClaudeCode):
		return []clientconfig.Tool{clientconfig.ClaudeCode}
	case string(clientconfig.OpenCode):
		return []clientconfig.Tool{clientconfig.OpenCode}
	default:
		return []clientconfig.Tool{clientconfig.ClaudeCode, clientconfig.OpenCode}
	}
}

// serverCommand is the command a client runs to start this server.
func serverCommand(readOnly bool) []string {
	if readOnly {
		return []string{commandName, mcpCommandName, "--read-only"}
	}
	return []string{commandName, mcpCommandName}
}
