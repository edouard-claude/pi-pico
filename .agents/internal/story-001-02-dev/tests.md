# Test inventory — story-001-02

## Test runner
`go test ./...` (standard Go, single-module `pico-nats-firmware`, no makefile/task runner)

## Tests covering the touched surface

| Touched file | Existing test(s) | Type | Notes |
|---|---|---|---|
| `pico-nats-firmware/protocol.go` | `display_test.go` (19 tests: `TestParseValidDisplayMessage` through `TestResolveActionShowWithMaxChars`) | direct | All exercise `displayMsg`, `resolveAction`, `parseDisplayJSON`, `displayMsgFiltered` — the existing surface that must not regress |
| `pico-nats-firmware/main.go` | — | none | `//go:build tinygo` excludes `main.go` from host `go test`; no colocated `main_test.go` exists. New symbols (`picoID`, `publishStatus`, `heartbeatLoop`, `parseMSGLine`, `uptime`, `wifiRssi`) have zero existing test coverage |
| `pico-nats-firmware/display_test.go` | N/A (is itself a test file) | — | Will be extended per story with tests for `statusMsg`, `buildStatusPayload`, `parseDiscoveryJSON`, `parseMSGLine` |

## Tests likely to need regeneration / update
- `pico-nats-firmware/display_test.go` — all 19 existing tests touch `protocol.go` symbols (`displayMsg`, `resolveAction`). None are snapshots, but any signature change to `resolveAction` or `displayMsg` would break them. Story says these are *untouched*, so they're regression gates only, not regeneration candidates.

## Test files to CREATE (per current conventions)
None — the story extends `display_test.go` as an UPDATE. However, `parseMSGLine` is planned for `main.go` (tinygo-tagged). It must be placed in `protocol.go` (untagged) or a new untagged file (e.g., `natsparse.go`) for host `go test` to reach it. The story's test plan (Step 9 tests: `TestParseMSGLineDisplay`, `TestParseMSGLineDiscovery`) assumes testability — this is a design tension the implementer must resolve.

## Verdict
Sparse coverage — all 19 existing tests exercise only the `displayMsg`/`resolveAction` surface from `protocol.go`. Zero coverage exists for the ~8 new symbols added by this story (`statusMsg`, `discoveryMsg`, `buildStatusPayload`, `parseDiscoveryJSON`, `parseMSGLine`, `picoID` constants, `publishStatus` helper, heartbeat goroutine). Implementer should add 10 new tests per the story's test plan before red-green-refactor.
