name: "P2.M2.T1.S3 — claude / cursor / agy (--output-format stream-json family) event-stream verification + disposition (§9.30 FR-S1/S2/S3, → G30)"
description: |
  The EMPIRICAL, machine-local verification of the three stream-json CLIs and the landing of their
  THREE INDEPENDENT dispositions. All three CLIs are installed and ground-truthed on this machine
  (claude; cursor whose binary is `agent` 2026.08.04; agy) and all three offer `--output-format
  stream-json` — claude additionally `--include-partial-messages`, cursor `--stream-partial-output`,
  agy plain (FR-S1, prd_snapshot.md:673 — the naming trap: each also offers buffered `json`, which
  does NOT qualify). Runs S1's landed harness (TestEventStreamVerify) per CLI to produce the three
  dated proofs — (i) progressive emission (≥2 lines, first ≥500ms pre-exit; exit-burst = FAIL),
  (ii) the terminal-event shape (verbatim → becomes that CLI's Extractor), (iii) in-stream error
  surfacing (forced invalid model; exit code recorded as EVIDENCE, never asserted). Per CLI, on
  PASS: NEW internal/provider/events_<name>.go (init → RegisterEventExtractor, stateless,
  capture-shaped), events_<name>_test.go (verbatim-capture fixtures), builtin<Name>() gains
  `EventStream: <verified tokens>` + the dated VERIFIED record in its ctor doc comment (Mode A —
  the record IS the doc), and the dated ledger entry in eventStreamLedger; Phase B re-run green
  (red→green). On FAIL/ABSENT/UNAUTHENTICATED: EventStream stays absent + the dated NEGATIVE
  record. The three dispositions are INDEPENDENT — one CLI failing never blocks another. Also
  lands the pre-authorized MINIMAL harness extension: the agy candidate entry + subtest (agy is
  excluded from realagent's providerNames; S1's PRP explicitly reserved this for S3) and the
  claude/cursor candidate refinement to FR-S1's full token form. No mocks (empirical,
  machine-local). No parse/render changes. Follows S2's landed pi pattern exactly (events_pi.go +
  builtinPi's record + "pi": "2026-10-20" ledger entry are the live templates).

---

## Goal

**Feature Goal**: The claude, cursor, and agy event-stream dispositions are each decided
EMPIRICALLY and landed independently: a dated, recorded run of that CLI's `--output-format
stream-json` mode (with its partial-message switch where FR-S1 names one) through S1's harness
proving (or disproving) the three FR-S2 proofs, followed by the matching production population
(extractor + manifest tokens + dated record + ledger entry + fixtures) or the documented negative
disposition — per CLI, with zero cross-CLI coupling.

**Deliverable**: Per PASSING CLI (each independent): (1) NEW `internal/provider/events_<name>.go`
(`claude`|`cursor`|`agy`) — init-registered, stateless, capture-shaped Extractor; (2) NEW
`internal/provider/events_<name>_test.go` — always-on fixture tests from the VERBATIM captures;
(3) `internal/provider/builtin.go` — that CLI's `builtin<Name>()` gains
`EventStream: []string{…}` + the filled dated VERIFIED record in its ctor doc comment (Mode A);
(4) the dated entry in `eventStreamLedger` (`internal/provider/events_ledger_test.go` — map
literal only); (5) that CLI's Phase B harness re-run GREEN. For EACH CLI regardless: the dated
disposition record in its ctor doc comment (positive or negative) + the evidence log in
`plan/022_856008a8cbb5/P2M2T1S3/research/<name>_capture_<date>.log`. Plus the pre-authorized
MINIMAL `internal/generate/events_verify_test.go` extension: the `"agy"` candidate entry + agy
subtest (without touching `providerNames`), and the claude/cursor candidate refinement to the
verified full token form.

**Success Definition**: Every one of the three dispositions is recorded, dated, and reproducible;
every populated claim is backed by its capture (FR-S2); `TestEventStreamLedger` GREEN (declaration
⇔ dated entry, both directions, per CLI); each PASSING CLI's Phase B harness run mechanically
proves sentinel assembly + EventErrorHint on this machine's real CLI; all always-on suites green;
no file outside the sanctioned set touched; the three dispositions landed independently (a
negative agy, say, never blocks claude/cursor).

## User Persona (if applicable)

**Target User**: The stagecoach maintainer/verifier executing the FR-S2 population plan (and the
orchestrator marking P2.M2.T1.S3 done).

**Use Case**: This is the second verification slice (pi was first, S2): three CLIs sharing ONE
flag family (`--output-format stream-json`) but three SEPARATE manifests and three INDEPENDENT
verdicts. The maintainer runs the dated probe per CLI, reads the timestamped evidence + verbatim
shapes, decides PASS/FAIL per the mechanical criteria, authors each extractor from its capture,
lands tokens+record+ledger+fixtures, and re-runs Phase B until green — or lands the honest
negative record.

**User Journey**: extend the harness table (agy entry + refined tokens) → run the three subtests →
read each capture → decide each disposition mechanically → author extractors from the captured
terminal shapes → land per-CLI population or negative records → Phase B re-runs green per passing
CLI → ledger/test suites green → commit.

**Pain Points Addressed**: today these three providers' failures can surface as opaque empty-stdout
parse errors (FR-S3); idle detection relies on the Linux-only procfs read counter (FR-S4); and
nothing about their stream modes is recorded (FR-S2 forbids speculation). This task converts all
three unknowns into dated facts — or honest negative records.

## Why

- **The naming trap is THIS task's core risk**: FR-S1 (prd_snapshot.md:673) records — verified —
  that claude/cursor/agy each offer BOTH `json` (single buffered result object — NOT progressive)
  and `stream-json` (progressive). S1's harness mechanically catches the trap (the ≥500ms span
  check; exit-burst = FAIL). This task is where that check earns its keep.
- **FR-S2's verification bar is executed here, not assumed**: the PRD seeds the flags; the harness
  decides. S1 built the protocol; S2 proved the loop on pi; this task runs it three times over.
- **FR-S4 portability**: each PASS makes that provider's stdout a continuous activity channel on
  EVERY platform (removing the Linux-only procfs dependency) — the closed-subscription CLIs are
  exactly the macOS/Windows-heavy user base.
- **The registry is 1/6 populated**: pi passed (ledger `"pi": "2026-10-20"`); these three could
  take the registry to 4/6, with codex (S4) and opencode (S5) to follow.

## What

A two-phase task executed INDEPENDENTLY per CLI (claude, cursor, agy). **Phase 1 — the empirical
runs** (S1's harness); **Phase 2 — the three dispositions**. All pass criteria are mechanical.

### Phase 0 — the pre-authorized harness extension (one small edit set)

`internal/generate/events_verify_test.go` (S1's landed file — extend minimally, do not restructure):

1. Add the agy entry to `eventCandidates` (~:92-98): `"agy": {flags: []string{"--output-format",
   "stream-json"}},` — FR-S1's plain form (no partial switch exists for agy).
2. Make the agy subtest runnable WITHOUT touching `providerNames` (it is shared with
   realagent_test.go, whose agy exclusion for REAL agent tests must stand): in
   `TestEventStreamVerify` (~:505-520), iterate `append(providerNames, "agy")` (or an equivalent
   local list). Update the file-header runbook note "agy EXCLUDED" to record that S3 extended the
   EVENT-VERIFY subtests only (one sentence).
3. Refine the claude/cursor entries to FR-S1's FULL form once verified (Phase 1 confirms): claude
   `{"--output-format", "stream-json", "--include-partial-messages"}`; cursor
   `{"--output-format", "stream-json", "--stream-partial-output"}`. (Run Phase 1 with the
   `STAGECOACH_VERIFY_EVENT_FLAGS_<NAME>` env override FIRST; land the refined table entries only
   for the forms that PASS, so the shipped `EventStream` tokens == the verified table entry.)

### Phase 1 — the dated empirical runs (no production code changes)

Per CLI (substituting `<name>` ∈ {claude, cursor, agy}; today's date `<date>`):

```bash
cd /home/dustin/projects/stagecoach
# first run uses the env override to test the FULL FR-S1 token form (partial switch included):
STAGECOACH_RUN_REAL=1 \
STAGECOACH_VERIFY_EVENT_FLAGS_CLAUDE='--output-format stream-json --include-partial-messages' \
STAGECOACH_VERIFY_EVENT_FLAGS_CURSOR='--output-format stream-json --stream-partial-output' \
STAGECOACH_VERIFY_EVENT_FLAGS_AGY='--output-format stream-json' \
go test -tags integration_real ./internal/generate/ \
  -run 'TestEventStreamVerify/(claude|cursor|agy)' -v -timeout 15m 2>&1 | \
  tee plan/022_856008a8cbb5/P2M2T1S3/research/streamjson_capture_<date>.log
