// Command htcli is the command-line + terminal-UI (TUI) client for HelixTrack —
// the open-source JIRA alternative.
//
// FOUNDATION STATUS: this is a design-first kickoff. NOTHING here is implemented
// yet. This entrypoint is intentionally a self-contained stub that prints a
// "not yet implemented" notice. It does NOT import the cmd package or any third-
// party dependency, so it does not require module resolution to reason about.
//
// When functional code lands, this main() will delegate to the Cobra root
// command instead of printing the notice, i.e.:
//
//	import "github.com/vasic-digital/helix_track_cli/cmd"
//	func main() { cmd.Execute() }
//
// See cmd/root.go for the (compilable-later) Cobra skeleton and docs/CLI_SPEC.md
// for the full planned command surface.
//
// DO NOT build this yet — the dependency graph in go.mod has not been resolved.
package main

import (
	"fmt"
	"os"
)

// Version is a placeholder; the real value will be injected at build time via
// -ldflags by the goreleaser pipeline (see docs/PLAN.md, BUILD epic).
const Version = "0.0.0-foundation"

func main() {
	fmt.Fprintln(os.Stderr, "helix_track_cli (htcli) "+Version)
	fmt.Fprintln(os.Stderr, "FOUNDATION — not yet implemented.")
	fmt.Fprintln(os.Stderr, "This is a design-first kickoff. No commands work yet.")
	fmt.Fprintln(os.Stderr, "See docs/CLI_SPEC.md for the planned command surface,")
	fmt.Fprintln(os.Stderr, "and docs/PLAN.md for the implementation roadmap.")
	os.Exit(0)
}
