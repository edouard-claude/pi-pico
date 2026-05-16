# Acceptance audit — story-001-03

## Per-AC verdict

### AC1. Given a Pico in "assigned" state displaying a message, when 60 seconds pass without a new `display` message, then the message area shows "En attente…" (state remains "assigned", unchanged)
- **Verdict**: satisfied
- **Code**: `main.go:722-728` — `displayLoop()` fallback block: calls `shouldShowFallback(displayState, time.Since(lastDisplayTime))`, sets `currentLines = []string{"En attente…"}` without touching `displayState`
- **Test**: `display_test.go:525-529` — `TestShouldShowFallbackAssignedExpired`: `shouldShowFallback("assigned", 61*time.Second)` → `true`; also boundary test at 60s → `false` (strictly greater)
- **Reasoning**: Pure function gate `state == "assigned" && elapsed > 60*time.Second` correctly scoped. Display loop only changes `currentLines`/`scrollOffset`, preserving `displayState`. Idempotent guard prevents 50ms-tick flicker.

### AC2. Given a Pico displaying "En attente…", when a new `display` message arrives, then the message immediately replaces "En attente…"
- **Verdict**: satisfied
- **Code**: `main.go:660-689` — `case dm := <-msgChan:` resets `lastDisplayTime = time.Now()` first, then action handler ("show") overwrites `currentLines` with `wordWrap(dm.Text, …)`, sets `needRefresh = true`
- **Test**: No direct integration test (displayLoop is behind `//go:build tinygo`), but `shouldShowFallback` unit tests prove the gate won't re-trigger when elapsed ≈ 0
- **Reasoning**: Timer reset precedes message processing; new content immediately stomps the fallback text; `needRefresh` forces display update. The fallback guard `!(len(currentLines) == 1 && currentLines[0] == "En attente…")` is irrelevant here because `lastDisplayTime` reset prevents `shouldShowFallback` from returning true.

### AC3. Given a Pico in "idle" state (sleep/display OFF), when 60 seconds pass without a message, then nothing is displayed (remains in sleep)
- **Verdict**: satisfied
- **Code**: `protocol.go:96-98` — `shouldShowFallback` returns `false` when `state != "assigned"`; idle state never enters fallback block in `displayLoop()`
- **Test**: `display_test.go:546-552` — `TestShouldShowFallbackIdle`: `shouldShowFallback("idle", 120*time.Second)` → `false`; also `TestShouldShowFallbackStarting`/`TestShouldShowFallbackError` confirm all non-"assigned" states exempt
- **Reasoning**: Pure function gate is a single `state == "assigned"` check — correct and exhaustive. No code path can misinterpret idle as triggerable.

### AC4. Given the status bar of the Pico, when the state changes, then it reflects the current state ("idle", "assigned", "error") in the status line, not the static "NATS OK" text
- **Verdict**: satisfied
- **Code**: `main.go:686` — msgChan handler calls `statusText = formatStatusBar(displayState, currentSessionID)` on every display message; `main.go:731-737` — maintenance block rebuilds dynamic format when `displayState != "starting" && len(statusChan) == 0`
- **Test**: `display_test.go:562-629` — 6 tests covering `formatStatusBar`: assigned+session, assigned+empty, idle, error, long truncation (abcdefgh), unicode rune counting (éàç12345)
- **Reasoning**: Two-layer fix: (1) new display messages always write dynamic format, (2) maintenance loop recovers from `statusChan`-pushed raw strings ("NATS OK") once channel drains. The `len(statusChan) == 0` guard preserves transient connection status display during reconnection phases.

## Summary

- ✅ Satisfied: 4/4
- ⚠️ Partial / unverifiable: 0
- ❌ Not satisfied: 0

## Blockers

None — story matches its acceptance criteria. All 47 tests pass on host Go. The two pure functions (`shouldShowFallback`, `formatStatusBar`) are exhaustively tested with boundary cases; the display loop wiring is correct by direct code inspection and follows the same `resolveAction()` mirroring pattern established in story-001-01.
