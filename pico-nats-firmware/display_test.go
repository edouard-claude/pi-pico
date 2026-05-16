package main

import (
	"encoding/json"
	"testing"
)

// TestParseValidDisplayMessage tests that a complete valid display JSON
// is correctly unmarshalled into a displayMsg struct.
func TestParseValidDisplayMessage(t *testing.T) {
	payload := `{"type":"display","action":"show","text":"Hello","sessionId":"abc"}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Type != "display" {
		t.Errorf("Type = %q, want %q", dm.Type, "display")
	}
	if dm.Action != "show" {
		t.Errorf("Action = %q, want %q", dm.Action, "show")
	}
	if dm.Text != "Hello" {
		t.Errorf("Text = %q, want %q", dm.Text, "Hello")
	}
	if dm.SessionID != "abc" {
		t.Errorf("SessionID = %q, want %q", dm.SessionID, "abc")
	}
}

// TestParseDisplayMessageWithSessionID verifies SessionID is populated
// when present in the JSON payload.
func TestParseDisplayMessageWithSessionID(t *testing.T) {
	payload := `{"type":"display","action":"show","text":"Bonjour","sessionId":"xyz-456"}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.SessionID != "xyz-456" {
		t.Errorf("SessionID = %q, want %q", dm.SessionID, "xyz-456")
	}
	if dm.Text != "Bonjour" {
		t.Errorf("Text = %q, want %q", dm.Text, "Bonjour")
	}
}

