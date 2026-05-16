package main

import "encoding/json"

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