```

(Individual re-runs per CLI: `-run 'TestEventStreamVerify/<name>'`; each subtest is independent —
run them separately if one CLI misbehaves. Cursor resolves the binary `agent` via the manifest —
never invoke `cursor` directly; a `cursor` binary exists on this machine but is NOT the agent.)

- **Proof (i) — progressive**: ≥2 non-blank lines at distinct offsets AND `exit − firstLine ≥
  500ms` (tunable `STAGECOACH_VERIFY_MIN_SPAN_MS`). EXIT-BURST = FAIL = the json-vs-stream-json
  trap (that CLI's `json` mode masquerading — never ship it). If the partial-switch form fails
  span but the bare `--output-format stream-json` form passes, re-run WITHOUT the partial switch
  and record BOTH observations; the form that passes the proofs is the form that ships (FR-S1
  names the partial switches as part of the mode, but the capture decides).
- **Proof (ii) — terminal-event shape**: capture the verbatim terminal line(s). Doc-informed
  candidates (claude only; cursor/agy are capture-authoritative — no repo-verified prior):
  claude's LAST line is expected `{"type":"result","subtype":"success","result":"…","is_error":false,…}`
  (the buffered final) with `system/init` early and — with `--include-partial-messages` —
  `stream_event` deltas DURING generation. **The capture is the authority; the doc is design
  input.** Cursor/agy shapes were never pre-verified anywhere — classify purely from the capture.
- **Proof (iii) — error surfacing**: the harness's forced invalid-model probe
  (`stagecoach-verify-invalid-model` appended to the resolved model); record the verbatim
  error-event line(s) + EXIT CODE + stderr. claude may exit NONZERO on an invalid model and still
  carry an error `result` event; cursor/agy unknown. **Record the exit code as EVIDENCE — never
  assert nonzero** (FR-S3's premise is that exit codes are UNRELIABLE, in either direction).
- **Gap analysis**: read the harness's max-gap/offset table per CLI; write the heartbeat/sparse
  judgment into each record. (claude with partial deltas: dense; cursor: watch the deltas;
  agy: unknown — say what the capture shows.)
- **Model notes**: claude resolves its manifest default `sonnet` (realDefaults `{"",""}`);
  cursor resolves its per-account default (empty model → `--model` omitted — if the account has
  no usable default, set `STAGECOACH_REAL_MODEL_CURSOR` to an entitlement-available model);
  agy is absent from realDefaults → its manifest default `Gemini 3.5 Flash (Low)` (display label
  VERBATIM — if that label errors on this machine's agy auth, list `agy models` and set
  `STAGECOACH_REAL_MODEL_AGY` to a working label). Transient 5xx/overload on the HAPPY probe is a
  re-run, not a FAIL; repeated hard failure with a valid model is an UNAUTHENTICATED/failed-run
  disposition for THAT CLI only.

### Phase 2 — the three dispositions (independent)

**Per CLI — BRANCH PASS** (all three proofs green):

1. **NEW `internal/provider/events_<name>.go`** — package provider, following events_pi.go's
   landed shape exactly: dated doc comment citing the harness run + capture log path + CLI
   version; `func init() { RegisterEventExtractor("<name>", <name>EventExtractor{}) }`;
   `type <name>EventExtractor struct{}` — STATELESS (registry singletons are shared by concurrent
   roles; classify each line from its own bytes); `Extract(line string) EventOutcome`:
   unmarshal as JSON into a minimal line struct (only the fields the decisions need); classify:
   - The CAPTURED terminal shape → `EventTerminal` with `Message` = the assembled final text
     (claude candidate: `type=="result"` && `is_error!=true` → Message = the `result` field;
     cursor/agy: whatever the capture proves the terminal event is).
   - The CAPTURED error shape(s) → `EventError` with `ErrText` (claude candidate:
     `type=="result"` with `is_error==true` or an `error_*` subtype → ErrText = `result`; plus
     whatever the invalid-model capture actually shows per CLI). Classify ONLY what the capture
     proved; be conservative (ParseEventStream records the FIRST error and terminal BEATS error —
     an over-eager error branch misclassifies healthy streams).
   - EVERYTHING else → `EventIgnored` (lenient by contract): init/system/flow events, partial
     delta/stream_event lines (delta-only — NEVER accumulate; the terminal event carries the
     whole message), tool events, non-JSON/blank lines. Unmarshal failure → `EventIgnored`.
2. **MODIFY `internal/provider/builtin.go` `<builtinName>()`**: add the verified
   `EventStream: []string{…}` (inline comment naming the dated verification + extractor file) and
   paste the harness's filled recording template into the ctor doc comment (EXTEND the existing
   header — do not replace it). THIS RECORD IS THE TASK'S DOCUMENTATION (Mode A, §7.3 pattern).
   Token placement: append after the existing fields (mirroring builtinPi's landed placement at
   the Output/StripCodeFence block). Gotchas per CLI: claude composes with PrintFlag `-p`
   (`--output-format` requires --print — already emitted); cursor likewise `-p`
   (`--stream-partial-output` "(only works with --print and stream-json format)"); **agy's
   PrintFlag is `strPtr("")` NON-NIL EMPTY and MUST STAY EMPTY** (a bare `-p` is value-taking and
   breaks delivery — verified 2026-07-08; EventStream tokens alone switch the mode; do NOT add
   `-p`).
3. **MODIFY `internal/provider/events_ledger_test.go`** (map literal ONLY): add
   `"<name>": "<date>"`.
4. **NEW `internal/provider/events_<name>_test.go`** (always-on, package provider): fixtures
   built by PASTING the verbatim captured lines (dated comment citing the run): the terminal
   event (asserts EventTerminal + assembled text contains the sentinel `stagecoach-event-verify`),
   each captured error shape (asserts EventError + ErrText), representative ignored shapes
   (init/system, a partial-delta line if captured, any lifecycle trailers — assert EventIgnored),
   a composite-stream `ParseEventStream` test (LAST terminal wins; terminal beats error; first
   error recorded), `LookupEventExtractor("<name>") != nil`, and `EventErrorHint` non-empty over
   the error fixture.
5. **Re-run Phase B for that CLI** — the harness now finds the real extractor: assert the
   sentinel assembles (ParseOutput path) and EventErrorHint fires on the error capture.
   RED→GREEN complete for that CLI.

**Per CLI — BRANCH FAIL / ABSENT / UNAUTHENTICATED** (any proof fails; or the CLI cannot run —
not installed, unauthenticated, no usable model after overrides):

- That CLI's `builtin<Name>()` keeps NO EventStream; paste the dated NEGATIVE record into its
  doc comment: what was run (exact command + date + CLI version), which proof failed, the
  verbatim counter-evidence (e.g. the exit-burst offset table; or the auth error), and the retry
  conditions.
- No extractor, no ledger entry, no fixtures for that CLI. `TestEventStreamLedger` stays green
  (nothing declared for it).
- This IS a complete deliverable for that CLI — the implementation report states each of the
  three dispositions explicitly.

### Success Criteria

- [ ] Phase 0 harness extension landed: agy candidate + subtest runnable; claude/cursor table
      entries refined to the verified full forms (or kept bare if the partial form failed —
      recorded either way).
- [ ] Three dated empirical runs executed on this machine; full t.Logf evidence saved under
      `plan/022_856008a8cbb5/P2M2T1S3/research/`.
- [ ] Three dispositions decided by the mechanical criteria, EACH INDEPENDENT, EACH recorded
      (positive → population; negative/absent → dated negative record).
- [ ] Every PASS branch: extractor registered (stateless, capture-shaped), manifest tokens +
      dated record landed, ledger entry added, fixture tests green, that CLI's Phase B re-run
      green.
- [ ] `TestEventStreamLedger` GREEN with the final mixed state (e.g. some CLI passing, some not).
- [ ] `go build ./...`, `go vet ./internal/provider/...`, `go vet -tags integration_real
      ./internal/generate/`, `go test ./internal/provider/... ./internal/generate/... -race`,
      gofmt — all clean.
- [ ] Only sanctioned files touched (see Scope-Boundary checklist).

## All Needed Context

### Context Completeness Check

_If someone knew nothing about this codebase, would they have everything needed?_ **Yes** — the
harness commands + env knobs (verified live against the landed file), the installed-CLI ground
truth (all three present; binary names, versions, exact flag help), the landed framework API
(verified signatures at events.go/render.go), the landed S2 pattern to replicate (events_pi.go +
builtinPi's record + ledger entry), the three manifests' current fields (verified slices), the
per-CLI disposition branches with mechanical criteria, the §7.3 dated-record precedent with the
live builtinPi example, and the per-branch file/scope boundaries. The inherent unknowns — each
CLI's actual runtime stream — are exactly what the task exists to capture; the PRP equips the
implementer to classify whatever arrives (doc-informed for claude, capture-authoritative for all
three).

### Documentation & References

```yaml
# MUST READ — this task's research (verified live at HEAD 9e3c5be).
- docfile: plan/022_856008a8cbb5/P2M2T1S3/research/findings.md
  why: "§0 installed-CLI ground truth (binary names/versions/flag help — incl. cursor's binary
        being `agent`); §1 the landed framework API; §2 the three manifests today; §3 S1's harness
        contract (commands, env knobs, proofs, sentinel, invalid-model probe); §4 expected shapes
        (claude doc-informed; cursor/agy capture-authoritative); §5 Mode-A record destination;
        §6 disposition mechanics; §7 scope guards."

