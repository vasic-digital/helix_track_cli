// Package cmd holds the Cobra command tree for htcli, the HelixTrack CLI + TUI
// client.
//
// FOUNDATION STATUS: skeleton only. The command definitions below are the
// compilable-LATER shape of the root command. They import spf13/cobra, which is
// declared (commented) in go.mod but NOT yet resolved — so this package does not
// build yet, by design. See docs/CLI_SPEC.md for the full planned noun/verb
// command tree (issue, project, board, sprint, search, auth, config, tui).
//
// DO NOT build this yet.
package cmd

import (
	"github.com/spf13/cobra"
)

// rootCmd is the base `htcli` command. Subcommands (issue, project, board,
// sprint, search, auth, config, tui) will be attached in their own files under
// this package as they are implemented — see docs/CLI_SPEC.md.
var rootCmd = &cobra.Command{
	Use:   "htcli",
	Short: "HelixTrack CLI + TUI client (foundation — not yet implemented)",
	Long: `htcli is the command-line and terminal-UI client for HelixTrack,
the open-source JIRA alternative.

FOUNDATION: no subcommands are implemented yet. See docs/CLI_SPEC.md for the
planned command surface and docs/PLAN.md for the roadmap.`,
	// SilenceUsage/SilenceErrors and the RunE wiring will be added as real
	// subcommands land. For now the root command intentionally does nothing.
	RunE: func(cmd *cobra.Command, args []string) error {
		return cmd.Help()
	},
}

// Execute runs the root command. main() will call this once the command tree is
// implemented (see main.go for the delegation note).
func Execute() {
	cobra.CheckErr(rootCmd.Execute())
}

func init() {
	// PLANNED persistent flags shared by all subcommands:
	//   --server   HelixTrack Core base URL (overrides config)
	//   --config   path to config file (default ~/.config/helix_track_cli/config.yaml)
	//   --output   output format: table | json | yaml
	//   --no-color disable ANSI colour
	//
	// rootCmd.PersistentFlags().String("server", "", "HelixTrack Core base URL")
	// rootCmd.PersistentFlags().String("config", "", "config file path")
	// rootCmd.PersistentFlags().String("output", "table", "output format: table|json|yaml")
	// rootCmd.PersistentFlags().Bool("no-color", false, "disable ANSI colour output")
}
