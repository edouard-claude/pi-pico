```markdown
# Conventions audit — story-001-03

## Hard rules (project-context or tooling-enforced)
- **Go 1.24.3 / TinyGo 0.40.1+**, target `pico-w`, scheduler `tasks` (go.mod + project-context.md §Stack)
- **Single flat `package main`** in `pico-nats-firmware/` — no sub-packages (project-context.md §Structure)
- **`//go:build tinygo`** tag on `main.go` — firmware-only; test file is host Go (main.go line 1)
- **No external deps for display logic** — raw SPI via `machine.SPI1.Tx()` (project-context.md §Critical Conventions)
- **Build via `tinygo build -target=pico-w -scheduler=tasks`**, picoID via `-ldflags "-X main.picoID=..."` (epic-001-firmware.md §story-001-04 + main.go const picoID comment)
- **Framebuffer = `buf [spiPages * W]byte`** (1024 bytes), flush via page-at-a-time `writeData(buf[p*W:...])` (project-context.md §Display)
- **GP12 conflict resolution**: reset OLED via GP12 BEFORE `SPI1.Configure()`, then reclaim (project-context.md §SPI/GPIO + main.go initOLED())

## Tooling stack
- Language/runtime: Go 1.24.3 / TinyGo 0.40.1+ → bare-metal RP2040
- Test runner: `go test ./...` (host Go, not emulated RP2040)
- Linter/formatter: none configured (no .golangci.yml, gofumpt, or CLAUDE.md found)
- Build/dep mgr: `go mod` (no Makefile yet)

## Observed patterns (sampled, not authoritative)
- **Test colocation**: `display_test.go` in same dir as `main.go`, same `package main` (all 3 touched files)
- **Test naming**: `Test{Prefix}{Scenario}` — e.g. `TestActionDispatchShow`, `TestBuildStatusPayloadAssigned` (display_test.go)
- **Test style**: table-driven for edge cases, `t.Fatalf` for setup failures, `t.Errorf` for value mismatches (display_test.go:TestParseMSGLineMalformed)
- **Section headers**: `// ====== Section Name ======` (main.go, protocol.go)
- **Code comments**: mixed French/English (main.go: "yield pour laisser la goroutine…")
- **Async pattern**: event loop in `displayLoop()` — `select` on channels `msgChan`/`statusChan`, 50ms tick sleep at bottom (main.go)
- **Action dispatch mirroring**: `resolveAction()` in protocol.go (pure, testable) mirrors inline `switch dm.Action` in `displayLoop()` (main.go) — both annotated "keep in sync" (protocol.go + main.go)
- **Error handling**: `error` returns, `logger.Error/Info` for runtime, never panic
- **JSON struct tags**: camelCase — `json:"sessionId"`, `json:"maxChars"` (protocol.go)
- **State strings**: lowercase literals — `"idle"`, `"assigned"`, `"starting"`, `"error"` (main.go, protocol.go, architecture.md)

## Watch-outs for this story
- **displayLoop() is the hot path** — add 60s inactivity timer check inside the existing `select`/tick loop; do not add new goroutines or separate timers.
- **Status bar text already set in displayLoop()** (lines: `statusText = displayState + " " + sid` after action dispatch, plus `statusChan` drain at loop top) — align with existing mechanism; story wants it dynamic instead of static NATS string.
- **"En attente…" fallback is display-only** — must NOT change `displayState` (remains `"assigned"`). Only `currentLines`/`statusText` change.
- **Idle state exemption**: check `displayState != "idle"` before applying 60s timeout (story explicitly says sleep state unaffected).
- **Tests must follow existing colocation pattern**: add to `display_test.go`, same `package main`, same `Test*` naming. Test pure logic (timeout eligibility, fallback text set, timer reset on new message) — extract testable functions from `displayLoop()` if needed, mirroring the `resolveAction()` pattern.

## Verdict
Conventions clear, 5 hard rules. Story touches the event-loop core — respect the existing `select`/tick pattern and `resolveAction()` mirroring convention.
```
