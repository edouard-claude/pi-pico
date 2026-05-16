STORY_ID: story-001-03
STORY_TITLE: Session tracking & timeout fallback
STORY_SUMMARY:
Add a 60s display inactivity timeout: if no display message received for 60
seconds while assigned, the OLED shows "En attente…" (state stays assigned).
Normal display messages reset the timer and replace the fallback text.
Idle (sleep) state is unaffected. Update the status bar to show dynamic
state ("idle"/"assigned"/"error") instead of the static "NATS OK" text.

EPIC_PATH: .agents/planning/epics/epic-001-firmware.md
ARCH_PATH: .agents/planning/architecture.md
TOUCHED_HINTS: pico-nats-firmware/main.go, pico-nats-firmware/protocol.go, pico-nats-firmware/display_test.go
