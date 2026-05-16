Here is the coupling report:

# Coupling report — story-001-03

## Upstream dependencies (this story depends on)
- `story-001-01` (status: done) — provides `displayMsg` struct, `resolveAction()`, `displayLoop()`, `statusChan`, `currentLines`, `scrollOffset`, `needRefresh`, `runeLen`/`splitAtRune` helpers, and `displayState`/`currentSessionID` package-level vars.
- `story-001-02` (status: done) — provides `picoID`, `heartbeatLoop()` (reads `displayState`+`currentSessionID` — must remain undisturbed), `publishStatus()`, `uptime()` stub, and multi-topic SID routing in `handleNATS()`.

## Downstream consumers (stories that may need updating after this)
- `story-003-03` (status: backlog) — listed as dependent on story-001-03 in `sprint-status.yaml`. No story file exists yet — risk is theoretical. If it consumes Pico status output or display state, it must account for "En attente…" fallback semantics and dynamic status bar format.

## Overlapping work (parallel tracks touching the same files)
- None. The only other stories touching `main.go`, `protocol.go`, or `display_test.go` are story-001-01 and story-001-02 — both `done`. No `in-progress`, `review`, or `ready-for-dev` parallel tracks exist.

## Contract changes introduced
- **New exports** (protocol.go): `shouldShowFallback(state string, elapsed time.Duration) bool` — backward-compat (net-new pure function).
- **New exports** (protocol.go): `formatStatusBar(state, sessionID string) string` — replaces inline formatting from story-001-01 step 9; output format unchanged ("state sid" truncated at 8 runes), backward-compat.
- **New package-level var** (main.go): `lastDisplayTime time.Time` — internal to `displayLoop()`, not exported, no contract impact.
- **Behavioral change** (main.go): `statusText` now dynamically maintained after connection phase — rebuilts to `displayState + sessionID` when `statusChan` is empty. Previously it stuck on last connection status string ("NATS OK"). This is a fix, not a breaking change — the status bar string was already being mutated by `displayLoop()`'s msgChan path.

## Coordination advice
- No blocking dependencies — both upstream stories are settled (`done` + senior-reviewed). Proceed immediately.
- The `formatStatusBar()` extraction is a refactoring of formatting code story-001-01 introduced inline — verify the truncation behavior (8 runes via `splitAtRune`) matches exactly to avoid a subtle status bar regression on existing session IDs.
- Story-001-02's documented data race (`displayState`/`currentSessionID` across goroutines) is explicitly preserved as-is during timeout — `displayState` stays "assigned", heartbeat continues unaffected. No coordination needed with the heartbeat goroutine.
