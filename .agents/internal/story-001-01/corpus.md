# Corpus map — story-001-01

## Anchors
- JSON protocol/parser
- display message struct (type, action, sessionId, text, maxChars)
- SH1107 OLED controller (init, display ON/OFF)
- NATS message handler
- word-wrap
- display actions (show, clear, sleep, wake)

## Core files
- `/Users/edouard/Code/go/pico/OLED/main.go` — Monolithic firmware (518 lines): SH1107 init, NATS raw-text handler via `msgChan`, word-wrap, `displayLoop()` with scroll/buttons, OLED primitives (`clear()`, `flush()`, `drawText()`). Reason: owns every anchor; this is the file the story replaces the raw-text handler with a JSON parser and adds `sleep`/`wake` via existing `0xAE`/`0xAF` commands.
- `/Users/edouard/Code/js/pico/tinygo-sh1107-spec.md` — Hardware reference: SH1107 init sequence, `SetDisplayOn(on bool)` using `0xAE`/`0xAF`, pinout, memory layout. Reason: authoritative source for sleep/wake commands and display API.

## Touched files (likely UPDATE)
- `/Users/edouard/Code/go/pico/OLED/go.mod` — Module `pico-oled`, deps `cyw43439`/`lneto`. Reason: `encoding/json` is stdlib (no new dep expected), but verify TinyGo json compat.

## Existing tests to preserve
- *(none)* — No test files, no `*_test.go` anywhere in the repo.

## Suspected gaps
- No `*_test.go` files for JSON parsing, word-wrap, or display state transitions.
- No separate `display.go` or `protocol.go` — all logic lives in single `main.go`.
- No existing display state machine (`idle`/`assigned`); must be created from scratch.

## Verdict
Scope clear, 4 files (2 core, 1 touched, 1 contextual CLI sender at `cmd/nats/main.go`). The entire story lands in `/Users/edouard/Code/go/pico/OLED/main.go`.
