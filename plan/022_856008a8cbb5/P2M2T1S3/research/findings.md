# P2.M2.T1.S3 research findings — claude / cursor / agy stream-json verification + disposition

Verified live at repo HEAD 9e3c5be (2026-10-20). S1 (harness) and S2 (pi) are LANDED; this task
executes the protocol for the three `--output-format stream-json` CLIs.

## §0 Installed-CLI ground truth (this machine, 2026-10-20)

| CLI   | binary path                   | version            | stream flags in `--help` (verified verbatim) |
|-------|-------------------------------|--------------------|----------------------------------------------|
| claude | /home/dustin/.local/bin/claude | (present) | `--output-format <format>` text\|json\|stream-json (**only works with --print**); `--include-partial-messages` "Include partial message chunks as they [arrive]" |
| cursor | /home/dustin/.local/bin/**agent** | 2026.08.04-aaa8809 | `--output-format <format>` text\|json\|stream-json (**only works with --print**); `--stream-partial-output` "(only works with --print and stream-json format)" |
| agy   | /home/dustin/.local/bin/agy    | (present, v1.1.x)  | `--output-format` text\|json\|stream-json ("Output format for print mode"); `--input-format` also exists (NOT needed — prompt stays plain text on stdin) |

- **cursor's binary is `agent`, NOT `cursor`** — the manifest (builtin.go:426-427) sets
  Command/Detect = "agent"; a separate `cursor` binary also exists on this machine (likely the
  editor launcher — never use it). The harness's provider NAME is "cursor"; Render runs `agent`.
- FR-S1 (prd_snapshot.md:673) canonical token sets: claude `--output-format stream-json` +
  `--include-partial-messages`; cursor `--output-format stream-json` + `--stream-partial-output`;
  agy plain `--output-format stream-json`. Naming trap: all three ALSO offer `json` = single
  buffered result object — does NOT qualify. The S1 harness seed table
  (events_verify_test.go:92-98) has claude/cursor WITHOUT the partial switches — S3 verifies the
  FULL FR-S1 form (partial switch included) via `STAGECOACH_VERIFY_EVENT_FLAGS_<NAME>` and lands
  the refined form.

## §1 The landed framework this task populates (verified signatures)

- `internal/provider/events.go`: `EventKind` (EventIgnored=0, EventTerminal, EventError);
  `EventOutcome{Kind, Message, ErrText}` (:46); `Extractor` interface — `Extract(line string)
  EventOutcome`, lenient, NO error return (:54); `RegisterEventExtractor`/`LookupEventExtractor`;
  `ParseEventStream`/`EventErrorHint` (S2-of-P2.M1 exports). Registry singletons are shared by
  concurrent roles → extractors MUST be stateless.
- `internal/provider/render.go` :171-175/:296-300 (bare + tooled): EventStream tokens are APPENDED
  to args AFTER print/bare/model flags; `spec.ProgressiveStdout = len(r.EventStream) > 0`.
  Render refuses EventStream for a provider with no registered extractor (S1's guard).
- `internal/provider/parse.go`: ParseOutput already calls ParseEventStream — NO parse edits needed.
- **The landed S2 pattern to replicate per CLI**: `internal/provider/events_pi.go` (init()
  RegisterEventExtractor + stateless struct + minimal-unmarshal-target line type + lenient
  default→EventIgnored) and its fixture test `internal/provider/events_pi_test.go`; builtinPi()'s
  dated ctor-header record + `EventStream: []string{"--mode","json"}` (builtin.go:72-133, field at
  the Output/StripCodeFence block).

## §2 The three manifests to disposition (builtin.go, verified slices)

- `builtinClaude()` :150 — PrintFlag `-p`, PromptDelivery stdin, ModelFlag `--model`,
  DefaultModel `sonnet`, BareFlags `--tools ""`/`--setting-sources ""`/`--no-session-persistence`,
  Output raw, StripCodeFence true. `--output-format` requires --print → PrintFlag `-p` already in
  render → tokens compose cleanly. NO EventStream today.
- `builtinAgy()` :249 — **PrintFlag `strPtr("")` NON-NIL EMPTY** (a bare `-p` is value-taking and
  breaks delivery — verified 2026-07-08); PromptDelivery stdin; DefaultModel `Gemini 3.5 Flash
  (Low)` (display label VERBATIM); BareFlags `--mode plan`; Experimental: true. agy's `--output-
  format` is "for print mode" — agy's print mode IS stdin-prompt one-shot (no -p needed).
- `builtinCursor()` :424 — Command/Detect `agent`; **PromptDelivery POSITIONAL** (not stdin);
  PrintFlag `-p`; DefaultModel "" (per-account); BareFlags `--mode ask`, `--trust`.
  `--output-format`/`--stream-partial-output` "(only works with --print)" → `-p` composes.

## §3 S1's harness contract (events_verify_test.go, landed)

- `//go:build integration_real`; runtime gate `STAGECOACH_RUN_REAL=1`; subtests iterate
  `providerNames` (pi, opencode, cursor, codex, claude — **agy EXCLUDED**, realagent_test.go:48
  comment: experimental-CLI exclusion), skipping names absent from `eventCandidates` (:513).
- `eventCandidates` (:92-98): pi `--mode json`; claude/cursor `--output-format stream-json`;
  codex `--json`; opencode `--format json`. Env override per provider:
  `STAGECOACH_VERIFY_EVENT_FLAGS_<NAME>` (space-split; :101-108).
- `verifySentinel = "stagecoach-event-verify"` (:68); probe prompt instructs exactly the sentinel;
  fixed diff fixture, `cmd.Dir = t.TempDir()` (hermetic, no git identity/commits) (:71, :206).
- `probeRun(t, m, model)` (:182): registers probeExtractor (all-EventIgnored) for the render
  guard, renders the TRIAL manifest (m.EventStream = candidate flags), spawns spec directly with
  a stdout reader goroutine stamping `time.Since(t0)` per line; captures exit offset/code/stderr.
- `invalidModel(model)` (:133-135): appends `stagecoach-verify-invalid-model` to the resolved
  model (bare when empty). Error probe records stream + EXIT CODE as EVIDENCE (never asserts
  nonzero — FR-S3's premise, header :16).
- `verifyProvider(t, name)` (:342): Phase A happy-path capture + span check (≥2 non-blank lines,
  distinct offsets, `exit − firstLine ≥ 500ms`, tunable `STAGECOACH_VERIFY_MIN_SPAN_MS`; exit-burst
  = FAIL = the json-vs-stream-json trap) + verbatim dump + gap analysis; Phase B (extractor
  registered?) ParseEventStream/ParseOutput sentinel assert + EventErrorHint, else SKIP with
  pointer (red state); `emitRecordingTemplate` (:451, :490) t.Logfs the FILLED §7.3 record.
- Ledger `internal/provider/events_ledger_test.go`: `eventStreamLedger = {"pi": "2026-10-20"}`
  already; both-directions guard TestEventStreamLedger (declaration ⇔ dated entry; empty date
  fails) with failure text naming this protocol.
- Model plumbing (realagent_test.go): `realDefaults` — claude `{"",""}` (→ manifest default
  sonnet), cursor `{"",""}` (→ per-account default; empty model → --model omitted); agy ABSENT
  (zero value "" → agy manifest default `Gemini 3.5 Flash (Low)` via Render). Per-run env
  override `STAGECOACH_REAL_MODEL_<NAME>` / `STAGECOACH_REAL_INFERENCE_<NAME>`.

## §4 Expected event shapes (doc-informed candidates — THE CAPTURE IS THE AUTHORITY)

- **claude stream-json** (Anthropic headless docs, design input only): NDJSON per event. Typical:
  `{"type":"system","subtype":"init",…}` first; `{"type":"stream_event","event":{…}}` per delta
  chunk WITH `--include-partial-messages`; `{"type":"assistant","message":{…API message…}}` per
  completed assistant message; `{"type":"result","subtype":"success","result":"…","is_error":false,…}`
  LAST — the buffered final. Extractor candidates: `type=="result"` + `is_error==true` →
  EventError (ErrText = `result`); else `type=="result"` → EventTerminal (Message = `result`
  field); `system`/`stream_event`/`assistant`/unknown → EventIgnored. NOTE: `result` arrives AT
  completion — proof (i) rides on init/stream_event/assistant arriving EARLIER (the partial switch
  exists precisely to guarantee mid-generation bytes).
- **cursor (`agent`) stream-json**: shape NOT pre-verified anywhere in the repo — classify purely
  from the capture (watch for a terminal/result-bearing line; partial deltas via
  `--stream-partial-output`).
- **agy stream-json**: shape NOT pre-verified — classify purely from the capture.
- External doc anchors (design input for claude):
  https://docs.anthropic.com/en/docs/claude-code/sdk#streaming-json-output (stream-json schema);
  https://docs.anthropic.com/en/docs/claude-code/cli-reference (flag reference). No comparable
  public docs assumed for cursor agent/agy — capture-authoritative.

## §5 Documentation/records destination (Mode A)

- provider_subsystem.md §7.3 (the architecture doc): every per-provider capability claim carries
  `// VERIFIED <date> via <probe>` in the builtin ctor doc comment — the landed builtinPi record
  (builtin.go:60-71) is the live template. Dated header comment in EACH dispositioned ctor IS the
  task's docs deliverable (Mode A). The ledger entry mirrors the date.
- Evidence logs go to `plan/022_856008a8cbb5/P2M2T1S3/research/<name>_capture_<date>.log`.

## §6 Disposition mechanics (FR-S2)

Per CLI, independent: PASS iff (i) progressive span proof AND (ii) a terminal assistant-message
event captured AND (iii) the invalid-model probe captured (error event observed OR explicitly
"none observed" + exit code recorded). PASS → events_<name>.go + events_<name>_test.go +
EventStream tokens + dated ctor record + ledger entry + Phase B re-run green. FAIL/ABSENT →
nothing populated; dated NEGATIVE record in the ctor doc comment; ledger untouched for that CLI.
One CLI's failure NEVER blocks the other two.

## §7 Scope guards

- Off-limits: events.go, parse.go, render.go, executor.go, events_pi*.go (S2's), realagent_test.go
  (agy stays excluded there), tasks.json/PRD/plan files (except this item's research/ dir),
  providers/*.toml unless mirroring dated comments (check `grep -n VERIFIED providers/<name>.toml`
  first — pi.toml parity was S2's call; mirror only if the convention exists).
- events_verify_test.go: MINIMAL extension allowed (S1's PRP pre-authorized S3 to add agy + refine
  tokens): add `"agy"` to eventCandidates, refine claude/cursor entries to the FR-S1 full form
  once verified, and make the agy subtest runnable WITHOUT touching providerNames (e.g. iterate
  `append(providerNames, "agy")` in TestEventStreamVerify or an eventVerifyNames local).
- Ledger: map-literal edits ONLY (add "claude"/"cursor"/"agy" dates on PASS).