# MUST READ — the landed S2 pattern this task replicates THREE TIMES (the live template).
- file: internal/provider/events_pi.go
  why: "The extractor shape to follow per CLI: init() registration, stateless struct, minimal
        unmarshal-target line type, lenient EventIgnored default, dated doc comment format,
        conservative error classification. Copy the structure; the shapes come from each capture."
- file: internal/provider/events_pi_test.go
  why: "The fixture-test pattern: verbatim captured lines, sentinel assertion, error fixtures,
        composite ParseEventStream test, LookupEventExtractor + EventErrorHint asserts."
- file: internal/provider/builtin.go
  why: "builtinPi() :72 — the landed EventStream field placement + dated ctor-header record (the
        Mode-A template). builtinClaude() :150, builtinAgy() :249, builtinCursor() :424 — the
        three ctors to disposition (read each fully before editing; note agy's NON-NIL-EMPTY
        PrintFlag and cursor's POSITIONAL delivery + Command 'agent')."

# MUST READ — the harness this task RUNS + minimally EXTENDS (its header IS the runbook).
- file: internal/generate/events_verify_test.go
  why: "The protocol: STAGECOACH_RUN_REAL=1 gate, eventCandidates table (:92-98), env override
        STAGECOACH_VERIFY_EVENT_FLAGS_<NAME> (:101-108), providerNames iteration + agy exclusion
        (:505-520), verifySentinel 'stagecoach-event-verify' (:68), probeRun/invalidModel/
        verifyProvider/emitRecordingTemplate (:133-:490). If anything here drifts from this PRP,
        the LANDED file is the authority."

# MUST READ — the FR-S spec (what 'verified' means; the naming trap; the pitfalls).
- docfile: plan/022_856008a8cbb5/prd_snapshot.md
  section: "§9.30 (line 659; FR-S1 at :673 — the per-CLI token sets + the json-vs-stream-json
            trap; FR-S2 at :674 — the verification bar + heartbeat/sparse pitfalls; FR-S3 at :675
            — error surfacing + the unreliable-exit premise; FR-S4 at :676 — phasing)."

