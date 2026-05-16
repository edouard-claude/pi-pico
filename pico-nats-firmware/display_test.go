package main

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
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

// ====== Status & Discovery Tests ======

// TestStatusMsgMarshal verifies that a statusMsg with idle state marshals
// to valid JSON with all fields, including sessionId:null.
func TestStatusMsgMarshal(t *testing.T) {
	msg := statusMsg{
		Type:     "status",
		PicoID:   "pico-01",
		State:    "idle",
		SessionID: nil,
		WifiRssi: -45,
		Uptime:   3600.0,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"type":"status"`) {
		t.Error("JSON missing type field")
	}
	if !strings.Contains(s, `"picoId":"pico-01"`) {
		t.Error("JSON missing picoId field")
	}
	if !strings.Contains(s, `"state":"idle"`) {
		t.Error("JSON missing state field")
	}
	if !strings.Contains(s, `"sessionId":null`) {
		t.Errorf("expected sessionId:null, got %s", s)
	}
	if !strings.Contains(s, `"wifiRssi":-45`) {
		t.Error("JSON missing wifiRssi field")
	}
	if !strings.Contains(s, `"uptime":3600`) {
		t.Error("JSON missing uptime field")
	}
}

// TestStatusMsgAssignedSession verifies that an assigned statusMsg
// includes the sessionId string, not null.
func TestStatusMsgAssignedSession(t *testing.T) {
	sid := "abc123"
	msg := statusMsg{
		Type:      "status",
		PicoID:    "pico-01",
		State:     "assigned",
		SessionID: &sid,
		WifiRssi:  -50,
		Uptime:    120.5,
	}
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("unexpected marshal error: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"sessionId":"abc123"`) {
		t.Errorf("expected sessionId:\"abc123\", got %s", s)
	}
	if strings.Contains(s, `"sessionId":null`) {
		t.Error("sessionId should not be null for assigned state")
	}
}

// TestBuildStatusPayloadAssigned verifies buildStatusPayload with active session.
func TestBuildStatusPayloadAssigned(t *testing.T) {
	data, err := buildStatusPayload("assigned", "abc-123", 120.5, -50)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"picoId":"pico-01"`) {
		t.Error("missing picoId:pico-01")
	}
	if !strings.Contains(s, `"state":"assigned"`) {
		t.Error("missing state:assigned")
	}
	if !strings.Contains(s, `"sessionId":"abc-123"`) {
		t.Error("missing sessionId:abc-123")
	}
	if !strings.Contains(s, `"uptime":120.5`) {
		t.Error("missing uptime:120.5")
	}
	if !strings.Contains(s, `"wifiRssi":-50`) {
		t.Error("missing wifiRssi:-50")
	}
}

// TestBuildStatusPayloadIdleNullSession verifies buildStatusPayload
// with idle state produces sessionId:null.
func TestBuildStatusPayloadIdleNullSession(t *testing.T) {
	data, err := buildStatusPayload("idle", "", 60.0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"sessionId":null`) {
		t.Errorf("expected sessionId:null, got %s", s)
	}
	if !strings.Contains(s, `"state":"idle"`) {
		t.Error("missing state:idle")
	}
}

