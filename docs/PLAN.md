# helix_track_cli — Plan (tracker seed)

**Revision:** 1
**Last modified:** 2026-07-14T17:45:33Z
**Status:** foundation / design-first kickoff

> This is the follow-on plan for turning the foundation into a working, tested,
> distributed client. It is enumerated as checkboxes so it can seed a real
> tracker (issues/tickets) later. Nothing here is done; every item is open.

---

## Epic 0 — Foundation (this commit)

- [x] Repo scaffold: LICENSE (Apache-2.0), README, .gitignore, go.mod, main stub, cmd skeleton
- [x] `docs/SCOPE.md` — determined scope + evidence + operator-clarification flags
- [x] `docs/CLI_SPEC.md` — planned Cobra command tree + Bubble Tea TUI screen map + keybindings
- [x] `docs/TEST_MATRIX.md` — full test-type matrix (all PLANNED)
- [x] `docs/PLAN.md` — this plan
- [ ] **Resolve operator-clarification flags** (a)–(d) from [`SCOPE.md`](SCOPE.md) §8 (BLOCKING)

## Epic 1 — Foundation → first functional slice

- [ ] Resolve go.mod dependencies (`go mod tidy`), commit `go.sum`
- [ ] HTTP client for HelixTrack Core (blocked on Core OpenAPI — flag (c))
- [ ] `auth login` / `auth whoami` (first real end-to-end vertical)
- [ ] `config init/get/set/list/path`
- [ ] `issue list` + `issue view` (read path)
- [ ] Output formatters: `table` / `json` / `yaml`
- [ ] Wire `main()` → `cmd.Execute()` (remove the foundation notice)

## Epic 2 — Full issue surface

- [ ] `issue create / edit / transition / assign / comment / label`
- [ ] `project` / `board` (list + view)
- [ ] `sprint` (list / view / backlog / add)
- [ ] `search` (JQL-equivalent)
- [ ] `workflow` (list / view)

## Epic 3 — TUI

- [ ] Bubble Tea app scaffold + Lip Gloss theme
- [ ] Board / kanban view
- [ ] Issue list + issue detail
- [ ] Search palette
- [ ] Keybindings per [`CLI_SPEC.md`](CLI_SPEC.md) §4.2
- [ ] **design_system alignment** — Lip Gloss palette mirroring the OpenDesign
      `design_system` green-brand accent (reference, do not vendor). **Token
      values TBD** — confirm before finalising the theme.

## Epic 4 — BUILD

- [ ] `goreleaser` config: cross-platform matrix (linux/macOS/windows × amd64/arm64)
- [ ] Version injection via `-ldflags` into `main.Version`
- [ ] `make` / task targets for build/test/lint
- [ ] `golangci-lint` config; clean lint gate
- [ ] Reproducible single static binary

## Epic 5 — DEPLOY / DISTRIBUTION

- [ ] GitHub + GitLab release automation (binary artefacts per platform)
- [ ] Homebrew tap
- [ ] Scoop bucket (Windows)
- [ ] apt / deb package
- [ ] AUR package
- [ ] Checksums + (optional) signing of release artefacts

## Epic 6 — DOCS

- [ ] `htcli docs` command → generated man pages + Markdown reference (Cobra doc)
- [ ] Documentation site (usage, install, config, scripting cookbook)
- [ ] Per-script / per-command reference kept in sync with the command tree

## Epic 7 — TEST (per [`TEST_MATRIX.md`](TEST_MATRIX.md))

- [ ] Unit (row 1)
- [ ] Integration vs real Core test instance (row 2)
- [ ] Contract vs Core OpenAPI (row 3) — blocked on flag (c)
- [ ] E2E CLI journeys (row 4)
- [ ] TUI snapshot via `teatest` (row 5)
- [ ] Fuzz — API client + parsers (row 6)
- [ ] Stress / load (row 7)
- [ ] Chaos / network fault injection (row 8)
- [ ] Security (row 9)
- [ ] Cross-platform build/smoke (row 10)

## Epic 8 — Governance / project wiring

- [ ] Constitution-submodule wiring (inherit shared governance/anti-bluff rules)
- [ ] CONTRIBUTING.md + issue/PR templates
- [ ] Push to all configured upstreams (GitHub + GitLab), fast-forward only, **no force-push**
- [ ] Real tracker seeded from this plan

---

## Not applicable

- **Firebase** is **NOT applicable** to a CLI/TUI client. Firebase (analytics /
  crash reporting / hosting) belongs to the project's **websites**, not to a
  terminal binary. This repo deliberately declares no Firebase dependency.

## Open blockers (from [`SCOPE.md`](SCOPE.md) §8)

1. **(a)** Org placement — `vasic-digital` vs `Helix-Track/CLI-Client`; public vs private.
2. **(b)** Confirm Go module path `github.com/vasic-digital/helix_track_cli`.
3. **(c)** HelixTrack Core API base + auth scheme (needs Core OpenAPI) — blocks the
   HTTP client, contract tests, and integration/e2e/chaos rows.
4. **(d)** Whether chat / AI-translation are in the MVP or stay ROADMAP.