# MUST READ — the landed framework API (verified signatures).
- file: internal/provider/events.go
  why: "EventKind/EventOutcome/Extractor contract; RegisterEventExtractor/LookupEventExtractor;
        ParseEventStream semantics (LAST terminal wins, FIRST error recorded, terminal BEATS
        error); EventErrorHint; the STATELESS-per-line contract."
- file: internal/provider/render.go
  why: "READ-ONLY: :171-175/:296-300 — EventStream tokens append AFTER print/bare/model flags;
        ProgressiveStdout armed iff EventStream non-empty (+ registered extractor). Confirms NO
        render changes needed; explains why claude/cursor compose with -p and agy needs no -p."
- file: internal/provider/parse.go
  why: "READ-ONLY: ParseOutput already calls ParseEventStream — the extractor alone activates
        event-mode assembly."

# MUST READ — the model plumbing the harness uses (per-CLI defaults + overrides).
- file: internal/generate/realagent_test.go
  why: "realDefaults (:39-48): claude {\"\",\"\"} → manifest sonnet; cursor {\"\",\"\"} →
        per-account default; agy ABSENT → manifest default 'Gemini 3.5 Flash (Low)'. Env
        overrides STAGECOACH_REAL_MODEL_<NAME>/STAGECOACH_REAL_INFERENCE_<NAME>. The AGENT-vs-
        inference-provider terminology comment (:28-33). providerNames :48 — agy excluded there
        and it STAYS excluded (only the event-verify subtest list gains agy)."

# MUST READ — the ledger file (map-literal edits ONLY, per PASS).
- file: internal/provider/events_ledger_test.go
  why: "eventStreamLedger currently {\"pi\": \"2026-10-20\"}; both-directions guard semantics."

# REFERENCE — the architecture doc (registry mechanics + the dated-record rule).
- docfile: plan/022_856008a8cbb5/architecture/provider_subsystem.md
  section: "§7 (BuiltinManifests fresh-map-per-call — copy before mutating, never write back),
            §7.3 (the VERIFIED-comment pattern: 'new per-provider capability claim must carry
            this same dated, probe-named verification')."

# REFERENCE — claude's stream-json schema (design input ONLY; the capture is the authority).
- url: https://docs.anthropic.com/en/docs/claude-code/sdk#streaming-json-output
  why: "claude --output-format stream-json event taxonomy (system/init, assistant, stream_event
        partials under --include-partial-messages, result) — the extractor's design input for the
        claude branch. No comparable public docs are assumed for cursor agent or agy."
  critical: "cursor/agy shapes are capture-authoritative; claude's too where they differ from docs."
