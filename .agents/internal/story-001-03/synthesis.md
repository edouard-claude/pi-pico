# Wave synthesis — story-001-03 (pre-story-research)

## TL;DR (3 bullets)
- Work is confined to `pico-nats-firmware/main.go` (event loop), `protocol.go` (unreachable `"error"` state), and `display_test.go` (missing timeout/fallback tests) — no new files.
- All logic must live inside the existing `displayLoop()` `select`/tick pattern; no new goroutines, no separate timers. Both agents flag the `statusChan` path (line 653) as a conflict zone with the new dynamic state format.
- The 60s timer must exempt `displayState == "idle"` (sleep preserved), and `"En attente…"` must NOT mutate `displayState` — only `currentLines`/`statusText`.

## Files to touch (consolidated)
- UPDATE: `pico-nats-firmware/main.go` — add 60s inactivity check inside `displayLoop()` `select`/tick, align `statusChan` path with dynamic state format, wire `"error"` state transitions (corpus + conventions converge)
- UPDATE: `pico-nats-firmware/protocol.go` — the `"error"` state is defined but unreachable; story may need to introduce a code path or confirm it's out-of-scope (corpus flags, conventions silent)
- UPDATE: `pico-nats-firmware/display_test.go` — add tests for 60s timeout eligibility, fallback text rendering, timer reset on new message, and dynamic status bar states (corpus)

## Conventions to respect
- **TinyGo `pico-w` target, `tasks` scheduler** — build via `tinygo build -target=pico-w -scheduler=tasks` (conventions, project-context.md)
- **Single flat `package main`**, no sub-packages (conventions, project-context.md)
- **Raw SPI display** — framebuffer `buf [1024]byte`, flush page-at-a-time via `writeData()`; no external display libs (conventions)
- **Async pattern: event loop** — logic goes in the `displayLoop()` `select` on `msgChan`/`statusChan` + 50ms tick sleep; do not add goroutines (conventions + corpus)
- **Test colocation** — `display_test.go`, same `package main`, `Test{Provider}{Scenario}` naming, table-driven style (conventions, observed from existing tests)
- **Idle exemption** — check `displayState != "idle"` before applying 60s timeout (conventions, story specification)
- **Fallback is display-only** — `"En attente…"` changes `currentLines`/`statusText` but never `displayState` (conventions, explicit watch-out)
- **Action dispatch mirroring** — keep `resolveAction()` in `protocol.go` in sync with inline `switch dm.Action` in `displayLoop()`; both annotated "keep in sync" (conventions, observed pattern)

## Contradictions detected
None. Agents converge on all facts: same 3 files, same event-loop hot path, same `statusChan` conflict, same idle exemption.

## Gaps (parent should resolve manually)
- **No existing test for 60s inactivity timer** — no coverage for timeout triggering `"En attente…"` fallback (corpus)
- **No test for dynamic status bar states** — only `"NATS OK"` static text tested, not `"idle"`/`"assigned"`/`"error"` (corpus)
- **`"error"` state unreachable** — defined in `protocol.go` comment but no transition path exists; story may be incomplete without defining the error trigger (corpus)
- **`statusChan` path conflict** — line 653 sets `statusText` to raw strings like `"NATS OK"`, overriding the dynamic `displayState + " " + sid` format set elsewhere; cleanup needed (corpus + conventions watch-out)

## Confidence
High — agents converge. No contradictions, complementary perspectives. Four gaps flagged for parent attention during story authoring.
