package provider

import (
	"strings"
	"testing"
)

// Fixtures below are the VERBATIM stdout lines captured by the P2.M2.T1.S1 harness run of
// 2026-10-20 (agy 1.4.3, `--output-format stream-json`, model override "Gemini 3.8 Flash (Low)"
// via STAGECOACH_REAL_MODEL_AGY; full evidence:
// plan/022_856008a8cbb5/P2M2T1S3/research/agy_capture_2026-10-20.log). The capture is the
// authority (FR-S2 Gotcha 5); these tests pin the extractor to the wire as it actually speaks.

// agyFxInit is the captured first line (session header @~2.5s; tools list verbatim).
const agyFxInit = `{"event":"init","conversation_id":"1d3f8048-bff9-475e-81b9-c9e7b338339d","init":{"model":"Gemini 3.8 Flash (Low)","cwd":"/tmp/TestEventStreamVerifyagy965717768/001","tools":["ask_custom_permission","ask_permission","ask_question","browser_click_element","browser_drag_pixel_to_pixel","browser_get_dom","browser_get_network_request","browser_input","browser_list_network_requests","browser_mouse_down","browser_mouse_up","browser_move_mouse","browser_press_key","browser_refresh_page","browser_resize_window","browser_scroll","browser_scroll_dom","browser_select_option","browser_subagent","call_mcp_tool","capture_browser_console_logs","capture_browser_screenshot","click_browser_pixel","command_status","define_subagent","delete_knowledge","execute_browser_javascript","find_by_name","finish","generate_image","grep_search","invoke_subagent","list_browser_pages","list_dir","list_permissions","list_plugin_accounts","list_resources","manage_inbox","manage_subagents","manage_task","multi_replace_file_content","notebook_edit","notebook_execution","open_browser_url","read_browser_page","read_resource","read_url_content","replace_file_content","run_command","run_workflow","schedule","search_marketplace","search_web","sed_file","send_command_input","send_message","view_file","wait","wait_5_seconds","write_to_file"],"permission_mode":"request-review","expanded_commands":[{"name":"plan","type":"system"}]}}`

// agyFxStepUserInput is the captured lifecycle step_update (EventIgnored).
const agyFxStepUserInput = `{"event":"step_update","step_update":{"conversation_id":"1d3f8048-bff9-475e-81b9-c9e7b338339d","step_index":0,"state":"DONE","step_type":"user_input"}}`

// agyFxStepActive is the captured delta-only agent_response step_update carrying the WHOLE
// response text in one text_delta — NEVER accumulated (Gotcha 5); the terminal result.response
// carries the message. Must classify EventIgnored.
const agyFxStepActive = `{"event":"step_update","step_update":{"conversation_id":"1d3f8048-bff9-475e-81b9-c9e7b338339d","step_index":1,"state":"ACTIVE","step_type":"agent_response","text_delta":"stagecoach-event-verify"}}`

// agyFxStepDone is the captured step_update DONE trailer (duration/usage metadata; EventIgnored).
const agyFxStepDone = `{"event":"step_update","step_update":{"conversation_id":"1d3f8048-bff9-475e-81b9-c9e7b338339d","step_index":1,"state":"DONE","step_type":"agent_response","text_delta":"\n","duration_seconds":19.204198789,"usage":{"input_tokens":7468,"output_tokens":6,"thinking_tokens":0,"cache_read_tokens":0,"total_tokens":7474}}}`

// agyFxTerminal is the captured TERMINAL event: result{status:"SUCCESS", response carrying the
// harness sentinel (trailing "\n")}.
const agyFxTerminal = `{"event":"result","result":{"conversation_id":"1d3f8048-bff9-475e-81b9-c9e7b338339d","status":"SUCCESS","response":"stagecoach-event-verify\n","duration_seconds":19.231491753,"num_turns":1,"usage":{"input_tokens":7468,"output_tokens":6,"thinking_tokens":0,"cache_read_tokens":0,"total_tokens":7474}}}`

// agyFxError is the captured error event (forced invalid-model probe; agy exited 1 — recorded as
// EVIDENCE, never asserted, FR-S3): result{status:"ERROR", response:"", error:"invalid model
// selection …"}.
const agyFxError = `{"event":"result","result":{"conversation_id":"","status":"ERROR","response":"","error":"invalid model selection (--model \"stagecoach-verify-invalid-model\" --effort \"\"): model stagecoach-verify-invalid-model is not recognized as a known model or custom model in settings\nAvailable models:\n  Gemini 3.8 Flash (High)\n  Gemini 3.8 Flash (Medium)\n  Gemini 3.8 Flash (Low)\n  Claude Sonnet 4.6 (Thinking)\n  Claude Opus 4.6 (Thinking)\n  GPT-OSS 120B (Medium)","duration_seconds":0,"num_turns":0,"usage":{"input_tokens":0,"output_tokens":0,"thinking_tokens":0,"cache_read_tokens":0,"total_tokens":0}}}`

// agyTestManifest is a minimal event-mode agy manifest (Resolve() defaults the rest).
func agyTestManifest() Manifest {
	return Manifest{Name: "agy", EventStream: []string{"--output-format", "stream-json"}}
}

func TestAgyExtractor_TerminalAssemblesResponse(t *testing.T) {
	oc := agyEventExtractor{}.Extract(agyFxTerminal)
	if oc.Kind != EventTerminal {
		t.Fatalf("Kind = %v, want EventTerminal", oc.Kind)
	}
	// The captured reply is exactly the sentinel (trailing "\n" trimmed).
	if oc.Message != "stagecoach-event-verify" {
		t.Errorf("Message = %q, want %q", oc.Message, "stagecoach-event-verify")
	}
	if oc.ErrText != "" {
		t.Errorf("ErrText = %q, want empty", oc.ErrText)
	}
}