```

### Current Codebase tree (relevant slice)

```bash
# Run from repo root: cd /home/dustin/projects/stagecoach
internal/provider/events.go              # landed framework (registry EMPTY except via init files)
internal/provider/events_pi.go           # S2's landed pi extractor — THE PATTERN TO REPLICATE
internal/provider/events_pi_test.go      # S2's landed fixture tests — the test PATTERN
internal/provider/events_ledger_test.go  # ledger {"pi": "2026-10-20"} + both-directions guard
internal/provider/builtin.go             # builtinClaude :150 / builtinAgy :249 / builtinCursor :424
internal/provider/render.go              # EventStream render insertion (READ-ONLY)
internal/provider/parse.go               # ParseOutput→ParseEventStream (READ-ONLY)
internal/generate/events_verify_test.go  # S1's landed harness — RUN + MINIMALLY EXTEND
internal/generate/realagent_test.go      # realDefaults/providerNames/env knobs (READ-ONLY)
plan/022_856008a8cbb5/P2M2T1S3/research/ # findings.md (this task's research) + capture logs
```

### Desired Codebase tree with files to be added

```bash
internal/provider/
  events_claude.go       # NEW (claude PASS branch) — init registration + stateless extractor
  events_claude_test.go  # NEW (claude PASS branch) — fixtures from the VERBATIM claude capture
  events_cursor.go       # NEW (cursor PASS branch) — same pattern
  events_cursor_test.go  # NEW (cursor PASS branch)
  events_agy.go          # NEW (agy PASS branch) — same pattern
  events_agy_test.go     # NEW (agy PASS branch)
# MODIFIED: builtin.go (the three ctors — per-CLI EventStream + dated record, positive or negative),
#           events_ledger_test.go (dated entries, PASS branches only, map literal only),
#           events_verify_test.go (Phase 0: agy candidate + subtest + refined claude/cursor tokens)
# NEW (evidence): plan/022_856008a8cbb5/P2M2T1S3/research/<name>_capture_<date>.log (or the combined
#                 streamjson_capture_<date>.log + per-CLI re-run logs)
# Any FAIL branch: only its ctor's negative record + the evidence log. NOTHING else, per CLI.
```

### Known Gotchas of our codebase & Library Quirks

```text
# GOTCHA 0 (cursor's binary is `agent`, NOT `cursor`): builtinCursor sets Command/Detect "agent"
#   (verified: /home/dustin/.local/bin/agent, 2026.08.04-aaa8809). A `cursor` binary ALSO exists on
#   this machine — never invoke it in probes or docs; the harness renders from the manifest, so the
#   subtest named "cursor" runs `agent`. In captures/logs, `agent` IS cursor.

# GOTCHA 1 (THE NAMING TRAP — FR-S1, this task's headline risk): all three CLIs offer BOTH
#   --output-format json (single buffered result object — NOT progressive, DOES NOT QUALIFY) and
#   stream-json (progressive). S1's ≥500ms span check mechanically catches a buffered masquerade
#   (exit-burst). NEVER ship the json form; if a capture shows exit-burst on stream-json too,
#   that's a FAIL disposition (or try the partial-switch variant — record both observations).

# GOTCHA 2 (partial-message switches are part of the verified token set): claude
#   --include-partial-messages, cursor --stream-partial-output — both "(only works with --print
#   and) stream-json". The mode being verified INCLUDES its partial switch per FR-S1. The tokens
#   that pass the proofs are the tokens that ship in EventStream. If the bare form also passes,
#   prefer the FR-S1 full form (denser activity = stronger idle signal) and record the choice.

# GOTCHA 3 (claude's `result` event arrives AT completion — proof (i) rides on the EARLIER lines):
#   system/init at ~0ms and stream_event deltas during generation are what satisfy the span check;
#   the terminal `result` line is proof (ii)'s payload. If span fails withOUT the partial switch
#   but init→result spacing passes it, that still proves progressiveness — but a stream with ONLY
#   init-then-exit-burst-of-everything is borderline; prefer the partial-switch form and record the
#   gap analysis judgment.

# GOTCHA 4 (exit code is EVIDENCE, never asserted — FR-S3): claude may exit NONZERO on an invalid
#   model while cursor/agy may exit 0. Record verbatim; assert NOTHING about exit codes. The error
#   probe's assertable outcome is the CAPTURED error event (or an explicit 'none observed' note).

# GOTCHA 5 (STATELESS extractor): registry entries are singletons shared across concurrent roles
#   (decompose). No fields, no accumulators, no sync state — classify each line from its own bytes.
#   Partial-delta lines are EventIgnored (delta-only, NEVER accumulated; the terminal event carries
#   the whole message — same rule as pi's message_update).

# GOTCHA 6 (LAST terminal wins / terminal BEATS error): ParseEventStream keeps the LAST
#   EventTerminal and fires FR-S3 only when NO terminal exists. Keep each error branch
#   conservative — classify as EventError ONLY shapes the capture proved are hard failures (e.g.
#   claude result{is_error:true}; an abort/error event per the cursor/agy captures). An assistant
#   message that followed an error makes the run a SUCCESS by these rules.

# GOTCHA 7 (agy's PrintFlag is NON-NIL EMPTY and MUST STAY EMPTY): a bare -p is value-taking and
#   breaks agy's delivery (verified 2026-07-08). EventStream tokens alone switch the mode — do NOT
#   add -p to agy's manifest or tokens. agy is also Experimental:true and its DefaultModel is a
#   display LABEL taken verbatim ("Gemini 3.5 Flash (Low)"); if that label fails on this machine's
#   auth, `agy models` → STAGECOACH_REAL_MODEL_AGY=<working label>.

# GOTCHA 8 (cursor delivery is POSITIONAL): PromptDelivery "positional" — Render puts the payload
#   in Args, not stdin. probeRun handles this via the rendered spec (do not hand-roll an
#   invocation). The probe payload is a small fixed fixture, so argv limits are not a concern here.

# GOTCHA 9 (BuiltinManifests fresh-map-per-call): the harness renders TRIAL COPIES with EventStream
#   set — never write trial results back through BuiltinManifests. Production edits go in the
#   builtin<Name>() constructors themselves, behind the dated records.

# GOTCHA 10 (ledger is both-directions): TestEventStreamLedger fails a declaration without a dated
#   entry AND an entry without a declaration. Land each CLI's EventStream + its ledger entry in
#   the SAME commit. A FAIL-branch CLI gets NEITHER.

