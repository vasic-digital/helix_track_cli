# helix_track_cli — CLI + TUI Specification

**Revision:** 1
**Last modified:** 2026-07-14T17:45:33Z
**Status:** foundation / design-first kickoff — **every command below is PLANNED, none implemented**

> ⚠️ This is a *design spec*, not documentation of working behaviour. Flag names,
> subcommands, and screens will be refined once the HelixTrack Core OpenAPI is
> available (see [`SCOPE.md`](SCOPE.md) flag (c)). Nothing here runs yet.

---

## 1. Invocation model

```
htcli <noun> <verb> [args] [flags]
htcli tui        # launch the interactive terminal UI
```

Binary name: **`htcli`**. Noun/verb command structure (Cobra), machine-friendly
output for scripting, and an interactive TUI for humans.

## 2. Persistent (global) flags

| Flag | Default | Purpose |
|---|---|---|
| `--server <url>` | from config | HelixTrack Core base URL (overrides config) |
| `--config <path>` | `~/.config/helix_track_cli/config.yaml` | config file path |
| `--output <fmt>` | `table` | output format: `table` \| `json` \| `yaml` |
| `--no-color` | `false` | disable ANSI colour |
| `--quiet` / `-q` | `false` | suppress non-essential output |
| `--verbose` / `-v` | `false` | verbose / debug logging |

## 3. Command tree (PLANNED)

### 3.1 `auth` — authentication

| Command | Description |
|---|---|
| `htcli auth login [--server URL] [--token TOKEN]` | authenticate against a Core instance; store credentials |
| `htcli auth logout` | clear stored credentials for the active server |
| `htcli auth whoami` | show the currently authenticated user + server |
| `htcli auth status` | show auth state for all configured servers |

### 3.2 `config` — client configuration

| Command | Description |
|---|---|
| `htcli config init` | scaffold `~/.config/helix_track_cli/config.yaml` |
| `htcli config get <key>` | read a config value |
| `htcli config set <key> <value>` | write a config value |
| `htcli config list` | dump the effective config |
| `htcli config path` | print the resolved config file path |

### 3.3 `project` — projects

| Command | Description |
|---|---|
| `htcli project list` | list projects |
| `htcli project view <KEY>` | show project details |

### 3.4 `board` — boards

| Command | Description |
|---|---|
| `htcli board list [--project KEY]` | list boards |
| `htcli board view <BOARD>` | show a board (columns + issue counts) |

### 3.5 `issue` — issues / tickets (the core surface)

| Command | Description |
|---|---|
| `htcli issue list [--board B] [--project K] [--status S] [--assignee U] [--label L]` | list issues with filters |
| `htcli issue view <ID>` | show one issue (fields, comments, history) |
| `htcli issue create --project K --type T --title "..." [--description ...] [--assignee U] [--label L]...` | create an issue |
| `htcli issue edit <ID> [--title ...] [--description ...] [--field k=v]...` | edit issue fields |
| `htcli issue transition <ID> --to <STATE>` | move an issue through its workflow |
| `htcli issue assign <ID> --to <USER>` | assign (or `--unassign`) |
| `htcli issue comment <ID> --body "..."` | add a comment (`--list` to read) |
| `htcli issue label <ID> --add L --remove L` | manage labels |

### 3.6 `sprint` — sprints / backlog

| Command | Description |
|---|---|
| `htcli sprint list [--board B]` | list sprints |
| `htcli sprint view <ID>` | show a sprint + its issues |
| `htcli sprint backlog [--board B]` | show the backlog |
| `htcli sprint add <SPRINT> <ISSUE>...` | move issue(s) into a sprint |

### 3.7 `search` — JQL-equivalent query

| Command | Description |
|---|---|
| `htcli search "<query>"` | run a HelixTrack-query-language search over issues |
| `htcli search --board B --status S ...` | structured-flag search (sugar over the query language) |

> The exact query grammar depends on Core's search API (see [`SCOPE.md`](SCOPE.md)
> flag (c)) — treated as JQL-equivalent for now.

### 3.8 `workflow` — workflows (read)

| Command | Description |
|---|---|
| `htcli workflow list [--project K]` | list workflows |
| `htcli workflow view <ID>` | show states + allowed transitions |

### 3.9 `tui` — interactive terminal UI

| Command | Description |
|---|---|
| `htcli tui [--board B]` | launch the Bubble Tea TUI (see §4) |

### 3.10 `version`

| Command | Description |
|---|---|
| `htcli version` | print version, commit, build date |

### 3.11 ROADMAP commands (deferred — see [`SCOPE.md`](SCOPE.md) §4)

| Command | Description |
|---|---|
| `htcli chat ...` | HelixTrack built-in chat (ROADMAP) |
| `htcli translate ...` | AI-translation feature (ROADMAP) |
| `htcli docs` | (developer) generate man pages + Markdown reference (hidden) |

## 4. TUI screen map (Bubble Tea + Lip Gloss) — PLANNED

```
┌─ Board / Kanban view ──────────────────────────────────────────────┐
│  columns = workflow states; cards = issues; keyboard-navigable      │
│  [enter] open issue detail   [n] new issue   [/] search palette     │
└─────────────────────────────────────────────────────────────────────┘
        │ enter                         │ /
        ▼                               ▼
┌─ Issue detail ───────────┐   ┌─ Search palette ─────────────────────┐
│ fields, comments, history│   │ live query → results list            │
│ [t] transition [a] assign│   │ [enter] jump to issue                │
│ [c] comment  [e] edit    │   └───────────────────────────────────────┘
└──────────────────────────┘
┌─ Issue list ─────────────────────────────────────────────────────────┐
│ flat filterable list (alternative to the board); same actions         │
└───────────────────────────────────────────────────────────────────────┘
```

### 4.1 Screens

| Screen | Purpose |
|---|---|
| **Board / Kanban** | columns per workflow state; cards per issue; primary landing view |
| **Issue list** | flat, filterable list alternative to the board |
| **Issue detail** | fields + comments + history; inline actions |
| **Search palette** | modal live-query overlay; jump-to-issue |

### 4.2 Keybindings (PLANNED)

| Key | Action | Context |
|---|---|---|
| `↑ ↓ ← →` / `h j k l` | navigate | all |
| `enter` | open / select | all |
| `esc` | back / close overlay | all |
| `/` | open search palette | board, list |
| `n` | new issue | board, list |
| `e` | edit issue | detail |
| `t` | transition issue | detail, board |
| `a` | assign issue | detail, board |
| `c` | comment | detail |
| `r` | refresh from server | all |
| `?` | help overlay | all |
| `q` / `ctrl+c` | quit | all |

## 5. Output & scripting contract (PLANNED)

- `--output json` / `--output yaml` emit stable, parseable structures for
  scripting; `table` is the human default.
- Exit codes: `0` success; non-zero on error (specific codes to be defined so
  scripts can branch on auth-failure vs not-found vs network error).
- All destructive verbs (`transition`, `assign`, `edit`, `label`) print the
  resulting state so a pipeline can confirm the effect.

## 6. Config file shape (PLANNED)

```yaml
# ~/.config/helix_track_cli/config.yaml  (PLANNED shape — subject to Core API)
current_server: work
servers:
  work:
    url: https://helixtrack.example.org
    # token stored here or in an OS keyring (TBD — see PLAN.md, security)
output: table
color: true
cache:
  enabled: true
  ttl: 5m
```

> The concrete schema depends on Core's auth scheme (see [`SCOPE.md`](SCOPE.md)
> flag (c)); this is the intended shape, not a finalised contract.
