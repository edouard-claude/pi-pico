# Edge-case review — story-001-03

## Coverage matrix

| Edge case | Axis | Coverage | Where |
|---|---|---|---|
| `shouldShowFallback` at exact 60s boundary (must be `>`, not `>=`) | Boundary | covered | `display_test.go:TestShouldShowFallbackAssignedExactBoundary` |
| `shouldShowFallback` for idle/starting/error states | Permissions | covered | `display_test.go:TestShouldShowFallbackIdle`, `Starting`, `Error` |
| `formatStatusBar` Unicode session ID truncation (8 runes = 8 chars) | Encoding | covered | `display_test.go:TestFormatStatusBarUnicodeSessionID` |
| `formatStatusBar` with empty session ID (no trailing space) | Empty/null | covered | `display_test.go:TestFormatStatusBarAssignedEmptySession` |
| `formatStatusBar` with long session ID (>8 runes) truncated | Boundary | covered | `display_test.go:TestFormatStatusBarLongSessionID` |
| `lastDisplayTime` zero-value before first msg + `displayState="starting"` guard prevents spurious fallback | Migration/legacy | implicit | `main.go:displayLoop` — zero `time.Time` → huge `time.Since`, but `displayState=="assigned"` guard blocks it |
| Status bar flicker: `len(statusChan)==0` guard + `statusText != expectedText` idempotent check | Concurrency/timing | implicit | `main.go:732-738` — rebuild only when channel empty AND text mismatch |
| Idempotent fallback guard: `currentLines[0]=="En attente…"` prevents re-trigger every 50ms | Boundary/loop | implicit | `main.go:726` — guard on `len==1 && content match` |
| `shouldShowFallback` returned value for unexpected/unknown state strings (safe-default: false) | Empty/null | gap | — |
| `lastDisplayTime` from `time.Time{}` means `time.Since()` returns ~50 years before first message — only safe because of `displayState` guard | Boundary | implicit | `main.go:67` — zero-value init + state guard interplay is correct but undocumented |

## Gaps to address

### G1. Untested `shouldShowFallback` with empty/unexpected state strings
- **Severity**: nice-to-have
- **Edge case**: `shouldShowFallback("", 120*time.Second)` or `shouldShowFallback("unknown", 120*time.Second)` — zero test coverage for state strings outside the known set of 4 values.
- **Why it matters**: A future code change could introduce a new state string that accidentally triggers fallback; the safe-default behavior (`false` for unrecognized states) is implicit, not verified.
- **Suggested test**: Add table-driven `TestShouldShowFallbackUnknownStates` covering `""`, `"unknown"`, `"assigned "` (trailing space), all expecting `false`.

### G2. No test for `shouldShowFallback` with zero-duration elapsed
- **Severity**: nice-to-have
- **Edge case**: `shouldShowFallback("assigned", 0)` — zero value of `time.Duration`. Code returns `false` because `0 > 60s` is false, but no test validates this boundary.
- **Why it matters**: At exactly the moment `lastDisplayTime` is reset by a new display message, `time.Since(lastDisplayTime)` could theoretically be ~0 (same loop iteration). The code is correct but untested.
- **Suggested test**: `TestShouldShowFallbackAssignedZeroElapsed` — `shouldShowFallback("assigned", 0) == false`.

### G3. `formatStatusBar` with exactly-8 ASCII rune session ID not tested
- **Severity**: nice-to-have
- **Edge case**: `formatStatusBar("assigned", "abcdefgh")` — exactly 8 runes means no truncation. The Unicode variant (`"éàç12345"`) covers the rune-count path, but the ASCII 8-rune case exercises a different byte-length-to-rune-count ratio.
- **Why it matters**: `runeLen` iterates over the string; with 8 single-byte ASCII chars the truncation guard is not entered. The Unicode test enters the truncation path only for `> 8`. A distinct ASCII 8-rune test would catch off-by-one in `splitAtRune`.
- **Suggested test**: `TestFormatStatusBarExact8ASCII` — `formatStatusBar("assigned", "abcdefgh") == "assigned abcdefgh"`.

**Overall**: Coverage is strong for the touched surface — all acceptance criteria have corresponding tests, boundary conditions are tested, and the idempotent guard patterns in `displayLoop()` are well-conceived. The 3 gaps above are low-severity defensive additions. No blockers.