# GOTCHA 11 (agy exclusion is realagent's, not the event harness's): providerNames (realagent_test.
#   go:48) excludes agy for REAL agent tests and STAYS excluded — extend ONLY TestEventStreamVerify's
#   iteration (append "agy" locally). This extension was pre-authorized by S1's PRP ("S3 can extend
#   the table if it chooses to verify agy against the live binary").

# GOTCHA 12 (independence is a REQUIREMENT, not a nicety): one CLI's FAIL/absence never blocks the
#   others' PASS landings, and the report must state each of the three dispositions explicitly.
#   Do not batch the three verdicts into one all-or-nothing outcome.

# GOTCHA 13 (transient provider errors are re-runs, not dispositions): 5xx/overload/quota blips on
#   a HAPPY probe with a valid model → re-run and record. Repeated hard failure after retries with
#   a valid model is the UNAUTHENTICATED/failed-run disposition for THAT CLI only.
```

## Implementation Blueprint

### Data models and structure

No new production data models — the framework's `EventOutcome{Kind, Message, ErrText}` is the
shape. Each extractor has its own minimal unmarshal target (test-visible), fields adjusted to the
CAPTURE (the claude candidate below is doc-informed; cursor/agy follow their captures):

```go
// internal/provider/events_claude.go  (cursor/agy: same shape, capture-derived fields)
// claude event-stream extractor (§9.30 FR-S1–FR-S3) — VERIFIED <DATE> via the S1 harness
// (`STAGECOACH_RUN_REAL=1 ... -run TestEventStreamVerify/claude -v`; evidence:
// plan/022_856008a8cbb5/P2M2T1S3/research/<log>; claude <version>; tokens
// --output-format stream-json --include-partial-messages). Capture is the authority (Gotcha 5 of
// the S3 PRP): shapes below per the <DATE> capture; docs are design input.
func init() { RegisterEventExtractor("claude", claudeEventExtractor{}) }

type claudeEventExtractor struct{} // STATELESS (events.go contract)

// claudeEventLine — minimal unmarshal target; only the fields the decisions need.
// claude candidate (per headless docs, PENDING capture confirmation):
type claudeEventLine struct {
	Type    string `json:"type"`    // "system" | "stream_event" | "assistant" | "result" | …
	Subtype string `json:"subtype"` // result: "success" | "error_*"
	Result  string `json:"result"`  // result: the final text / error text
	IsError bool   `json:"is_error"`
}

func (claudeEventExtractor) Extract(line string) EventOutcome {
	var ev claudeEventLine
	if err := json.Unmarshal([]byte(line), &ev); err != nil || ev.Type == "" {
		return EventOutcome{Kind: EventIgnored} // blank / non-JSON / garbage — lenient
	}
	switch ev.Type {
	case "result":
		if ev.IsError || strings.HasPrefix(ev.Subtype, "error") {
			msg := ev.Result
			if msg == "" { msg = "claude result event reported " + ev.Subtype }
			return EventOutcome{Kind: EventError, ErrText: msg}
		}
		return EventOutcome{Kind: EventTerminal, Message: strings.TrimSpace(ev.Result)}
	default:
		// system/init, stream_event partial deltas (delta-only — NEVER accumulate), assistant
		// message blocks, tool events, unknown — everything unproved stays EventIgnored.
		return EventOutcome{Kind: EventIgnored}
	}
}
```

(If a capture shows the terminal text living elsewhere — e.g. an assistant message's content
blocks à la pi — assemble from there; follow the capture, never the candidate above.)

### Implementation Tasks (ordered by dependencies)

```yaml
Task 0: PRECONDITION CHECK — harness landed; CLIs runnable
  - RUN: ls internal/generate/events_verify_test.go internal/provider/events_ledger_test.go \
         internal/provider/events_pi.go
  - EXPECT: all exist (S1+S2 landed). If not: STOP and report.
  - RUN: command -v claude agent agy && claude --help | grep -c include-partial-messages && \
         agent --help | grep -c stream-partial-output && agy --help | grep -c 'output-format'
  - EXPECT: all three binaries + all three flags present (verified 2026-10-20; cursor runs the
    binary `agent`). Any absent CLI → that CLI's ABSENT disposition branch directly.

Task 1: PHASE 0 — extend the harness table (the pre-authorized minimal edit)
  - EDIT internal/generate/events_verify_test.go:
    (a) eventCandidates += "agy": {flags: []string{"--output-format", "stream-json"}}
    (b) TestEventStreamVerify iterates append(providerNames, "agy") — providerNames UNTOUCHED
    (c) one-sentence runbook-header note: event-verify subtests now include agy (S3 extension);
        realagent's agy exclusion unchanged.
  - VALIDATE: go vet -tags integration_real ./internal/generate/ && \
    go test -tags integration_real ./internal/generate/ -run TestEventStreamVerify -v   # SKIP cleanly
  - VALIDATE (ledger untouched-green): go test ./internal/provider/ -run TestEventStreamLedger -v

Task 2: RUN the three dated empirical verifications (Phase 1 — no production code changes)
  - RUN the combined command from the 'What' section (env overrides carry the FULL FR-S1 token
    forms) with -run 'TestEventStreamVerify/(claude|cursor|agy)' -v -timeout 15m, tee'd to
    plan/022_856008a8cbb5/P2M2T1S3/research/streamjson_capture_$(date +%Y-%m-%d).log
  - Re-run per CLI as needed (-run 'TestEventStreamVerify/<name>'); keep each CLI's final evidence
    (happy + error probe + gap table + emitted recording template) — split per-CLI logs if cleaner.
  - READ each output against the three proofs + the gotchas (naming trap Gotcha 1; span/borderline
    Gotcha 3; exit-code-as-evidence Gotcha 4; transient re-run Gotcha 13).

