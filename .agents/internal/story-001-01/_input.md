STORY_ID: story-001-01
STORY_TITLE: Parse JSON protocol & display actions
STORY_SUMMARY:
Replace the existing raw-text NATS handler in the TinyGo firmware with a structured JSON parser that decodes `display` messages (type, action, sessionId, text, maxChars). Actions: `show` (render text + state→assigned), `clear` (clear OLED), `sleep` (display OFF + state→idle), `wake` (display ON). Malformed JSON must be ignored silently (log only). Uses existing SH1107 init/display commands and word-wrap.

EPIC_PATH: .agents/planning/epics/epic-001-firmware.md
ARCH_PATH: .agents/planning/architecture.md
TOUCHED_HINTS: pico-nats-firmware/main.go
