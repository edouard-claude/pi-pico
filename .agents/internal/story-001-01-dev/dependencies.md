Only one story file exists — all other stories are `backlog` with no files yet. Here's the report:

# Coupling report — story-001-01

## Upstream dependencies (this story depends on)
- None. This is the first code file in the repo; no `dependsOn` entry in sprint-status.

## Downstream consumers (stories that may need updating after this)
- `story-001-02` (status: backlog) — depends on `displayMsg` struct, `displayState`, `currentSessionID`, and the `msgChan` channel type. Will re-add reply-to logic that this story removes. No story file yet — no concrete overlap to flag.
- `story-001-03` (status: backlog) — depends on `displayState` transitions (idle/assigned) for session timeout logic. No story file yet.
- `story-003-03` (status: backlog) — end-to-end integration story depending on this + 9 others. No story file yet.

## Overlapping work (parallel tracks touching the same files)
- None. No other story is `in-progress`, `review`, `ready-for-dev`, or `done`. Only `story-001-01.md` exists in the stories directory.

## Contract changes introduced
- **Struct (new)**: `displayMsg{Type, Action, SessionID, Text, MaxChars}` with `json:"…"` tags — this is the public wire format for all downstream firmware stories.
- **Type change**: `msgChan` from `chan natsMsg` → `chan displayMsg` — removes `replyTo` field. Downstream story-001-02 must design around this when re-adding reply functionality.
- **State model (new)**: `displayState` string var with values `{starting, connecting, idle, assigned, error}` — becomes the canonical state enum for epic-001.
- **Function (new)**: `cmdDisplayOn(bool)` — wraps SH1107 `0xAE`/`0xAF` commands. Backward-compat, no existing callers.
- **Removal**: `publishReply()`, `currentReplyTo`, button reply handling — story-001-02 must re-implement these. Communicate the deletes explicitly.
- **Module rename**: `pico-oled` → `pico-nats-firmware` in `go.mod` — any future `go get` or import paths must use the new name.

## Coordination advice
- Story-001-02 is the immediate consumer. Since it's still `backlog` (no file), there's no parallel work risk — but document the dropped `replyTo` field clearly so its author knows the channel no longer carries it.
- The `displayMsg` struct and state values (`idle`/`assigned`) are now the contract for all epic-001 stories. Freeze their field names and state strings before anyone opens story-001-02.