Task 3: DECIDE each disposition (mechanical, independent — Gotcha 12)
  - Per CLI: PASS iff (i) span proof AND (ii) a terminal assistant-message event captured AND
    (iii) the error probe captured (error event observed, OR 'none observed' + exit code recorded).
  - Record each decision + the capture-log line numbers in the evidence notes.

Task 4: PER PASSING CLI — land the population (repeat independently per CLI)
  - CREATE internal/provider/events_<name>.go per the blueprint (stateless; capture-shaped;
    dated doc comment; conservative error branch — Gotchas 5/6).
  - MODIFY internal/provider/builtin.go <builtinName>(): EventStream: <verified tokens> + the
    filled recording template pasted into the ctor doc comment (Mode A). claude/cursor tokens
    include the partial switch IF that form passed; agy NEVER gains -p (Gotcha 7).
  - MODIFY internal/provider/events_ledger_test.go: "<name>": "<date>" (same commit as the
    declaration — Gotcha 10).
  - CREATE internal/provider/events_<name>_test.go: verbatim-capture fixtures per the S2
    events_pi_test.go pattern (sentinel terminal assert, error fixtures, ignored shapes incl. a
    partial-delta line if captured, composite ParseEventStream, LookupEventExtractor,
    EventErrorHint).
  - RE-RUN Phase B for that CLI: STAGECOACH_RUN_REAL=1 go test -tags integration_real
    ./internal/generate/ -run 'TestEventStreamVerify/<name>' -v — Phase B must go GREEN
    (sentinel assembled; EventErrorHint fires). RED→GREEN complete for that CLI.
  - REFINE the harness table entry for that CLI to the verified token form (Phase 0 step 3).

Task 5: PER FAILING/ABSENT CLI — land the negative record (independently)
  - That ctor's doc comment gains the dated NEGATIVE record (exact command + date + version,
    which proof failed, verbatim counter-evidence, retry conditions). NO EventStream, NO ledger
    entry, NO extractor, NO fixtures for it. The harness table keeps/refines only per evidence.

