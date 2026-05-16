# Coupling report — story-001-02

## Upstream dependencies (this story depends on)
- **story-001-01** (status: done) — `displayState`, `currentSessionID` package-level vars, `handleNATS()` / `runNATS()` functions, `natsConn`, `displayMsg` struct, `parseDisplayJSON()` in `protocol.go`, and `//go:build tinygo` build tag split. All verified present.

## Downstream consumers (stories that may need updating after this)
- **story-001-03** (status: backlog) — depends on status publishing infrastructure (`pico.{id}.status` heartbeat, `displayState`, `currentSessionID`) for session timeout fallback logic ("En attente…").
- **story-001-04** (status: backlog) — depends on `picoID` const and topic derivation scheme for ldflags override and multi-Pico build system.
- **story-003-03** (status: backlog) — depends transitively on status heartbeat for end-to-end integration tests.

## Overlapping work (parallel tracks touching the same files)
- None. Only story-001-01 is non-backlog and it is `done`. All three overlapping files (`main.go`, `protocol.go`, `display_test.go`) were created by story-001-01 and are now being extended — no concurrent edits risk.

## Contract changes introduced
- **New const**: `picoID = "pico-01"`, `natsDisplaySubject`, `natsStatusSubject`, `natsDiscoverySubject` — replaces old `natsSubject` constant (breaking at call site, backward-compat N/A — single firmware binary).
- **New structs**: `statusMsg` (5 JSON-tagged fields), `discoveryMsg` (2 fields), `msgLine` (internal parser) — all new exports in `protocol.go`.
- **New public functions**: `buildStatusPayload()`, `parseDiscoveryJSON()`, `parseMSGLine()`, `publishStatus()`, `heartbeatLoop()`, `uptime()`, `wifiRssi()`.
- **Signature/internal flow change**: `handleNATS()` now routes by SID (1=display, 2=discovery). `runNATS()` sends 2 SUB lines instead of 1, launches heartbeat goroutine. Downstream stories calling into `handleNATS` internals should be aware of the new SID routing contract.
- **Wire protocol**: Introduces `PUB pico.{id}.status` (periodic + on-demand) and `SUB pico.discovery 2` as new NATS protocol interactions. Discovery ping consumer (Pi extension side) must implement `PUB pico.discovery {"type":"discovery","action":"ping"}` and listen on `pico.{id}.status` for the response.

## Coordination advice
- No parallel tracks active — story-001-02 is the sole in-progress story. Proceed without merge conflicts.
- Before story-001-03 starts, confirm the heartbeat goroutine's `close(heartbeatDone)` ordering (before `conn.Close()`) is correct in the reconnection loop, since story-001-03 will read `displayState` on the same heartbeat path.
- Document the SID routing convention (1=display, 2=discovery) in `project-context.md` or architecture notes — story-001-04 will add more subscriptions and needs to know the SID allocation scheme.