func TestAgyExtractor_ErrorInStream(t *testing.T) {
	oc := agyEventExtractor{}.Extract(agyFxError)
	if oc.Kind != EventError {
		t.Fatalf("Kind = %v, want EventError (captured status:%q error present; exit was 1 — evidence, not asserted)", oc.Kind, "ERROR")
	}
	if !strings.Contains(oc.ErrText, "invalid model selection") || !strings.Contains(oc.ErrText, "stagecoach-verify-invalid-model") {
		t.Errorf("ErrText = %q, want the captured error text (invalid model selection …)", oc.ErrText)
	}
	if oc.Message != "" {
		t.Errorf("Message = %q, want empty", oc.Message)
	}
}

func TestAgyExtractor_IgnoredShapes(t *testing.T) {
	ignored := map[string]string{
		"init session header":                       agyFxInit,
		"step_update user_input (DONE)":             agyFxStepUserInput,
		"step_update agent_response ACTIVE (delta)": agyFxStepActive, // delta-ONLY — never accumulated (Gotcha 5)
		"step_update agent_response DONE (trailer)": agyFxStepDone,
	}
	ex := agyEventExtractor{}
	for name, line := range ignored {
		if oc := ex.Extract(line); oc.Kind != EventIgnored {
			t.Errorf("%s: Kind = %v, want EventIgnored (oc=%+v)", name, oc.Kind, oc)
		}
	}
}

func TestAgyExtractor_Lenient(t *testing.T) {
	lenient := map[string]string{
		"empty":                    "",
		"spaces":                   "   ",
		"garbage":                  "not json at all",
		"no event":                 `{"result":{"status":"SUCCESS"}}`,
		"array":                    `[1,2,3]`,
		"unknown event":            `{"event":"schedule","schedule":{"at":"tomorrow"}}`,
		"result without payload":   `{"event":"result"}`,
		"uncaptured result status": `{"event":"result","result":{"status":"CANCELLED","response":"","error":""}}`,
	}
	ex := agyEventExtractor{}
	for name, line := range lenient {
		if oc := ex.Extract(line); oc.Kind != EventIgnored {
			t.Errorf("%s: Kind = %v, want EventIgnored (lenient contract)", name, oc.Kind)
		}
	}
}

// TestAgyEventStream_Composite pins ParseEventStream's win rules over the captured happy stream
// and the captured error stream (LAST terminal wins; terminal beats error; hint on error-only).
func TestAgyEventStream_Composite(t *testing.T) {
	m := agyTestManifest()

	happy := strings.Join([]string{agyFxInit, agyFxStepUserInput, agyFxStepActive, agyFxStepDone, agyFxTerminal}, "\n")
	msg, ok, errText := ParseEventStream(happy, m)
	if !ok || msg != "stagecoach-event-verify" || errText != "" {
		t.Errorf("happy stream: got (%q, %v, %q), want (stagecoach-event-verify, true, \"\")", msg, ok, errText)
	}

	errOnly := agyFxInit + "\n" + agyFxError
	msg2, ok2, errText2 := ParseEventStream(errOnly, m)
	if ok2 || msg2 != "" {
		t.Errorf("error stream: got (%q, %v), want (\"\", false)", msg2, ok2)
	}
	if !strings.Contains(errText2, "invalid model selection") {
		t.Errorf("error stream errText = %q, want the captured invalid-model error", errText2)
	}

	// Terminal BEATS error: a produced (possibly late) result{SUCCESS} is a success (events.go rules).
	mixed := strings.Join([]string{agyFxInit, agyFxError, agyFxTerminal}, "\n")
	if msg3, ok3, errText3 := ParseEventStream(mixed, m); !ok3 || msg3 != "stagecoach-event-verify" || errText3 != "" {
		t.Errorf("mixed stream: got (%q, %v, %q), want terminal win", msg3, ok3, errText3)
	}

	// FR-S3 surfacing: EventErrorHint fires ONLY on the error-only stream (single line, capped).
	if h := EventErrorHint(happy, m); h != "" {
		t.Errorf("EventErrorHint(happy) = %q, want empty", h)
	}
	if h := EventErrorHint(errOnly, m); h == "" || !strings.Contains(h, "invalid model selection") {
		t.Errorf("EventErrorHint(errOnly) = %q, want the invalid-model cause", h)
	} else if strings.Contains(h, "\n") {
		t.Errorf("EventErrorHint must be single-line, got %q", h)
	}
}

func TestAgyEventStream_Registered(t *testing.T) {
	if LookupEventExtractor("agy") == nil {
		t.Fatal("no extractor registered for agy — events_agy.go's init must register it (production, not test-scoped)")
	}
	m, ok := BuiltinManifests()["agy"]
	if !ok {
		t.Fatal("no built-in agy manifest")
	}
	if len(m.Resolve().EventStream) == 0 {
		t.Errorf("builtinAgy ships no EventStream — the dated ledger entry (%q) requires the declaration", "2026-10-20")
	}
	// Gotcha 7 guard: agy's PrintFlag must remain NON-NIL EMPTY — a bare -p is value-taking and
	// breaks stdin delivery; EventStream tokens alone switch the mode.
	if m.PrintFlag == nil || *m.PrintFlag != "" {
		t.Errorf("builtinAgy PrintFlag = %v, want non-nil empty (Gotcha 7: NEVER add -p)", m.PrintFlag)
	}
}
