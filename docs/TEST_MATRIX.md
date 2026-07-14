# helix_track_cli — Test Matrix

**Revision:** 1
**Last modified:** 2026-07-14T17:45:33Z
**Status:** foundation / design-first kickoff — **every row is PLANNED, none implemented**

> ⚠️ This documents the *intended* test-type coverage. No tests exist yet. Each
> row is `PLANNED`. The anti-bluff bar: no capability is considered shipped until
> its row here is green with captured evidence, not merely because the code
> compiles.

---

## 1. Principle

Full test-type coverage is required — not just unit tests. A CLI/TUI client that
talks to a real REST backend has integration, contract, e2e, TUI-snapshot, fuzz,
and stress surfaces that unit tests alone cannot cover. Mocks/stubs are permitted
**only** in unit tests; every other layer exercises the real (or a real test
instance of the) system.

## 2. Matrix

| # | Test type | What it verifies | How / tooling | Evidence artefact | Status |
|---|---|---|---|---|---|
| 1 | **Unit** | pure logic: flag parsing, output formatting (table/json/yaml), config load/merge, query builder, error mapping | Go `testing`, table-driven; mocks allowed **here only** | `go test ./...` coverage report | **PLANNED** |
| 2 | **Integration (vs real Core test instance)** | HTTP client against a live HelixTrack Core test instance: auth, CRUD on issues, transitions, search | `go test` tagged `integration`; ephemeral Core instance (container) | request/response transcript + pass log | **PLANNED** |
| 3 | **Contract (vs Core OpenAPI)** | the CLI's request/response types match Core's published OpenAPI schema | generated types + a schema-diff/contract runner (e.g. against the OpenAPI doc) | contract-diff report (empty = pass) | **PLANNED** (blocked on Core OpenAPI — [`SCOPE.md`](SCOPE.md) flag (c)) |
| 4 | **End-to-end (CLI)** | real `htcli` binary drives a real Core instance through whole user journeys (login → create → transition → comment → search) | build binary; script journeys; assert stdout/stderr/exit-code | journey transcript + exit-code log | **PLANNED** |
| 5 | **TUI snapshot** | Bubble Tea views render + respond to keys correctly | [`teatest`](https://github.com/charmbracelet/x/tree/main/exp/teatest) golden snapshots | golden `.txt` frames + diff | **PLANNED** |
| 6 | **Fuzz (API client / parsers)** | the HTTP-response decoder + query parser survive malformed/hostile input without panic | Go native fuzzing (`go test -fuzz`) | fuzz corpus + no-crash log | **PLANNED** |
| 7 | **Stress / load** | sustained + concurrent command invocations don't leak FDs/goroutines; large result sets paginate | scripted N≥100-iteration + N≥10-parallel harness; `pprof` | latency p50/p95/p99 + leak report | **PLANNED** |
| 8 | **Chaos (network fault injection)** | client degrades gracefully on drop/delay/reorder + Core 5xx; no silent data loss | fault-injecting proxy in front of the Core test instance | categorised-error + recovery trace | **PLANNED** |
| 9 | **Security** | no credential leakage to logs/argv/env dumps; token stored safely; TLS verified | static + runtime checks; log-scrub assertions | scan report + redaction proof | **PLANNED** |
| 10 | **Cross-platform build/smoke** | binary builds + basic smoke on linux/macOS/windows (amd64/arm64) | goreleaser matrix build + per-target `htcli version` smoke | per-target build + smoke log | **PLANNED** |

## 3. Anti-bluff rules for this suite

- A row is **green only with captured evidence** (transcript, snapshot, coverage,
  report) — never "the code compiles" or "the test file exists."
- **Mocks/stubs live in unit tests only** (row 1). Rows 2–10 exercise the real
  system / a real Core test instance.
- Integration/e2e/contract tests MUST be **fully automated and re-runnable**
  end-to-end (no manual step during a run) — a run reports PASS/FAIL/SKIP without
  human intervention.
- A test that can only pass when a human is present is not counted as coverage.

## 4. Prerequisites (blocking)

- Rows 2, 3, 4, 8 need a **HelixTrack Core test instance** + the **Core OpenAPI
  spec** — currently unavailable (see [`SCOPE.md`](SCOPE.md) flag (c)). Until
  then they stay `PLANNED`/blocked, not silently skipped-as-pass.
- Row 10 needs the goreleaser build matrix (see [`PLAN.md`](PLAN.md), BUILD epic).
