package provider

import (
	"encoding/json"
	"strings"
)

// agy event-stream extractor (§9.30 FR-S1–FR-S3) — VERIFIED 2026-10-20 via the P2.M2.T1.S1 harness
// (`STAGECOACH_RUN_REAL=1 STAGECOACH_VERIFY_EVENT_FLAGS_AGY='--output-format stream-json'
// STAGECOACH_REAL_MODEL_AGY='Gemini 3.8 Flash (Low)' go test -tags integration_real
// ./internal/generate/ -run TestEventStreamVerify/agy -v`; full evidence:
// plan/022_856008a8cbb5/P2M2T1S3/research/agy_capture_2026-10-20.log; agy 1.4.3; model override
// "Gemini 3.8 Flash (Low)" — the manifest default label "Gemini 3.5 Flash (Low)" is not a valid
// model on this machine's agy (an auth/model condition, not a mode failure; the mode itself proved
// out). No public stream-json docs exist for agy; the capture below is the sole authority (S3
// PRP Gotcha 5).
//
// CAPTURED SHAPES (agy 1.4.3, 2026-10-20):
//   - TERMINAL: {"event":"result","result":{"conversation_id":"…","status":"SUCCESS",
//     "response":"stagecoach-event-verify\n","duration_seconds":19.23,"num_turns":1,"usage":{…}}}
//     — the one completion event. Message = the "response" field, whitespace-trimmed (the capture
//     shows a trailing "\n").
//   - ERROR: the same envelope with "status":"ERROR", "response":"" and "error":"invalid model
//     selection (--model …): … Available models: …" (captured via the forced invalid-model probe;
//     the same text is echoed on stderr). agy exited 1 here — recorded as EVIDENCE, never asserted
//     (FR-S3's premise: exit codes are unreliable in EITHER direction; detection keys on the
//     stream). ParseEventStream records the FIRST error; terminal beats error.
//   - IGNORED: {"event":"init",…} (session header @~2.5s), and
//     {"event":"step_update","step_update":{…,"step_type":"agent_response","state":"ACTIVE"|
//     "DONE","text_delta":…}} — step_update text_delta lines are DELTA-ONLY and never accumulated
//     (the result.response carries the whole message; same rule as pi's message_update). The
//     capture showed the whole response text in ONE ACTIVE delta at generation end — agy buffers
//     server-side; there is no per-token partial mode (no partial switch exists, FR-S1 plain form).
//
// SPARSITY (the FR-S2 heartbeat/sparse judgment, recorded in builtinAgy's ctor record): init
// arrives at ~2.5s, then SILENCE for ~19.2s while the model generates, then the
// delta+DONE+result burst. Liveness is proven (early init, completion burst) but a naive
// sub-second idle clock would starve; idle clocks must tolerate ≥20s silence.
//
// STATELESS per the Extractor contract (events.go): registry entries are singletons shared by
// concurrent roles (decompose), so classification reads ONLY the line's own bytes — no fields, no
// accumulators. Unmarshal failures and unknown events are EventIgnored; there is no error return.
func init() { RegisterEventExtractor("agy", agyEventExtractor{}) }

// agyEventExtractor classifies one `agy --output-format stream-json` stdout line per the
// 2026-10-20 capture.
type agyEventExtractor struct{}

// agyEventLine is the minimal unmarshal target for classification — only the fields the
// extractor's decisions need; everything else is ignored by omission.
type agyEventLine struct {
	Event  string          `json:"event"` // "init" | "step_update" | "result" | …
	Result *agyEventResult `json:"result"`
}

// agyEventResult is the "result" event's payload (verbatim capture: success AND error share the
// envelope; status discriminates).
type agyEventResult struct {
	Status   string `json:"status"`   // "SUCCESS" | "ERROR" (captured); anything else uncaptured
	Response string `json:"response"` // the final text (empty on error)
	Error    string `json:"error"`    // the failure text (empty on success)
}

// Extract classifies ONE verbatim agy stream-json line (stateless; lenient; no error return).
func (agyEventExtractor) Extract(line string) EventOutcome {
	var ev agyEventLine
	if err := json.Unmarshal([]byte(line), &ev); err != nil || ev.Event == "" {
		return EventOutcome{Kind: EventIgnored} // blank / non-JSON / garbage — lenient by contract
	}
	if ev.Event == "result" && ev.Result != nil {
		if ev.Result.Status == "ERROR" || ev.Result.Error != "" {
			// 2026-10-20 capture: a failed run is result{status:"ERROR", response:"", error:"…"}
			// (invalid model probe) — FR-S3's in-stream signal; agy exited 1 here (evidence only).
			msg := ev.Result.Error
			if msg == "" {
				msg = "agy result event reported status " + ev.Result.Status
			}
			return EventOutcome{Kind: EventError, ErrText: msg}
		}
		if ev.Result.Status == "SUCCESS" {
			// The captured terminal: response carries the whole message (trailing "\n" trimmed).
			return EventOutcome{Kind: EventTerminal, Message: strings.TrimSpace(ev.Result.Response)}
		}
		// Uncaptured status — conservative per Gotcha 6: classify nothing.
	}
	// init, step_update (text_delta — delta-ONLY, never accumulated), unknown events: lenient.
	return EventOutcome{Kind: EventIgnored}
}
