# helix_track_cli — Scope

**Revision:** 1
**Last modified:** 2026-07-14T17:45:33Z
**Status:** foundation / design-first kickoff

---

## 1. What this repository is

`helix_track_cli` is a **Go command-line (CLI) + terminal-UI (TUI) client** for
**HelixTrack Core's REST API**. It is a *foundation*: this repository ships
design docs, a command-surface spec, a test matrix, a roadmap, and compilable-
later skeleton stubs. **No functional client code exists yet.** Everything below
that describes behaviour is `PLANNED` / `ROADMAP`.

## 2. The evidence this scope rests on

The scope is grounded in the observable state of the **HelixTrack** project — it
is **not** invented:

- **HelixTrack** positions itself as *"the open-source JIRA alternative for the
  free world."*
- The GitHub org **`Helix-Track`** contains:
  - **`Helix-Track/Core`** — the Go backend (`htCore`) exposing the REST API.
  - **`Helix-Track/Everything`** — the umbrella / wrapper repo.
- HelixTrack already ships clients for **Web, Desktop, Android, iOS, Aurora OS,
  and Harmony OS**.
- **There is NO CLI or TUI client.** This repository exists to fill exactly that
  gap — a terminal-native, scriptable client.

Because HelixTrack is a JIRA alternative, the CLI's domain mirrors JIRA-style
issue tracking: projects/boards, issues/tickets, sprints/backlog, search
(JQL-equivalent), workflows, and — as a later addition — HelixTrack's built-in
chat and AI-translation features.

## 3. In scope for the MVP (all PLANNED)

- **Auth** against HelixTrack Core: API token / login; config file at
  `~/.config/helix_track_cli/config.yaml`; optional offline cache.
- **Projects / boards:** list, view.
- **Issues / tickets:** list, view, create, edit, transition, assign, comment,
  label.
- **Sprints / backlog:** list, view, manage membership.
- **Search:** a JQL-equivalent query surface over Core's search API.
- **Workflows:** inspect states + allowed transitions.
- **TUI:** a keyboard-driven board/kanban view, issue list, issue detail, and a
  search palette (Bubble Tea + Lip Gloss).

See [`CLI_SPEC.md`](CLI_SPEC.md) for the exact command tree and TUI screen map.

## 4. Explicitly ROADMAP (deferred beyond MVP)

- **Chat** — HelixTrack has a built-in chat feature; a CLI/TUI chat surface is
  deferred.
- **AI-translation** — HelixTrack's AI-translation feature is deferred.
- **Package-manager distribution** (Homebrew / Scoop / apt / AUR) — the MVP ships
  a single static binary via goreleaser first.

## 5. Technology choices

| Concern | Choice | Notes |
|---|---|---|
| Language | Go (1.23) | matches HelixTrack Core (`htCore`) |
| Command layer | [Cobra](https://github.com/spf13/cobra) | de-facto Go CLI framework |
| TUI layer | [Bubble Tea](https://github.com/charmbracelet/bubbletea) + [Lip Gloss](https://github.com/charmbracelet/lipgloss) + [Bubbles](https://github.com/charmbracelet/bubbles) | keyboard-driven views |
| Config | YAML at `~/.config/helix_track_cli/config.yaml` | loader lib (viper vs yaml.v3) **TBD** |
| Distribution | [goreleaser](https://goreleaser.com/) single static binary | package managers later |

## 6. Design-system alignment

The TUI colour theme **should** align with the shared **OpenDesign
`design_system`** green-brand where reasonable — i.e. a Lip Gloss palette that
*mirrors* the design_system accent. This repository **references** design_system;
it does **NOT** vendor it. **Concrete token/colour values are `TBD`** and must be
confirmed before the TUI theme is finalised (tracked in [`PLAN.md`](PLAN.md)).

## 7. Non-goals

- Not a replacement for the HelixTrack GUI clients — it is a *complement* for
  terminal / scripting / automation workflows.
- Not a re-implementation of HelixTrack Core — it is purely a client of Core's
  REST API.
- No Firebase / analytics SDK — see [`PLAN.md`](PLAN.md) (Firebase is for the
  websites, not a CLI).

---

## 8. Operator-clarification flags (OPEN — answers needed)

These are unresolved decisions surfaced to the operator. They are `TBD` in this
foundation and MUST be answered before the corresponding work proceeds. **No
placeholder was invented for any of them.**

| # | Flag | Detail | Current state |
|---|---|---|---|
| **(a)** | **Org placement** | This repo landed under **`vasic-digital`** per operator instruction. The other HelixTrack clients live under the **`Helix-Track`** org (e.g. `Web-Client`, `Desktop-Client`, PascalCase) and are **mostly PRIVATE**. Should this instead be **`Helix-Track/CLI-Client`** and/or private to match the other clients? | **TBD — operator decision** |
| **(b)** | **Go module path** | Currently `github.com/vasic-digital/helix_track_cli`. Confirm this is the intended import path (it must match the final org/repo placement from flag (a), or the module path will need to change before first release). | **TBD — confirm** |
| **(c)** | **HelixTrack Core API base + auth scheme** | The exact REST API base URL, endpoint shapes, and auth scheme (API token? OAuth? session?) are **not yet known** — they require the Core OpenAPI spec (from `Helix-Track/Core`, which is private). The CLI's HTTP client + contract tests cannot be written without it. | **TBD — needs Core OpenAPI** |
| **(d)** | **Chat / AI-translation in MVP?** | HelixTrack has built-in chat + AI-translation. This scope defers both to ROADMAP. Confirm whether the CLI MVP should instead include them from the start. | **TBD — confirm defer vs include** |

> Until (a)–(d) are answered, the module path, the API client, the contract-test
> suite, and the final feature list remain provisional.
