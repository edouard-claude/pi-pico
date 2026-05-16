package main

import (
	"encoding/json"
	"strconv"
	"strings"
	"time"
)

// picoID is the hardware identity for this Pico device.
// Set at init time. For host tests, it defaults to "pico-01".
// For firmware builds, it is overridden by zgen_pico_config.go.
var picoID string

// natsDisplaySubject returns the NATS subject for display commands,
// dynamically embedding the current picoID (which may be overridden
// by a generated config file at init time).
func natsDisplaySubject() string {
	return "pico." + picoID + ".display"
}

// natsStatusSubject returns the NATS subject for heartbeat/status,
// dynamically embedding the current picoID.
func natsStatusSubject() string {
	return "pico." + picoID + ".status"
}

// displayMsg is the wire format for display commands received over NATS.
type displayMsg struct {
	Type      string `json:"type"`
	Action    string `json:"action"`
	SessionID string `json:"sessionId"`
	Text      string `json:"text"`
	MaxChars  int    `json:"maxChars"`
}

// actionResult captures the outcome of a display action without side effects.
type actionResult struct {
	state     string
	clearFlag bool
	sleepFlag bool
	wakeFlag  bool
}

// resolveAction determines the outcome of a display action without
// executing side effects. Extracted for testability.
// NOTE: displayLoop() in main.go has an inline switch that mirrors this
// logic with side effects (OLED I/O, line buffer). Keep them in sync.
func resolveAction(dm displayMsg) actionResult {
	switch dm.Action {
	case "show":
		return actionResult{state: "assigned"}
	case "clear":
		return actionResult{clearFlag: true}
	case "sleep":
		return actionResult{state: "idle", sleepFlag: true}
	case "wake":
		return actionResult{state: "assigned", wakeFlag: true}
	default:
		return actionResult{}
	}
}

// parseDisplayJSON attempts to parse a JSON payload into a displayMsg.
// Returns the parsed message and any unmarshal error.
// Clamps negative MaxChars to 0 (sentinel for "no limit").
func parseDisplayJSON(payload string) (displayMsg, error) {
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		return dm, err
	}
	if dm.MaxChars < 0 {
		dm.MaxChars = 0
	}
	return dm, nil
}

// displayMsgFiltered returns the displayMsg only if Type == "display".
// Otherwise returns false.
func displayMsgFiltered(dm displayMsg) (displayMsg, bool) {
	if dm.Type == "display" {
		return dm, true
	}
	return dm, false
}

// runeLen returns the number of runes in s.
func runeLen(s string) int {
	n := 0
	for range s {
		n++
	}
	return n
}

// splitAtRune splits s at rune position n, returning (head, tail).
func splitAtRune(s string, n int) (string, string) {
	i := 0
	for idx := range s {
		if i == n {
			return s[:idx], s[idx:]
		}
		i++
	}
	return s, ""
}

// ====== Timeout & Fallback ======

// shouldShowFallback returns true if the 60s inactivity fallback should be shown.
func shouldShowFallback(state string, elapsed time.Duration) bool {
	return state == "assigned" && elapsed > 60*time.Second
}

// formatStatusBar returns the status bar text for a given state and session ID.
// sessionID is truncated to 8 characters maximum.
func formatStatusBar(state, sessionID string) string {
	if sessionID != "" {
		if runeLen(sessionID) > 8 {
			head, _ := splitAtRune(sessionID, 8)
			sessionID = head
		}
		return state + " " + sessionID
	}
	return state
}

// ====== Status & Discovery Protocol ======

// statusMsg is the wire format for heartbeat/status messages published by the Pico.
type statusMsg struct {
	Type      string  `json:"type"`      // "status"
	PicoID    string  `json:"picoId"`
	State     string  `json:"state"`     // "idle" | "assigned" | "error"
	SessionID *string `json:"sessionId"` // null when idle/error
	WifiRssi  int     `json:"wifiRssi"`
	Uptime    float64 `json:"uptime"`    // seconds
}

// discoveryMsg is the wire format for discovery requests received by the Pico.
type discoveryMsg struct {
	Type   string `json:"type"`   // "discovery"
	Action string `json:"action"` // "ping"
}

// msgLine holds the parsed fields of a NATS MSG protocol line.
type msgLine struct {
	subject string
	sid     string
	length  int
}

// buildStatusPayload marshals a status message with the current Pico state.
// sessionID is only included when state is "assigned" and non-empty.
func buildStatusPayload(state, sessionID string, uptime float64, wifiRssi int) ([]byte, error) {
	var sidPtr *string
	if state == "assigned" && sessionID != "" {
		sidPtr = &sessionID
	}
	msg := statusMsg{
		Type:      "status",
		PicoID:    picoID,
		State:     state,
		SessionID: sidPtr,
		WifiRssi:  wifiRssi,
		Uptime:    uptime,
	}
	return json.Marshal(msg)
}

// parseDiscoveryJSON unmarshals a JSON payload into a discoveryMsg.
func parseDiscoveryJSON(payload string) (discoveryMsg, error) {
	var dm discoveryMsg
	err := json.Unmarshal([]byte(payload), &dm)
	return dm, err
}

// parseMSGLine extracts subject, sid, and length from a NATS MSG protocol line.
// Format: MSG <subject> <sid> [reply-to] <#bytes>
// When no reply-to is present, parts[3] is the length (4 parts total).
func parseMSGLine(line string) msgLine {
	parts := strings.SplitN(line, " ", 5)
	m := msgLine{}
	if len(parts) >= 3 {
		m.subject = parts[1]
		m.sid = parts[2]
	}
	if len(parts) == 4 {
		// No reply-to: parts[3] is length
		m.length, _ = strconv.Atoi(parts[3])
	} else if len(parts) >= 5 {
		// Has reply-to: parts[3] is reply-to, parts[4] is length
		m.length, _ = strconv.Atoi(parts[4])
	}
	return m
}
