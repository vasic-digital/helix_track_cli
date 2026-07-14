# helix_track_cli

**Revision:** 1
**Last modified:** 2026-07-14T17:45:33Z
**Status:** foundation / design-first kickoff — **no functional code yet**

> ⚠️ **Honest status (anti-bluff):** This repository is a *foundation*. It
> contains design documents, a command-surface specification, a test matrix,
> a roadmap, and compilable-*later* Go skeleton stubs. **Nothing here builds a
> working client yet, and no command listed below is implemented.** Every
> capability is marked `PLANNED` / `ROADMAP` until it ships with real code and
> real tests. Do not treat any example as working today.

---

## What it is

`helix_track_cli` is the **command-line (CLI) and terminal-UI (TUI) client for
[HelixTrack](https://github.com/Helix-Track)** — "the open-source JIRA
alternative for the free world."

HelixTrack already has clients for **Web, Desktop, Android, iOS, Aurora OS, and
Harmony OS**, but there is **no CLI or TUI client**. This repository fills that
gap: a keyboard-driven, scriptable client for HelixTrack Core's REST API, usable
straight from a terminal and pipeable into shell automation.

- **Command layer:** Go + [Cobra](https://github.com/spf13/cobra).
- **TUI layer:** [Charmbracelet Bubble Tea](https://github.com/charmbracelet/bubbletea)
  + [Lip Gloss](https://github.com/charmbracelet/lipgloss) — keyboard-driven
  board / issue views.
- **Domain (JIRA-alternative):** projects/boards, issues/tickets (list, view,
  create, edit, transition, assign, comment, label), sprints/backlog, search
  (JQL-equivalent), workflows. HelixTrack's built-in **chat + AI-translation**
  are treated as **ROADMAP** for the CLI MVP.
- **Auth:** API token / login against HelixTrack Core; config file at
  `~/.config/helix_track_cli/config.yaml`; optional offline cache.

## Relationship to HelixTrack

| Piece | Repo (org) | Role |
|---|---|---|
| Core backend | [`Helix-Track/Core`](https://github.com/Helix-Track/Core) (`htCore`, Go) | The REST API this CLI talks to |
| Wrapper | [`Helix-Track/Everything`](https://github.com/Helix-Track/Everything) | Meta / umbrella repo |
| Web / Desktop / Android / iOS / Aurora / Harmony clients | `Helix-Track/*` | Existing GUI clients |
| **CLI + TUI client** | **this repo** | **The missing terminal client** |

> **Note (org placement — operator-clarification flag):** this repo currently
> lives under the **`vasic-digital`** org per operator instruction, while the
> other HelixTrack clients live under the **`Helix-Track`** org (PascalCase,
> mostly private). See [`docs/SCOPE.md`](docs/SCOPE.md) → *Operator-clarification
> flags* for the open questions on org placement, module path, the Core API
> base/auth scheme, and chat/AI scope.

## Documentation

| Doc | Contents |
|---|---|
| [`docs/SCOPE.md`](docs/SCOPE.md) | Determined scope, the evidence it rests on, and operator-clarification flags |
| [`docs/CLI_SPEC.md`](docs/CLI_SPEC.md) | Full planned Cobra command tree + Bubble Tea TUI screen map + keybindings |
| [`docs/TEST_MATRIX.md`](docs/TEST_MATRIX.md) | Full test-type matrix (unit → integration → e2e → contract → TUI snapshot → fuzz → stress), all `PLANNED` |
| [`docs/PLAN.md`](docs/PLAN.md) | Tracked follow-on plan (BUILD / DEPLOY / DOCS / TEST epics) — tracker seed |

## Planned usage (⚠️ PLANNED — none of this runs yet)

```console
# PLANNED — authenticate against a HelixTrack Core instance
$ htcli auth login --server https://helixtrack.example.org

# PLANNED — list issues on a board
$ htcli issue list --board ENG --status "In Progress"

# PLANNED — view one issue
$ htcli issue view ENG-142

# PLANNED — create an issue
$ htcli issue create --project ENG --type bug --title "Login 500s on empty body"

# PLANNED — transition + assign
$ htcli issue transition ENG-142 --to "Done"
$ htcli issue assign ENG-142 --to alice

# PLANNED — launch the keyboard-driven TUI board
$ htcli tui
```

The exact command surface is specified in [`docs/CLI_SPEC.md`](docs/CLI_SPEC.md).

## Design system alignment

The TUI colour theme **should** align with the shared **OpenDesign
`design_system`** green-brand where reasonable — i.e. a Lip Gloss palette that
*mirrors* the design_system accent. This repository **references** that system;
it does **not** vendor it. Concrete token values are **TBD** and tracked in
[`docs/PLAN.md`](docs/PLAN.md) (DOCS/DESIGN epic) until confirmed.

## Distribution (PLANNED)

- Single static Go binary via [goreleaser](https://goreleaser.com/).
- Later: Homebrew / Scoop / apt / AUR packages.

See [`docs/PLAN.md`](docs/PLAN.md) → *BUILD* and *DEPLOY / DISTRIBUTION* epics.

## Contributing

This is an early foundation. Before writing functional code, read
[`docs/SCOPE.md`](docs/SCOPE.md), [`docs/CLI_SPEC.md`](docs/CLI_SPEC.md), and
[`docs/PLAN.md`](docs/PLAN.md). Contributions that turn a `PLANNED` item into a
shipped, tested one are the point of the plan.

## License

[Apache License 2.0](LICENSE).