Task 6: FINAL VALIDATION + scope guard
  - RUN: go build ./... && go vet ./internal/provider/... && \
    go vet -tags integration_real ./internal/generate/ && \
    go test ./internal/provider/... ./internal/generate/... -race && gofmt -l internal/ | wc -l
  - EXPECT: clean / zero.
  - RUN: git status --porcelain — assert ONLY the sanctioned set (events_<name>{,_test}.go for
    passing CLIs; builtin.go; events_ledger_test.go; events_verify_test.go; research/ logs are
    untracked plan files outside the repo's code paths).
  - RUN: go test ./internal/provider/ -run TestEventStreamLedger -v — GREEN on the FINAL mixed
    ledger state.
```

### Implementation Patterns & Key Details

```go
// PATTERN (per-CLI extractor skeleton — replicate events_pi.go's landed structure):
func init() { RegisterEventExtractor("<name>", <name>EventExtractor{}) }
type <name>EventExtractor struct{} // STATELESS — no fields, ever
func (<name>EventExtractor) Extract(line string) EventOutcome {
    var ev <name>EventLine
    if err := json.Unmarshal([]byte(line), &ev); err != nil || ev.Type == "" {
        return EventOutcome{Kind: EventIgnored} // lenient; no error return exists in the contract
    }
    // classify: captured-terminal → EventTerminal{Message}; captured-error → EventError{ErrText};
    // EVERYTHING else → EventIgnored. Unknown-but-valid-JSON lines are Ignored, never errors.
}

// PATTERN (manifest field + record — replicate builtinPi's landed form):
// EVENT-STREAM (§9.30 FR-S1/FR-S2) — VERIFIED <DATE> via the S1 harness (<cli> <version>);
// extractor: events_<name>.go. Progressive; terminal = <shape>; errors in-stream (FR-S3).
// See the ctor doc comment record above for the full dated evidence.
EventStream: []string{"--output-format", "stream-json", /* + partial switch if that form passed */},

// GOTCHA (Render composition, verified render.go:171-175): EventStream tokens append AFTER
// print/bare/model flags — claude/cursor already emit -p (required by --output-format); agy has
// an EMPTY PrintFlag and needs none (its stream mode is print-mode-native via stdin). Do NOT
// touch PrintFlag/BareFlags/TooledFlags in any of the three ctors — EventStream is purely additive.
```

### Integration Points

```yaml
REGISTRY:
  - pattern: "init() { RegisterEventExtractor(\"claude\", claudeEventExtractor{}) } — one file per
    CLI, mirroring events_pi.go; registration IS the activation (parse.go already routes)."
MANIFESTS:
  - add to: "internal/provider/builtin.go — builtinClaude() (:150), builtinAgy() (:249),
    builtinCursor() (:424): EventStream field + dated ctor-header record (positive or negative)"
  - pattern: "EventStream: []string{...} placed at the Output/StripCodeFence block, mirroring
    builtinPi; agy's PrintFlag stays strPtr(\"\") — NON-NIL EMPTY (Gotcha 7)"
LEDGER:
  - add to: "internal/provider/events_ledger_test.go — eventStreamLedger map literal: dated
    entries for PASSING CLIs only, same commit as each declaration"
HARNESS:
  - edit: "internal/generate/events_verify_test.go — eventCandidates agy entry + refined
    claude/cursor token forms + subtest list append(providerNames, \"agy\"); nothing else"
EVIDENCE:
  - write: "plan/022_856008a8cbb5/P2M2T1S3/research/ — capture logs (t.Logf output incl. the
    emitted recording templates); this is the durable dated evidence FR-S2 requires"
```

## Validation Loop

### Level 1: Syntax & Style (Immediate Feedback)

```bash
# Go project — ruff/mypy N/A. After each file creation/edit:
go build ./...
go vet ./internal/provider/
go vet -tags integration_real ./internal/generate/
gofmt -l internal/ | wc -l        # expect 0
# Expected: zero errors. If errors exist, READ output and fix before proceeding.
```

### Level 2: Unit Tests (Component Validation)

```bash
# Per passing CLI's new fixtures + the ledger guard + always-on suites:
go test ./internal/provider/ -run 'TestEventStreamLedger' -v
go test ./internal/provider/... -race
go test ./internal/generate/... -race
# Expected: all green; TestEventStreamLedger green on the FINAL mixed state (e.g. pi+claude+cursor
# entries, no agy entry if agy failed) — declaration ⇔ ledger, both directions, per CLI.
```

### Level 3: Integration Testing (the empirical runs — THIS task's core)

```bash
# The harness without the env gate must SKIP cleanly (never FAIL):
go test -tags integration_real ./internal/generate/ -run TestEventStreamVerify -v

# Phase 1 (per CLI, dated, evidence tee'd to research/):
STAGECOACH_RUN_REAL=1 \
STAGECOACH_VERIFY_EVENT_FLAGS_CLAUDE='--output-format stream-json --include-partial-messages' \
STAGECOACH_VERIFY_EVENT_FLAGS_CURSOR='--output-format stream-json --stream-partial-output' \
STAGECOACH_VERIFY_EVENT_FLAGS_AGY='--output-format stream-json' \
go test -tags integration_real ./internal/generate/ \
  -run 'TestEventStreamVerify/(claude|cursor|agy)' -v -timeout 15m

# Phase B re-run per PASSING CLI (after its extractor lands — must be GREEN, red→green complete):
STAGECOACH_RUN_REAL=1 go test -tags integration_real ./internal/generate/ \
  -run 'TestEventStreamVerify/<name>' -v -timeout 10m

# Optional per-CLI model overrides if a default is unusable (record any override used):
#   STAGECOACH_REAL_MODEL_CURSOR=<entitlement-available model>
#   STAGECOACH_REAL_MODEL_AGY='<label from `agy models`>'
# Expected: Phase A captures with (i) span PASS, (ii) verbatim terminal lines, (iii) error probe
# evidence; Phase B asserts sentinel assembly + EventErrorHint per passing CLI.
```

### Level 4: Creative & Domain-Specific Validation

```bash
# The FR-S2 judgment duties (recorded in each disposition record, not just executed):
# - The heartbeat/sparse judgment: read each capture's max-gap/offset table; claude-with-partials
#   should be dense; cursor deltas mid-stream; agy unknown — WRITE the judgment per CLI.
# - The naming-trap check: confirm each PASSed capture genuinely shows DURING-generation bytes
#   (not exit-burst); if borderline, record the gap analysis that justifies the verdict.
# - The capture-vs-docs delta: where a captured shape differs from any doc-informed candidate
#   (claude especially), the EXTRACTOR follows the capture and the difference goes in the record.
# Ledger state consistency (final): go test ./internal/provider/ -run TestEventStreamLedger -v
```

## Final Validation Checklist

### Technical Validation

- [ ] Level 1 clean: `go build ./...`, `go vet` (both tag sets), gofmt zero diffs
- [ ] Level 2 green: `go test ./internal/provider/... ./internal/generate/... -race`
- [ ] Level 3 executed: Phase 1 dated runs per CLI, evidence saved to research/; Phase B green per
      passing CLI; harness SKIPs cleanly without the env gate
- [ ] `TestEventStreamLedger` green on the final mixed ledger state

### Feature Validation

- [ ] Three dispositions each recorded + dated in builtin.go ctor doc comments (Mode A — positive
      records with full evidence, negative records with counter-evidence + retry conditions)
- [ ] Each PASS: EventStream tokens == the exact token form that passed the proofs; extractor
      registered + fixture tests from verbatim captures; ledger entry same commit
- [ ] Each FAIL/ABSENT: nothing populated for that CLI; independence preserved (Gotcha 12)
- [ ] Phase 0 harness extension landed (agy subtest + refined tokens); providerNames untouched
- [ ] All success criteria from the "What" section met

### Code Quality Validation

- [ ] events_<name>.go files follow events_pi.go's landed pattern (stateless, lenient, dated
      header, conservative error branch)
- [ ] builtin.go edits EXTEND existing ctor headers (never replace); agy's PrintFlag unchanged
- [ ] No render/parse/executor changes; no edits to events_pi*, realagent_test.go, S2's files
- [ ] Ledger edits are map-literal only

### Documentation & Deployment

- [ ] The dated ctor records ARE the documentation (Mode A) — no separate docs file in this task
- [ ] Evidence logs + any model/token overrides recorded in research/
- [ ] Implementation report states each of the three dispositions explicitly

---

## Anti-Patterns to Avoid

- ❌ Don't ship the buffered `--output-format json` form (or any exit-burst capture) — the naming
  trap is the one thing this task must never fall for (FR-S1)
- ❌ Don't assert exit codes anywhere (FR-S3's premise — they're evidence, not criteria)
- ❌ Don't accumulate partial-delta text — the terminal event carries the whole message
- ❌ Don't couple the three dispositions (a failing agy must not block claude/cursor)
- ❌ Don't add state to an extractor (registry singletons are shared by concurrent roles)
- ❌ Don't touch PrintFlag/BareFlags/TooledFlags/providerNames/realagent's agy exclusion
- ❌ Don't populate any EventStream without its dated ledger entry (same commit — the guard is red)
- ❌ Don't improvise a private probe if the harness is absent — STOP and report (the protocol's
  value is its uniformity across S2–S5)
- ❌ Don't let doc-informed shapes override the capture — the capture is the authority

---

**Confidence Score**: 8/10 — the protocol, framework, landed S2 template, and CLI ground truth are
all verified live on this machine; the residual risk is inherent to the task (each CLI's actual
runtime stream may fail a proof, or an account/auth limitation may force a negative disposition —
which the PRP treats as an equally valid outcome, not a failure).