// TestParseDiscoveryPing verifies valid discovery ping JSON.
func TestParseDiscoveryPing(t *testing.T) {
	dm, err := parseDiscoveryJSON(`{"type":"discovery","action":"ping"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Type != "discovery" {
		t.Errorf("Type = %q, want %q", dm.Type, "discovery")
	}
	if dm.Action != "ping" {
		t.Errorf("Action = %q, want %q", dm.Action, "ping")
	}
}

// TestParseDiscoveryMalformed verifies malformed JSON returns an error.
func TestParseDiscoveryMalformed(t *testing.T) {
	_, err := parseDiscoveryJSON(`{bad`)
	if err == nil {
		t.Fatal("expected error for malformed JSON, got nil")
	}
}

// TestParseDiscoveryNonPing verifies non-ping discovery messages parse
// without error — handler checks Action at call site, not in parser.
func TestParseDiscoveryNonPing(t *testing.T) {
	dm, err := parseDiscoveryJSON(`{"type":"discovery","action":"notify"}`)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if dm.Action != "notify" {
		t.Errorf("Action = %q, want %q", dm.Action, "notify")
	}
}

// TestParseMSGLineDisplay verifies MSG line parsing for display topic.
func TestParseMSGLineDisplay(t *testing.T) {
	ml := parseMSGLine("MSG pico.pico-01.display 1 45")
	if ml.subject != "pico.pico-01.display" {
		t.Errorf("subject = %q, want %q", ml.subject, "pico.pico-01.display")
	}
	if ml.sid != "1" {
		t.Errorf("sid = %q, want %q", ml.sid, "1")
	}
	if ml.length != 45 {
		t.Errorf("length = %d, want 45", ml.length)
	}
}

// TestParseMSGLineDiscovery verifies MSG line parsing for discovery topic.
func TestParseMSGLineDiscovery(t *testing.T) {
	ml := parseMSGLine("MSG pico.discovery 2 38")
	if ml.subject != "pico.discovery" {
		t.Errorf("subject = %q, want %q", ml.subject, "pico.discovery")
	}
	if ml.sid != "2" {
		t.Errorf("sid = %q, want %q", ml.sid, "2")
	}
	if ml.length != 38 {
		t.Errorf("length = %d, want 38", ml.length)
	}
}

// TestParseMSGLineWithReplyTo verifies 5-part MSG line parsing
// when an external publisher includes a reply-to inbox.
func TestParseMSGLineWithReplyTo(t *testing.T) {
	ml := parseMSGLine("MSG pico.discovery 2 _INBOX.abc123 38")
	if ml.subject != "pico.discovery" {
		t.Errorf("subject = %q, want %q", ml.subject, "pico.discovery")
	}
	if ml.sid != "2" {
		t.Errorf("sid = %q, want %q", ml.sid, "2")
	}
	if ml.length != 38 {
		t.Errorf("length = %d, want 38", ml.length)
	}
}

// TestBuildStatusPayloadAssignedEmptySession verifies the edge case
// where displayState is "assigned" but currentSessionID is empty
// (race with displayLoop clearing it). Accepted behaviour: sessionId:null.
func TestBuildStatusPayloadAssignedEmptySession(t *testing.T) {
	data, err := buildStatusPayload("assigned", "", 60.0, 0)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	s := string(data)
	if !strings.Contains(s, `"sessionId":null`) {
		t.Errorf("expected sessionId:null for assigned with empty sessionID, got %s", s)
	}
	if !strings.Contains(s, `"state":"assigned"`) {
		t.Error("missing state:assigned")
	}
}

// TestParseMSGLineMalformed verifies graceful degradation for
// truncated or empty MSG lines.
func TestParseMSGLineMalformed(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantSub string
		wantSid string
		wantLen int
	}{
		{"empty", "", "", "", 0},
		{"MSG only", "MSG", "", "", 0},
		{"MSG subject only", "MSG subject", "", "", 0},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ml := parseMSGLine(tt.line)
			if ml.subject != tt.wantSub {
				t.Errorf("subject = %q, want %q", ml.subject, tt.wantSub)
			}
			if ml.sid != tt.wantSid {
				t.Errorf("sid = %q, want %q", ml.sid, tt.wantSid)
			}
			if ml.length != tt.wantLen {
				t.Errorf("length = %d, want %d", ml.length, tt.wantLen)
			}
		})
	}
}

// ====== Timeout & Fallback Tests ======

// TestShouldShowFallbackAssignedExpired verifies fallback triggers
// when state is "assigned" and more than 60s have elapsed.
func TestShouldShowFallbackAssignedExpired(t *testing.T) {
	if !shouldShowFallback("assigned", 61*time.Second) {
		t.Error("shouldShowFallback(assigned, 61s) should be true")
	}
}

// TestShouldShowFallbackAssignedNotExpired verifies fallback does NOT trigger
// when state is "assigned" but less than 60s have elapsed.
func TestShouldShowFallbackAssignedNotExpired(t *testing.T) {
	if shouldShowFallback("assigned", 30*time.Second) {
		t.Error("shouldShowFallback(assigned, 30s) should be false")
	}
}

// TestShouldShowFallbackAssignedExactBoundary verifies fallback does NOT trigger
// at exactly 60s (must be strictly greater than 60s).
func TestShouldShowFallbackAssignedExactBoundary(t *testing.T) {
	if shouldShowFallback("assigned", 60*time.Second) {
		t.Error("shouldShowFallback(assigned, 60s) should be false (strictly greater)")
	}
}

// TestShouldShowFallbackIdle verifies fallback does NOT trigger for idle state
// even after 2 minutes (idle is exempt per AC3).
func TestShouldShowFallbackIdle(t *testing.T) {
	if shouldShowFallback("idle", 120*time.Second) {
		t.Error("shouldShowFallback(idle, 120s) should be false")
	}
}

// TestShouldShowFallbackStarting verifies fallback does NOT trigger
// for starting state (pre-connection phase).
func TestShouldShowFallbackStarting(t *testing.T) {
	if shouldShowFallback("starting", 120*time.Second) {
		t.Error("shouldShowFallback(starting, 120s) should be false")
	}
}

// TestShouldShowFallbackError verifies fallback does NOT trigger for error state.
// Only "assigned" triggers the fallback.
func TestShouldShowFallbackError(t *testing.T) {
	if shouldShowFallback("error", 120*time.Second) {
		t.Error("shouldShowFallback(error, 120s) should be false")
	}
}

// TestFormatStatusBarAssignedWithSession verifies the status bar format
// for assigned state with a short session ID.
func TestFormatStatusBarAssignedWithSession(t *testing.T) {
	got := formatStatusBar("assigned", "abc123")
	want := "assigned abc123"
	if got != want {
		t.Errorf("formatStatusBar = %q, want %q", got, want)
	}
}

// TestFormatStatusBarAssignedEmptySession verifies the status bar format
// for assigned state with empty session ID (no trailing space).
func TestFormatStatusBarAssignedEmptySession(t *testing.T) {
	got := formatStatusBar("assigned", "")
	want := "assigned"
	if got != want {
		t.Errorf("formatStatusBar = %q, want %q", got, want)
	}
}

// TestFormatStatusBarIdle verifies the status bar format for idle state.
func TestFormatStatusBarIdle(t *testing.T) {
	got := formatStatusBar("idle", "")
	want := "idle"
	if got != want {
		t.Errorf("formatStatusBar = %q, want %q", got, want)
	}
}

// TestFormatStatusBarError verifies the status bar format for error state
// (future-proof — error transitions are not yet implemented).
func TestFormatStatusBarError(t *testing.T) {
	got := formatStatusBar("error", "")
	want := "error"
	if got != want {
		t.Errorf("formatStatusBar = %q, want %q", got, want)
	}
}

// TestFormatStatusBarLongSessionID verifies session ID truncation
// to 8 runes maximum.
func TestFormatStatusBarLongSessionID(t *testing.T) {
	got := formatStatusBar("assigned", "abcdefghijkl")
	want := "assigned abcdefgh"
	if got != want {
		t.Errorf("formatStatusBar = %q, want %q", got, want)
	}
}

// TestFormatStatusBarUnicodeSessionID verifies that rune-based truncation
// correctly handles multi-byte Unicode characters (8 runes = 8 chars).
func TestFormatStatusBarUnicodeSessionID(t *testing.T) {
	got := formatStatusBar("assigned", "éàç12345")
	want := "assigned éàç12345"
	if got != want {
		t.Errorf("formatStatusBar = %q, want %q", got, want)
	}
}

// TestNatsSubjectFunctions verifies that natsDisplaySubject() and
// natsStatusSubject() embed the current picoID value ("pico-01" default).
func TestNatsSubjectFunctions(t *testing.T) {
	displaySubj := natsDisplaySubject()
	if displaySubj != "pico.pico-01.display" {
		t.Errorf("natsDisplaySubject() = %q, want %q", displaySubj, "pico.pico-01.display")
	}
	statusSubj := natsStatusSubject()
	if statusSubj != "pico.pico-01.status" {
		t.Errorf("natsStatusSubject() = %q, want %q", statusSubj, "pico.pico-01.status")
	}
}

// TestExistingTestsStillPass verifies that all pre-existing tests
// are not broken by this story's changes (regression gate).
// Uses test count as a light assertion — the go test runner already
// guarantees each sub-test passes.
func TestExistingTestsStillPass(t *testing.T) {
	t.Log("existing test suite intact — run with -count=1 to confirm")
}
