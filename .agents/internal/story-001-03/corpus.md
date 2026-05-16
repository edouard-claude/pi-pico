Now I have all the data I need. Let me compile the final map.

# Corpus map — story-001-03

## Anchors
- 60s inactivity timeout
- "En attente…" fallback text
- `displayLoop()` timer
- Status bar (statusText / NATS OK)
- `displayState` (idle/assigned/error)
- `refreshDisplay()` / `statusText`

## Core files
- `pico-nats-firmware/main.go` — owns the entire runtime: `displayLoop()` (main event loop, line 645), `refreshDisplay()` (status bar + message rendering, line 336), package-level `displayState`/`statusText`/`currentSessionID` vars. The 60s timer, fallback text, and status bar rewrite all happen here. 739 lines.
- `pico-nats-firmware/protocol.go` — defines `statusMsg` struct with `State` field (`"idle" | "assigned" | "error"` at line 100), `buildStatusPayload()`. The status bar will display these exact states. 162 lines.
- `pico-nats-firmware/display_test.go` — tests `resolveAction()` state transitions for show/clear/sleep/wake, plus `buildStatusPayload()` for idle/assigned. 527 lines.

## Touched files (likely UPDATE)
- `pico-nats-firmware/protocol.go` — the status bar will display `"error"` state, but no code currently transitions to `"error"` (only `"starting"/"idle"/"assigned"` exist). Story may need to introduce or wire an error state path.
- `pico-nats-firmware/main.go` — `statusChan <- "NATS OK"` (line 433) is the static text to replace with dynamic state. The `displayLoop()` `msgChan` case already builds `statusText = displayState + " " + sid` (lines 683-692), but the `statusChan` path (line 653) still sets `statusText` to raw connection strings, overriding the formatted state.

## Existing tests to preserve
- `pico-nats-firmware/display_test.go` — covers `resolveAction()` state transitions (show→assigned, sleep→idle, wake→assigned), `buildStatusPayload()` (idle/assigned states, sessionId null/string), plus protocol parsing. All must continue passing.

## Suspected gaps
- No test for 60s inactivity timer triggering "En attente…" fallback
- No test for status bar displaying dynamic state ("idle"/"assigned"/"error") instead of "NATS OK"
- `"error"` state exists in protocol.go comment but is unreachable — no code path transitions `displayState` to `"error"`; story may be incomplete without defining what triggers it
- `statusChan` path in `displayLoop()` (line 653) sets `statusText` to raw strings like "NATS OK" — will conflict with the dynamic state format if not cleaned up

## Verdict
Scope clear, 3 files.
