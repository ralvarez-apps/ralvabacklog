package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"go.ralva.dev/lib/term/output"

	"go.ralva.dev/ralvabacklog/internal/hooks"
)

func (a *app) hookCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "hook",
		Short: "Inspect generic pre- and post-mutation hooks",
	}
	cmd.AddCommand(a.hookListCmd())

	return cmd
}

func (a *app) hookListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List configured global and repository hooks (honors RBG_NO_HOOKS)",
		Args:  usageArgs(cobra.NoArgs),
		RunE: func(cmd *cobra.Command, _ []string) error {
			specs, err := a.hooks.Load(a.root)
			if err != nil {
				return fmt.Errorf("load hooks: %w", err)
			}
			if hooks.Disabled() {
				_, _ = fmt.Fprintf(cmd.ErrOrStderr(), "rbg: hooks disabled via %s\n", hooks.EnvNoHooks)
			}
			if specs == nil {
				specs = []hooks.Spec{}
			}
			tbl := output.Table[hooks.Spec]{
				Headers: []string{"NAME", "PHASE", "SOURCE", "OPS", "COMMAND"},
				ID:      func(s hooks.Spec) string { return s.Name },
				Row: func(s hooks.Spec) []any {
					ops := "*"
					if len(s.Ops) > 0 {
						ops = strings.Join(s.Ops, ",")
					}
					return []any{s.Name, string(s.Phase), s.Source, ops, strings.Join(s.Command, " ")}
				},
			}
			var renderErr error
			if err := a.printer.Print(cmd, specs, func(f *output.Formatter) {
				renderErr = output.Render(f, specs, tbl)
			}); err != nil {
				return err
			}

			return renderErr
		},
	}
}
