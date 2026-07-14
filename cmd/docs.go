// Package cmd — `htcli docs` placeholder.
//
// FOUNDATION STATUS: placeholder only. This will become a hidden/developer
// command that generates man pages and Markdown reference docs from the Cobra
// command tree (via spf13/cobra/doc) for the DOCS epic in docs/PLAN.md. It is
// stubbed out here to document the intent; it is NOT wired into rootCmd yet and
// does NOT build (its dependency graph is unresolved by design).
//
// DO NOT build this yet.
package cmd

// PLANNED: `htcli docs` — generate CLI reference documentation.
//
// import (
// 	"github.com/spf13/cobra"
// 	"github.com/spf13/cobra/doc"
// )
//
// var docsOutDir string
//
// var docsCmd = &cobra.Command{
// 	Use:    "docs",
// 	Short:  "Generate CLI reference docs (man pages + Markdown)",
// 	Hidden: true, // developer-facing, not part of the end-user surface
// 	RunE: func(cmd *cobra.Command, args []string) error {
// 		// return doc.GenMarkdownTree(rootCmd, docsOutDir)
// 		return nil
// 	},
// }
//
// func init() {
// 	docsCmd.Flags().StringVar(&docsOutDir, "out", "./docs/reference", "output directory")
// 	rootCmd.AddCommand(docsCmd)
// }
