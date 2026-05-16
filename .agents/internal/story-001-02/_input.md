STORY_ID: story-001-02
STORY_TITLE: Status heartbeat & discovery
STORY_SUMMARY:
Add a periodic heartbeat goroutine that publishes Pico state (idle/assigned/error, sessionId, wifiRssi, uptime) on `pico.{id}.status` every 30s. Add discovery subscription on `pico.discovery` that responds immediately with status on ping. Replace single-topic NATS subscription with multi-topic (pico.{id}.display + pico.discovery). The heartbeat must auto-resume after WiFi/NATS reconnection. When state is "assigned", sessionId must be included in the heartbeat payload.

EPIC_PATH: .agents/planning/epics/epic-001-firmware.md
ARCH_PATH: .agents/planning/architecture.md
TOUCHED_HINTS: pico-nats-firmware/main.go, pico-nats-firmware/protocol.go, pico-nats-firmware/display_test.go
