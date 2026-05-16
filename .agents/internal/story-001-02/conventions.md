# Conventions audit — story-001-02

## Hard rules (project-context or tooling-enforced)
- `//go:build tinygo` build tag on main.go (project-context.md §Stack — bare-metal RP2040 target)
- Go module `pico-nats-firmware`, Go 1.24, TinyGo 0.40.1+ (go.mod + project-context.md §Stack)
- `machine.SPI1.Tx(tx, nil)` — never `spi.Transfer()` (project-context.md §SPI/GPIO)
- JSON protocol via `encoding/json`, struct tags camelCase in JSON / PascalCase in Go (protocol.go, architecture.md §Message Format)
- Status heartbeat payload schema: `{"type":"status","picoId":"...","state":"idle|assigned|error","sessionId":null|"<id>","wifiRssi":-45,"uptime":3600}` (architecture.md §Message Format)
- Discovery protocol: subscribe `pico.discovery`, respond to `{"type":"discovery","action":"ping"}` with status (architecture.md §Protocol Flows, epic-001-02)
- Multi-topic subscription: `SUB pico.{id}.display` + `SUB pico.discovery` (epic-001-02 §Technical notes)
- picoID as hardcoded constant (`const picoID = "pico-01"`) or `-ldflags "-X main.picoID=pico-01"` (architecture.md §Pico identity, epic-001-04)
- Heartbeat period: 30s (`time.Tick(30*time.Second)` or equivalent) (architecture.md §Heartbeat & timeout, epic-001-02)
- When `state == "assigned"`, `sessionId` must be included in heartbeat payload (epic-001-02 §Acceptance criteria)

## Tooling stack
- Language/runtime: Go 1.24 / TinyGo 0.40.1+ targeting RP2040 (pico-w)
- Test runner: `go test` (host Go, not bare-metal — project-context.md)
- Linter/formatter: none detected (no .golangci.yml, no gofmt config)
- Build/dep mgr: `go mod` (`tinygo build -target=pico-w -scheduler=tasks`)

## Observed patterns (sampled, not authoritative)
- Goroutine + channel architecture: dedicated goroutines for network (`loopForeverStack`, `runNATS`) communicate via `chan` (`msgChan`, `statusChan`) — `main.go`
- Reconnection loop: `conn.Close()` + `conn.Abort()` + `time.Sleep(5s)` inside infinite `for` — `main.go:runNATS()`
- Stateless pure functions extracted for testability: `resolveAction()`, `parseDisplayJSON()` in `protocol.go` — tests in `display_test.go`
- Tests colocated: `display_test.go` alongside `main.go` / `protocol.go` using `testing` stdlib — `display_test.go`
- slog logging with levels: `logger.Info/Warn/Error("msg", "key", val)` — `main.go`
- `const` blocks for configuration grouped at top of file — `main.go` lines 20-47

## Watch-outs for this story
- New goroutine for heartbeat — follow existing goroutine+channel pattern from `main.go` (e.g., `go loopForeverStack()`, `go runNATS()`)
- Multi-topic subscription replaces single `SUB pico.oled` — add second `SUB` in `runNATS()` connect sequence, keep `handleNATS()` dispatch logic unchanged where possible
- Discovery response is immediate status publish — must reuse the same `pico.{id}.status` serialization as the 30s-tick heartbeat (single code path)
- Heartbeat must auto-resume after WiFi/NATS reconnect — the existing `runNATS()` reconnection loop already restarts `handleNATS()`, so the heartbeat goroutine should be launched inside `runNATS()` or be resilient to `natsConn` becoming nil
- `wifiRssi` field: architecture.md spec includes it; if `cyw43439` driver doesn't expose it simply, emit `0` per epic-001-02 technical notes
- `sessionId` conditional: when `displayState == "assigned"`, include `currentSessionID`; when `idle`/`error`, emit `null`

## Verdict
Conventions clear, 8 hard rules from project-context + architecture documents.
