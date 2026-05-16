# Prior-art scan — story-001-03

## Patterns matched

### P1. Pure predicate function extracted for host testing (`shouldShowFallback`)
- **Candidate**: `pico-nats-firmware/protocol.go:resolveAction`
- **Verdict**: direct-reuse (pattern)
- **Snippet**:
  ```go
  func resolveAction(dm displayMsg) actionResult {
  	switch dm.Action {
  	case "show": return actionResult{state: "assigned"}
  	case "sleep": return actionResult{state: "idle", sleepFlag: true}
  	...
  }
  ```
- **Suggested use**: `shouldShowFallback` follows identical structure — a pure function in `protocol.go` taking params and returning a bool, testable on host Go. Copy the file placement and the `// ======` section divider convention.

### P2. Pure string helper (`formatStatusBar`)
- **Candidate**: `pico-nats-firmware/protocol.go:runeLen` + `splitAtRune`
- **Verdict**: direct-reuse (call existing)
- **Snippet**:
  ```go
  func runeLen(s string) int { n := 0; for range s { n++ }; return n }
  func splitAtRune(s string, n int) (string, string) { ... }
  ```
- **Suggested use**: `formatStatusBar` calls these two existing helpers directly for truncation — no new string logic needed. Already imported in `protocol.go`.

### P3. Inline status bar formatting in `displayLoop()` (to be replaced)
- **Candidate**: `pico-nats-firmware/main.go:689-698`
- **Verdict**: adapt
- **Snippet**:
  ```go
  sid := currentSessionID
  if runeLen(sid) > 8 { head, _ := splitAtRune(sid, 8); sid = head }
  if sid != "" { statusText = displayState + " " + sid } else { statusText = displayState }
  ```
- **Suggested use**: Replace these 8 lines with `statusText = formatStatusBar(displayState, currentSessionID)`. The function body in `protocol.go` mirrors this exact logic, extracted for testability.

### P4. Tick-based timeout check in event loop (60s fallback)
- **Candidate**: `pico-nats-firmware/main.go:701` — auto-scroll timer
- **Verdict**: adapt
- **Snippet**:
  ```go
  if len(currentLines) > msgLines && time.Since(scrollTick) >= 2*time.Second {
  	scrollOffset++; scrollTick = time.Now(); needRefresh = true
  }
  ```
- **Suggested use**: The 60s check uses identical `time.Since(lastDisplayTime) > 60*time.Second` pattern, placed after auto-scroll block in same loop iteration. The guard variable (`lastDisplayTime` vs `scrollTick`) follows the same package-level `time.Time` convention.

### P5. `needRefresh` gate after mutation (idempotent guard)
- **Candidate**: `pico-nats-firmware/main.go:712-736` — every mutation block
- **Verdict**: direct-reuse (pattern)
- **Snippet**:
  ```go
  needRefresh = true
  ...
  if needRefresh { refreshDisplay(); needRefresh = false }
  ```
- **Suggested use**: The 60s fallback block already correctly uses `needRefresh = true`. The additional guard `!(len(currentLines) == 1 && currentLines[0] == "En attente…")` prevents redundant 50ms flushes — same technique as the existing status bar update idempotency (no guard, because `statusText` changes are low-frequency).

### P6. `len(statusChan)` drain pattern for channel state checks
- **Candidate**: `pico-nats-firmware/main.go:649-653`
- **Verdict**: direct-reuse (pattern)
- **Snippet**:
  ```go
  select {
  case s := <-statusChan: statusText = s; needRefresh = true
  default:
  }
  ```
- **Suggested use**: Step 6's `len(statusChan) == 0` condition uses the buffered channel's length as a "no pending transient messages" signal — same convention already relied on for the existing drain.

## Patterns with no prior art
- **`lastDisplayTime` as a message-reception timestamp**: No existing "last received" timestamp variable exists. `startTime`/`uptime()` tracks boot time only, and `scrollTick` tracks last scroll advance. Must be introduced fresh as a `var lastDisplayTime = time.Now()` in the display state block.
