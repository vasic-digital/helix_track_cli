module github.com/vasic-digital/helix_track_cli

go 1.23

// FOUNDATION NOTE (design-first kickoff):
// The dependencies below are the PLANNED direct dependencies for the CLI + TUI
// client. They are declared here as `require` lines to document intent, but the
// module has NOT been resolved yet — `go mod tidy` / `go build` have deliberately
// NOT been run (no go.sum is committed). Versions are the current stable majors
// and MUST be re-pinned by the first real build. Nothing here compiles yet.
//
// Command layer : spf13/cobra  (+ transitive spf13/pflag)
// TUI layer     : charmbracelet/bubbletea, charmbracelet/lipgloss, charmbracelet/bubbles
// Config        : spf13/viper OR gopkg.in/yaml.v3 (TBD — see docs/PLAN.md)
//
// require (
// 	github.com/spf13/cobra v1.8.1
// 	github.com/charmbracelet/bubbletea v1.1.1
// 	github.com/charmbracelet/lipgloss v0.13.0
// 	github.com/charmbracelet/bubbles v0.20.0
// 	gopkg.in/yaml.v3 v3.0.1
// )
