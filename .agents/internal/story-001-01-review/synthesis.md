# Synthesis — story-001-01

## TL;DR

1. **BLOCKER**: `clear` action doesn't reset `currentLines` — screen not actually cleared (AC2 violated)
2. **SHOULD-FIX**: TCP payload fragmentation risk (pre-existing), double-command idempotency untested, NATS -ERR silently ignored
3. **ACCEPTANCE**: 4/5 ACs satisfied; AC2 partially unsatisfied due to blocker above

## Files to touch

- `pico-nats-firmware/main.go` — line ~571: add `currentLines = nil` in "clear" case
- `pico-nats-firmware/display_test.go` — add tests for gaps
- `pico-nats-firmware/protocol.go` — optional: wire `resolveAction` into displayLoop

## Contradictions

- Edge Case Hunter flagged G1 (TCP fragmentation) as blocker; I demote to should-fix because it's pre-existing code not introduced by this story, practical impact is low for small JSON display messages (<512 bytes), and fixing it requires rewriting the NATS protocol handler which is out of scope.

## Confidence: HIGH

Blocker B1 is a one-line fix. All should-fix items are well-understood and low-risk.