// TestParseNonDisplayType verifies a message with a non-"display" type
// is correctly parsed but identified as non-display (Type field populated
// but not equal to "display").
func TestParseNonDisplayType(t *testing.T) {
	payload := `{"type":"status","action":"heartbeat"}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Type != "status" {
		t.Errorf("Type = %q, want %q", dm.Type, "status")
	}
	// Should be parsed but Type != "display" → should be ignored by handler
	if dm.Type == "display" {
		t.Error("Type should not be 'display' for a status message")
	}
}

// TestParseMalformedJSON verifies that malformed JSON produces an
// Unmarshal error.
func TestParseMalformedJSON(t *testing.T) {
	payload := `{bad`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

// TestParseEmptyJSON verifies that empty JSON `{}` results in a displayMsg
// with all zero/empty fields — Type will be empty, so it should be ignored.
func TestParseEmptyJSON(t *testing.T) {
	payload := `{}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Type != "" {
		t.Errorf("Type = %q, want empty string", dm.Type)
	}
	if dm.Type == "display" {
		t.Error("Type should not be 'display' for empty JSON")
	}
}

// TestParseMissingTypeField verifies that a display message without
// a "type" field is still valid JSON (no error) but Type will be empty.
func TestParseMissingTypeField(t *testing.T) {
	payload := `{"action":"show","text":"Hello"}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Type != "" {
		t.Errorf("Type = %q, want empty string", dm.Type)
	}
	if dm.Action != "show" {
		t.Errorf("Action = %q, want %q", dm.Action, "show")
	}
}

// TestActionDispatchShow verifies the action dispatch logic for "show":
// state becomes "assigned", clear/sleep/wake flags are false.
func TestActionDispatchShow(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "show", Text: "Hello", SessionID: "abc"}
	result := resolveAction(dm)
	if result.state != "assigned" {
		t.Errorf("state = %q, want %q", result.state, "assigned")
	}
	if result.clearFlag {
		t.Error("clearFlag should be false for show")
	}
	if result.sleepFlag {
		t.Error("sleepFlag should be false for show")
	}
	if result.wakeFlag {
		t.Error("wakeFlag should be false for show")
	}
}

// TestActionDispatchClear verifies "clear" action does not change state.
func TestActionDispatchClear(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "clear"}
	result := resolveAction(dm)
	if result.state != "" {
		t.Errorf("state = %q, want empty (no change)", result.state)
	}
	if !result.clearFlag {
		t.Error("clearFlag should be true for clear")
	}
}

// TestActionDispatchSleep verifies "sleep" action transitions to "idle".
func TestActionDispatchSleep(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "sleep"}
	result := resolveAction(dm)
	if result.state != "idle" {
		t.Errorf("state = %q, want %q", result.state, "idle")
	}
	if !result.sleepFlag {
		t.Error("sleepFlag should be true for sleep")
	}
}

// TestActionDispatchWake verifies "wake" action transitions to "assigned".
func TestActionDispatchWake(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "wake", SessionID: "xyz"}
	result := resolveAction(dm)
	if result.state != "assigned" {
		t.Errorf("state = %q, want %q", result.state, "assigned")
	}
	if !result.wakeFlag {
		t.Error("wakeFlag should be true for wake")
	}
}

// TestActionDispatchUnknown verifies an unknown action does not change state.
func TestActionDispatchUnknown(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "unknown"}
	result := resolveAction(dm)
	if result.state != "" {
		t.Errorf("state = %q, want empty (no change)", result.state)
	}
	if result.clearFlag || result.sleepFlag || result.wakeFlag {
		t.Error("no flags should be set for unknown action")
	}
}

// TestParseValidJSONExtraFields verifies that extra unknown fields in JSON
// are silently ignored (standard json.Unmarshal behavior).
func TestParseValidJSONExtraFields(t *testing.T) {
	payload := `{"type":"display","action":"show","text":"Hello","extraField":"ignored","sessionId":"abc"}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Type != "display" {
		t.Errorf("Type = %q, want %q", dm.Type, "display")
	}
	if dm.Action != "show" {
		t.Errorf("Action = %q, want %q", dm.Action, "show")
	}
	if dm.SessionID != "abc" {
		t.Errorf("SessionID = %q, want %q", dm.SessionID, "abc")
	}
}

// TestParseMaxChars verifies the maxChars field is correctly parsed.
func TestParseMaxChars(t *testing.T) {
	payload := `{"type":"display","action":"show","text":"Hello","maxChars":120}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.MaxChars != 120 {
		t.Errorf("MaxChars = %d, want 120", dm.MaxChars)
	}
}

// TestParseMaxCharsDefaultZero verifies maxChars defaults to 0 when absent.
func TestParseMaxCharsDefaultZero(t *testing.T) {
	payload := `{"type":"display","action":"show","text":"Hello"}`
	var dm displayMsg
	err := json.Unmarshal([]byte(payload), &dm)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.MaxChars != 0 {
		t.Errorf("MaxChars = %d, want 0", dm.MaxChars)
	}
}

// TestResolveActionWakeWithoutSessionID verifies wake preserves existing session.
func TestResolveActionWakeWithoutSessionID(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "wake"}
	result := resolveAction(dm)
	if result.state != "assigned" {
		t.Errorf("state = %q, want %q", result.state, "assigned")
	}
	if !result.wakeFlag {
		t.Error("wakeFlag should be true for wake")
	}
}

// TestActionDispatchShowEmptyText verifies that show with empty text
// produces the correct state transition without panicking.
func TestActionDispatchShowEmptyText(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "show", Text: "", SessionID: "abc"}
	result := resolveAction(dm)
	if result.state != "assigned" {
		t.Errorf("state = %q, want %q", result.state, "assigned")
	}
	if result.clearFlag || result.sleepFlag || result.wakeFlag {
		t.Error("no flags should be set for show")
	}
}

// TestResolveActionDoubleSleep verifies sleep is idempotent —
// calling resolveAction with sleep twice returns the same result.
func TestResolveActionDoubleSleep(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "sleep"}
	r1 := resolveAction(dm)
	r2 := resolveAction(dm)
	if r1.state != r2.state || r1.sleepFlag != r2.sleepFlag {
		t.Error("double sleep should return identical results")
	}
	if r1.state != "idle" {
		t.Errorf("state = %q, want %q", r1.state, "idle")
	}
	if !r1.sleepFlag {
		t.Error("sleepFlag should be true for sleep")
	}
}

// TestResolveActionDoubleWake verifies wake is idempotent —
// calling resolveAction with wake twice returns the same result.
func TestResolveActionDoubleWake(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "wake"}
	r1 := resolveAction(dm)
	r2 := resolveAction(dm)
	if r1.state != r2.state || r1.wakeFlag != r2.wakeFlag {
		t.Error("double wake should return identical results")
	}
	if r1.state != "assigned" {
		t.Errorf("state = %q, want %q", r1.state, "assigned")
	}
	if !r1.wakeFlag {
		t.Error("wakeFlag should be true for wake")
	}
}

// TestResolveActionShowWithMaxChars verifies show action with maxChars populated.
func TestResolveActionShowWithMaxChars(t *testing.T) {
	dm := displayMsg{Type: "display", Action: "show", Text: "Test", SessionID: "s1", MaxChars: 120}
	result := resolveAction(dm)
	if result.state != "assigned" {
		t.Errorf("state = %q, want %q", result.state, "assigned")
	}
	if result.clearFlag || result.sleepFlag || result.wakeFlag {
		t.Error("no flags should be set for show")
	}
}
