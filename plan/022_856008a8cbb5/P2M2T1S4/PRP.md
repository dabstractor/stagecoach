name: "P2.M2.T1.S4 — codex (--json) verification + heartbeat judgment (§9.30 FR-S1/S2/S3, → G30)"
description: |

  The EMPIRICAL, machine-local verification of `codex exec --json` (JSONL events) and the landing
  of codex's event-stream disposition WITH the heartbeat judgment recorded. Codex is installed
  (codex-cli 0.147.0 at /home/dustin/.local/bin/codex — manifest last verified against 0.143.0),
  but the machine's codex auth (an api.openai.com API key) currently has NO usable model: the
  config default glm-5.2 404s, every reachable OpenAI model fails with "no credits remaining",
  gpt-5.4-nano 400s on a tool incompatibility (pre-research matrix, 2026-10-20, in this task's
  research/). FR-S2 therefore CANNOT be satisfied today → the expected disposition is BLOCKED
  (ship NO event_stream; no extractor; no ledger entry) with a dated record in builtinCodex's doc
  comment (Mode A) carrying: the captured in-stream error shapes (turn.failed terminal failure;
  Reconnecting N/5 retry events; error-grade item.completed items — future-extractor design
  input), the HEARTBEAT JUDGMENT (the §9.30/FR-A2 letter — steady ~27B/~2s stderr heartbeat — did
  NOT reproduce in the 2026-10-20 capture; its SPIRIT is confirmed: periodic non-progress stdout
  retry events would keep an idle clock alive, which only the 600s hard cap bounds), and the
  re-run conditions. The PRP keeps the PASS and FAIL branches FULLY specified in case a working
  model/auth exists at implementation time (PASS ⇒ events_codex.go extractor + EventStream
  tokens + dated VERIFIED record + ledger entry + fixtures + Phase B green, following S2's landed
  pi pattern exactly; FAIL ⇒ dated negative record). TWO pre-authorized minimal harness edits are
  REQUIRED before any codex run is interpretable: (1) `git init -q` the probe dir in probeRun —
  S1's bare t.TempDir() is REFUSED by codex ("Not inside a trusted directory and
  --skip-git-repo-check was not specified"), which without the fix masquerades as a proof-(i)
  failure (a false-negative trap); (2) none else — the candidate table already has codex
  `{"--json"}`. CRITICAL judgment rule this task exists to enforce: codex's FAILING runs
  mechanically PASS the harness's progressiveness check (retry events span 25s at distinct
  offsets) — a mechanical pass is NOT sufficient; PASS additionally requires the happy probe to
  actually PRODUCE the sentinel (stagecoach-event-verify) in a terminal agent message, and the
  gap analysis must confirm the progressive lines are generation-correlated, not heartbeat/retry
  cadence. Mock: none (empirical). Docs: Mode A only (the dated builtinCodex header comment).

---

## Goal

**Feature Goal**: codex's `--json` event-mode disposition is decided EMPIRICALLY on a dated run of
S1's landed harness (TestEventStreamVerify/codex), with the three FR-S2 proofs — (i) progressive
emission BEYOND the heartbeat during real generation, (ii) the terminal-event shape, (iii)
in-stream error surfacing — either proven and populated, or disproven/blocked and recorded. The
heartbeat judgment (liveness vs progress; §9.30's recorded codex pitfall) is CONFIRMED or
REFUTED empirically and recorded with the date, never assumed.

**Deliverable** (branch-dependent, all complete deliverables):
- ALWAYS: (1) the minimal harness fix — `git init -q` the probe dir in
  `internal/generate/events_verify_test.go`'s `probeRun` (scoped edit; see Integration Points for
  the S3 merge-adjacency note); (2) the dated empirical run log(s) saved to
  `plan/022_856008a8cbb5/P2M2T1S4/research/codex_capture_<date>.log`; (3) the dated disposition
  record pasted into `internal/provider/builtin.go`'s `builtinCodex()` doc comment (Mode A — the
  record IS the documentation), including the heartbeat judgment.
- BRANCH BLOCKED (EXPECTED today — no usable model): the record states the blocking condition,
  the captured error shapes, the heartbeat judgment, and re-run conditions. NO EventStream, NO
  extractor, NO ledger entry, NO fixtures. Ledger stays green (nothing declared for codex).
- BRANCH PASS (a working model exists at impl time): additionally (4) NEW
  `internal/provider/events_codex.go` (init-registered, stateless, capture-shaped Extractor);
  (5) `builtinCodex()` gains `EventStream: []string{"--json"}` (+ inline comment) and the dated
  VERIFIED record; (6) ledger entry `"codex": "<date>"` in `eventStreamLedger`; (7) NEW
  `internal/provider/events_codex_test.go` (verbatim-capture fixtures); (8) Phase B harness
  re-run GREEN (sentinel assembles via ParseOutput; EventErrorHint fires on the error capture).
- BRANCH FAIL (mode disqualified — e.g. heartbeat-only/exit-burst emission): the dated negative
  record with verbatim counter-evidence; no population (same shape as BLOCKED minus the auth
  framing).

**Success Definition**: the disposition is dated, recorded, and reproducible; the heartbeat
judgment is grounded in the capture's offset table (not in the spec's prior claim); every
populated claim (PASS branch) is backed by its capture (FR-S2); `TestEventStreamLedger` GREEN;
all always-on suites green; only sanctioned files touched; the harness codex subtest is RUNNABLE
(the git-init fix landed — without it no codex evidence is interpretable at all).

## User Persona (if applicable)

**Target User**: The stagecoach maintainer/verifier executing the FR-S2 population plan (and the
orchestrator marking P2.M2.T1.S4 done).

**Use Case**: Fourth verification slice (pi passed 2026-10-20; claude/cursor/agy = S3 in flight
in parallel). The maintainer lands the harness cwd fix, runs the dated codex probe, reads the
timestamped evidence against the decision tree (BLOCKED expected on this machine's auth today),
lands the disposition record — or, if a working model appeared, runs the full red→green loop.

**User Journey**: fix probeRun cwd → run `TestEventStreamVerify/codex` dated → read offset table +
shapes → decide per the mechanical criteria AND the sentinel gate (a failing run's retry cadence
mechanically passes proof (i) — that is the trap) → land the branch's file set → suites green →
commit with the disposition named.

**Pain Points Addressed**: codex's failures today surface as opaque empty-stdout parse errors
(FR-S3); its stderr heartbeat + retry activity make idle detection unreliable as a progress
signal (FR-A2); nothing about its `--json` mode is recorded (FR-S2 forbids speculation). This
task converts the unknowns into dated facts — or an honest BLOCKED record with re-run conditions.

## Why

- **The heartbeat judgment is the item's core, and it must be earned empirically**: §9.30/FR-A2
  records codex emitting a steady ~27-byte stderr heartbeat every ~2s plus periodic ~1.1MB file
  re-reads. The 2026-10-20 pre-research (research/findings.md §4) did NOT reproduce the letter of
  that claim (stderr = one 29B line across a 25s failing run) but DID confirm its spirit (periodic
  non-progress "Reconnecting" stdout events at ~1.5–4s cadence). The judgment recorded with the
  disposition must state what the capture shows — confirm, refute, or refine the spec's framing.
- **FR-S2's verification bar is the gate, and today it cannot be met**: no usable model on this
  machine (findings §2) ⇒ proofs (i)/(ii) are unmeasurable ⇒ declaring event_stream is FORBIDDEN.
  The honest disposition is BLOCKED, not a guess. The item contract itself says: installed codex
  else "ship [] + record" — no-usable-model is the moral equivalent of unrunnable.
- **The harness has a codex-specific false-negative trap**: S1's probeRun uses a bare t.TempDir()
  which codex refuses (findings §1). Unfixed, the subtest "fails" proof (i) for a reason unrelated
  to streaming — this task MUST fix it before interpreting anything, or the disposition would be
  built on an artifact.
- **Codex is the provider where the harness's mechanical pass can lie**: a FAILING codex run
  (retry loop → turn.failed) emits ≥2 lines at distinct offsets spanning ~25s — mechanically
  "progressive". The human judgment this item names is exactly the discrimination the machine
  check cannot make: generation-correlated emission vs liveness/retry cadence.
- **The registry is filling**: pi passed (ledger 2026-10-20); S3 lands claude/cursor/agy in
  parallel; codex (this) and opencode (S5) follow. A BLOCKED codex is a complete, honest state —
  FR-S4: no provider is required to migrate; print-mode codex stays fully supported.

## What

A three-phase task: **Phase 0** — the minimal harness fix (git-init the probe dir; without it no
codex run is interpretable); **Phase 1** — the dated empirical run(s) through S1's harness;
**Phase 2** — the disposition per the decision tree. All criteria mechanical except the one
judgment this item exists for (heartbeat/generation discrimination), which is made against the
captured offset table and recorded.

### Decision tree (evaluate in order, record the first that matches)

```
Run the dated happy-path probe (Phase 1).
├─ codex not on $PATH (IsInstalled skip)  → ABSENT disposition: dated negative record (item
│   contract: "else ship [] + record"). Not expected — 0.147.0 installed.
├─ Happy probe TERMINAL FAILURE (turn.failed / no sentinel produced — incl. the no-credits /
│   no-access conditions pre-captured 2026-10-20) → BLOCKED disposition:
│   no population; dated record + captured error shapes + heartbeat judgment + re-run
│   conditions. EXPECTED BRANCH on this machine today.
│   - Try ≥3 candidate models before concluding (config default glm-5.2 + the matrix in
│     findings §2 are already exhausted as of 2026-10-20; a NEW working model is required).
├─ Happy probe PRODUCES the sentinel AND the offset table shows generation-correlated
│   emission (item/delta events during token production, not only periodic retry/liveness
│   cadence) AND the error probe surfaces an in-stream error shape → PASS disposition:
│   full population (extractor + tokens + record + ledger + fixtures + Phase B green).
└─ Happy probe produces the sentinel but emission is heartbeat-only/exit-burst
   (periodic fixed-cadence events with no generation correlation, or all lines at exit)
   → FAIL disposition: no population; dated negative record with the offset table as
   counter-evidence; FR-A2's hard cap remains codex's bound (print mode stays).
```

**The sentinel gate (PASS-blocking, stated once, load-bearing)**: no disposition is PASS unless
the happy probe's stream contains a terminal assistant-message event whose text contains
`stagecoach-event-verify`. A mechanically-green span check on a run that ended in `turn.failed`
is NOT a pass — it is BLOCKED/FAIL evidence. The harness's proof-(i) check alone cannot make
this discrimination; the human reads the verbatim dump.

### Success Criteria
- [ ] Phase 0: `probeRun` git-inits its temp dir (comment citing the codex check + the
      realagent initRepo precedent); the codex subtest runs past codex's directory check
      (events observed, not the "Not inside a trusted directory" refusal).
- [ ] Phase 1: dated run(s) executed; full t.Logf evidence saved under
      `plan/022_856008a8cbb5/P2M2T1S4/research/` (tee pattern below).
- [ ] Phase 2: exactly one disposition landed per the decision tree, recorded with date + CLI
      version, INCLUDING the heartbeat judgment field (what the capture shows about liveness vs
      progress; whether the §9.30 ~27B/2s stderr letter reproduced).
- [ ] BLOCKED/FAIL: NO EventStream on `builtinCodex()`, no events_codex.go, no ledger entry —
      `TestEventStreamLedger` GREEN; the record names the blocking condition and re-run
      conditions verbatim.
- [ ] PASS: extractor registered (stateless, capture-shaped, init), manifest tokens + dated
      record landed, ledger entry added, fixture tests green, Phase B re-run green.
- [ ] `go build ./...`, `go vet ./internal/provider/...`, `go vet -tags integration_real
      ./internal/generate/`, `go test ./internal/provider/... ./internal/generate/... -race`,
      gofmt — all clean; only sanctioned files touched.

## All Needed Context

### Context Completeness Check
_If someone knew nothing about this codebase, would they have everything needed to implement this
successfully?_ **Yes** — the dated machine ground truth (codex 0.147.0's exact refusal text, the
model-failure matrix, the verbatim error shapes, the heartbeat evidence — all captured in this
task's research/ on 2026-10-20), the harness commands + env knobs (verified against the landed
file), the landed framework API (events.go signatures), S2's landed PASS pattern (events_pi.go +
builtinPi record + ledger entry as live templates), the current builtinCodex manifest slice, the
three branch file sets, and the merge-adjacency boundary against S3's in-flight edits. The
inherent unknown — whether a working model exists at impl time — is exactly what the decision
tree branches on.

### Documentation & References

```yaml
# MUST READ — this task's dated empirical pre-research (the machine ground truth).
- docfile: plan/022_856008a8cbb5/P2M2T1S4/research/findings.md
  why: "§1 the harness cwd trap + the verified git-init fix (THE Phase 0 edit); §2 the
        no-usable-model matrix (BLOCKED is the expected branch; re-run conditions); §3 the
        captured error shapes verbatim (turn.failed / Reconnecting N/5 / error item.completed)
        + future-extractor severity guidance; §4 the heartbeat judgment evidence (letter
        UNREPRODUCED, spirit CONFIRMED — the judgment this task records); §5 framework +
        pattern ground truth (harness knobs, realDefaults codex {\"\",\"\"}, S2 pattern pointers,
        S3 merge boundary)."
- docfile: plan/022_856008a8cbb5/P2M2T1S4/research/codex_capture_2026-10-20.log
  why: "The raw dated captures (RUN 1 glm-5.2 full JSONL; RUN 2 gpt-5.5 timestamped no-credits
        run; RUN 4 the cwd workarounds). Paste-able verbatim evidence for the record; the
        2026-10-22+ re-run log will sit alongside it."

# MUST READ — the protocol this task executes (S1's landed harness = the runbook).
- docfile: plan/022_856008a8cbb5/P2M2T1S1/PRP.md
  section: "Implementation Blueprint (the three proofs' mechanical criteria; the recording
            template; the ledger's role) — the harness file itself carries the same runbook in
            its header."
- file: internal/generate/events_verify_test.go
  why: "THE harness: header runbook; codex candidate {\"--json\"} (~:95); verifyEventFlags/
        verifyModel env knobs; probeRun (~:150-215 — the Phase 0 edit lands at its cmd.Dir);
        gapSummary/offsetTable (the judgment's input); the mechanical proof-(i) check (which a
        failing codex run PASSES — the trap this PRP's sentinel gate closes); Phase B
        (real-extractor trial + SKIP-with-pointer when unregistered); emitRecordingTemplate."
  gotcha: "S3 (parallel, in flight) also edits this file — agy candidate entry + the subtest
           loop + a header sentence. Keep S4's edit scoped to probeRun's dir setup; do not
           touch eventCandidates (codex's entry is already correct) or the loop."

# MUST READ — the spec this task verifies against.
- docfile: plan/022_856008a8cbb5/prd_snapshot.md
  section: "§9.30 (line ~659): FR-S1 (codex `--json` JSONL events; the naming trap), FR-S2 (the
            verification bar + codex's recorded heartbeat pitfall: 'the read-counter channel
            remains the honest signal even in event mode'), FR-S3 (in-stream errors; exit codes
            unreliable), FR-A2 (hard cap 600s bounds false-alive pathologies — codex's ~27B/2s
            heartbeat + ~1.1MB re-reads are the named examples), FR-S4 (no provider required to
            migrate; print mode stays fully supported — the BLOCKED branch's license)."

# MUST READ — the landed PASS pattern (copy its shape exactly in the PASS branch).
- file: internal/provider/events_pi.go
  why: "S2's landed extractor: dated doc comment citing the harness run + capture log + CLI
        version; CAPTURED SHAPES block (terminal/error/ignored); init() → RegisterEventExtractor;
        stateless Extract with lenient EventIgnored defaults. The PASS-branch events_codex.go
        mirrors this against codex's captured shapes."
- file: internal/provider/builtin.go
  why: "builtinPi()'s EVENT-STREAM VERIFIED record block (~:49-63) + the EventStream field with
        inline comment (~:128-131) — the two paste targets' live template. builtinCodex()
        (~:336-411) — the manifest this task dispositions; its doc comment currently ends with
        the CHROME-DISABLE paragraph; the EVENT-STREAM record (any branch) appends after it."
  gotcha: "Extend the existing doc comment — never replace the 2026-07-08 integration record or
           the two §12.7 revision notes; they remain true for print mode."
- file: internal/provider/events_ledger_test.go
  why: "eventStreamLedger (currently {\"pi\": \"2026-10-20\"}) — PASS branch adds
        \"codex\": \"<date>\"; BLOCKED/FAIL branches add NOTHING (ledger mirrors declarations)."
- file: internal/provider/events.go
  why: "The framework API: EventKind/EventOutcome/Extractor, ParseEventStream (last-terminal
        wins; terminal beats error; first error recorded), EventErrorHint (FR-S3). No edits in
        any branch."

# CONTEXT — the parallel sibling (its outputs are assumed landed; do not duplicate).
- docfile: plan/022_856008a8cbb5/P2M2T1S3/PRP.md
  why: "S3 (claude/cursor/agy) runs in parallel: it edits events_verify_test.go (agy candidate +
        subtest loop), adds events_{claude,cursor,agy}.go + fixtures, extends the ledger with
        its own dated keys, and appends records to builtinClaude/builtinCursor/builtinAgy. S4's
        touch points are disjoint: probeRun's dir setup (harness), builtinCodex (record/tokens),
        events_codex.go + events_codex_test.go (PASS only), the ledger's codex key (PASS only),
        this task's research/ dir."
  gotcha: "If S3 has not landed when S4 starts, code against the current tree — S4's edits do
           not depend on any S3 output. Ledger collisions are impossible (different keys)."

# CONTEXT — the gating/fixture precedent.
- file: internal/generate/realagent_test.go
  why: "initRepo(t, repo) (~:112 context) — the git-init fixture precedent Phase 0 mirrors;
        realDefaults[\"codex\"] = {\"\", \"\"} (~:43) — the happy probe renders WITHOUT -m (uses
        ~/.codex/config.toml's model = glm-5.2 today ⇒ guaranteed 404 unless
        STAGECOACH_REAL_MODEL_CODEX is set to a working model)."
```

### Current Codebase tree (relevant slice)

```bash
internal/generate/events_verify_test.go   # S1's harness (runbook header; codex subtest live)
internal/generate/realagent_test.go       # initRepo precedent + realDefaults
internal/provider/events.go               # framework API (read-only for this task)
internal/provider/events_pi.go            # S2's landed extractor (the PASS template)
internal/provider/events_ledger_test.go   # ledger {"pi": "2026-10-20"} (+S3's keys in flight)
internal/provider/builtin.go              # builtinCodex() ~:336-411 — the disposition target
plan/022_856008a8cbb5/P2M2T1S4/research/  # findings.md + codex_capture_2026-10-20.log (landed)
```

### Desired Codebase tree (by branch)

```bash
# ALWAYS (both/all branches):
internal/generate/events_verify_test.go   # MODIFIED — probeRun git-inits its temp dir (scoped)
internal/provider/builtin.go              # MODIFIED — builtinCodex() doc comment: dated record
plan/022_856008a8cbb5/P2M2T1S4/research/codex_capture_<date>.log   # NEW — the impl-time run log

# PASS branch ONLY (a working model existed):
internal/provider/events_codex.go         # NEW — init-registered stateless extractor
internal/provider/events_codex_test.go    # NEW — verbatim-capture fixture tests
internal/provider/builtin.go              #   + EventStream: []string{"--json"} field
internal/provider/events_ledger_test.go   #   + "codex": "<date>"

# NOT touched in any branch: events.go, parse.go, executor.go, render.go, registry.go,
#   realagent_test.go, S3's files (events_{claude,cursor,agy}*.go), docs/, providers/*.toml,
#   spec/, plan/ (outside this task's research/), tasks.json
```

### Known Gotchas of our codebase & Library Quirks

```go
// CRITICAL (the false-negative trap — fix BEFORE interpreting any codex result): probeRun's
//   cmd.Dir = t.TempDir() is NOT a git repo; codex exec REFUSES: "Not inside a trusted directory
//   and --skip-git-repo-check was not specified." (verified 2026-10-20, 0.147.0). No events are
//   emitted — the harness then fails proof (i) with a NOT-progressive message that is a cwd
//   artifact, not a stream property. FIX: git init -q the dir (verified sufficient — codex runs
//   in an untrusted, empty-but-initialised repo; no identity/commits needed; mirrors realagent's
//   initRepo). Do NOT add --skip-git-repo-check to the trial flags — it is a run-context flag
//   that must never leak into shipped EventStream tokens (production runs inside real repos).

// CRITICAL (the false-POSITIVE trap — the judgment this item exists for): a FAILING codex run
//   mechanically PASSES proof (i): thread.started/item/turn.started at ~0.1s, then
//   "Reconnecting... N/5" events at ~1.5–4s cadence, turn.failed at ~25s — ≥2 lines, distinct
//   offsets, span ≫ 500ms. A span-check green + turn.failed + no sentinel = BLOCKED/FAIL, NEVER
//   PASS. The PASS gate is the SENTINEL: a terminal assistant-message event containing
//   "stagecoach-event-verify" (plus generation-correlated emission in the offset table).

// CRITICAL (the heartbeat letter vs spirit): §9.30/FR-A2's "~27-byte stderr heartbeat every ~2s"
//   did NOT reproduce on 2026-10-20 (0.147.0): stderr = one 29B line over a 25s failing run.
//   The judgment must record what the IMPL-TIME capture shows — confirm, refute, or refine —
//   with the letter's status stated explicitly. The SPIRIT (periodic non-progress activity that
//   would keep an idle clock alive; only the 600s hard cap bounds it) WAS observed via the
//   retry cadence; say so with the measured gaps. Never copy the spec's claim into the record
//   as if the capture proved it.

// GOTCHA (stderr pipe artifacts): piping codex stdout through `head` makes codex PANIC on broken
//   pipe (stdio.rs:116 in stderr) and pollutes the evidence. The harness reads the full stream
//   (fine); manual probes must too — tee to a file, post-filter locally.

// GOTCHA (codex's error shapes are SEVERITY-MIXED — future-extractor guidance to record):
//   item.completed{item.type:"error"} fires for a BENIGN model-metadata warning ("Model metadata
//   for `glm-5.2` not found. Defaulting…") on every non-OpenAI model AND for a transport notice
//   ("Falling back from WebSockets to HTTPS…") AND for hard API errors. type:"error" carries the
//   Reconnecting retry ladder. turn.failed is the TERMINAL failure (paired with exit 1 —
//   recorded as evidence; FR-S3 never RELIES on exit codes). An extractor that classifies every
//   error-shaped line as EventError would misfire on healthy non-OpenAI-model runs.

// GOTCHA (model resolution): realDefaults["codex"] = {"",""} ⇒ the happy probe renders WITHOUT
//   -m ⇒ uses ~/.codex/config.toml's model (glm-5.2 → guaranteed 404 today). If any working
//   model exists at impl time, set STAGECOACH_REAL_MODEL_CODEX=<model>. Exhaust the matrix in
//   findings §2 + ≥1 fresh candidate before concluding BLOCKED.

// GOTCHA (S3 merge adjacency): S3 edits the SAME harness file (eventCandidates agy entry; the
//   subtest loop; a header sentence). S4's edit is confined to probeRun's dir setup — a
//   different region. Do not "clean up" or restructure anything else in the file; land the
//   smallest diff that git-inits the probe dir.

// GOTCHA (build-tag discipline): the harness is //go:build integration_real + STAGECOACH_RUN_
//   REAL=1 — it never runs in CI. The Phase 0 edit must compile under BOTH tag states
//   (`go vet ./internal/generate/` AND `go vet -tags integration_real ./internal/generate/`).
```

## Implementation Blueprint

### Phase 0 — the harness cwd fix (ALWAYS; before any codex run is interpretable)

```yaml
Task 1: MODIFY internal/generate/events_verify_test.go — probeRun dir setup
  - FIND: probeRun's `cmd.Dir = t.TempDir() // hermetic: no live repo, no git identity, no commits`
  - REPLACE with (shape; adapt naming/comment to the file's voice):
      dir := t.TempDir()
      // codex exec refuses non-repo cwds ("Not inside a trusted directory and
      // --skip-git-repo-check was not specified", codex-cli 0.147.0, 2026-10-20) — an empty
      // git-init'd dir suffices (no identity, no commits; realagent's initRepo precedent).
      // Unconditional: harmless for every other provider (S4, pre-authorized minimal extension).
      if err := exec.Command("git", "-C", dir, "init", "-q").Run(); err != nil {
          t.Fatalf("git init probe dir: %v", err)
      }
      cmd.Dir = dir
  - SCOPE: nothing else in the file changes (S3's regions untouched).
  - VALIDATE: go vet -tags integration_real ./internal/generate/ && \
              go test -tags integration_real ./internal/generate/ -run TestEventStreamVerify -v
              # SKIPs cleanly (no env) — and now the codex subtest gets PAST codex's check when run.
```

### Phase 1 — the dated empirical run (ALWAYS)

```yaml
Task 2: RUN the dated probe; save the evidence
  - COMMAND (today's date; tee the full log — do NOT pipe through head):
      cd /home/dustin/projects/stagecoach
      STAGECOACH_RUN_REAL=1 go test -tags integration_real ./internal/generate/ \
        -run 'TestEventStreamVerify/codex' -v -timeout 10m 2>&1 | \
        tee plan/022_856008a8cbb5/P2M2T1S4/research/codex_capture_<date>.log
  - IF the happy probe ends in turn.failed / no sentinel (expected per findings §2): retry with
    fresh candidate models via STAGECOACH_REAL_MODEL_CODEX=<model> (one re-run each; record
    every attempt in the log). ≥3 distinct models exhausted ⇒ BLOCKED is established.
  - READ from the log: the offset table (arrival cadence), the verbatim shapes, the gap analysis
    line, exit codes, stderr summary, and the emitted recording template.
  - DISCRIMINATE (the judgment): generation-correlated emission (item/delta events while tokens
    are produced) vs periodic fixed-cadence liveness/retry events. Write the one-paragraph
    heartbeat judgment against THIS capture's numbers.
```

### Phase 2 — the disposition (exactly one branch; record format Mode A)

```yaml
Task 3 (BLOCKED — expected): the dated record in builtinCodex's doc comment
  - APPEND after the CHROME-DISABLE paragraph (do not touch existing prose):
      // EVENT-STREAM (§9.30 FR-S1/FR-S2) — NOT POPULATED (BLOCKED: no usable model), probed
      // <date> (codex-cli <version>), harness P2.M2.T1.S1 (`STAGECOACH_RUN_REAL=1 go test
      // -tags integration_real ./internal/generate/ -run TestEventStreamVerify/codex -v`; full
      // evidence: plan/022_856008a8cbb5/P2M2T1S4/research/codex_capture_<date>.log):
      //   (i)/(ii) UNMEASURABLE: every model this auth can reach fails — <matrix summary:
      //   glm-5.2 404; gpt-5.5/gpt-5.4/o4-mini no credits; gpt-5.4-nano 400 tool_search;
      //   gpt-5.1-codex-mini/gpt-5.5-codex 404 — plus any impl-time attempts>. No real
      //   generation ⇒ FR-S2 forbids declaring event_stream; codex stays print mode (stdout
      //   answer, verified 2026-07-08; FR-S4).
      //   (iii) ERROR SHAPES CAPTURED (future-extractor design input; severity-mixed):
      //   {"type":"error","message":"Reconnecting... N/5 (…)"} retry events; item.completed
      //   {item.type:"error"} (BENIGN metadata warning + transport notice — not all fatal);
      //   TERMINAL {"type":"turn.failed","error":{"message":…}}; exit=1 observed (evidence —
      //   FR-S3 never relies on exit codes).
      //   HEARTBEAT JUDGMENT (<date>, <version>): <what THIS capture shows — the 2026-10-20
      //   pre-research: the §9.30 letter (~27B/~2s stderr) did NOT reproduce (one 29B stderr
      //   line over a 25s failing run); the SPIRIT is confirmed — periodic non-progress
      //   "Reconnecting" stdout events at ~1.5–4s cadence keep an event-mode idle clock alive
      //   through hopeless retries; only the 600s hard cap (FR-A2) bounds them. The read
      //   counter remains the honest signal (FR-S2); idle-clock pass ≠ progress for codex.>
      //   RE-RUN CONDITIONS: a credited/entitled codex auth (API credits or ChatGPT login) with
      //   a working -m model — re-run the harness; PASS ⇒ extractor + tokens + ledger; FAIL ⇒
      //   dated negative. (Pre-research: plan/022_856008a8cbb5/P2M2T1S4/research/findings.md.)
  - NO EventStream field, NO events_codex.go, NO ledger entry, NO fixtures.
  - VALIDATE: TestEventStreamLedger GREEN (nothing declared for codex).

Task 3' (PASS — a working model existed): full population, following S2's pi pattern exactly
  - CREATE internal/provider/events_codex.go: dated doc comment (harness run + capture log +
    CLI version + the heartbeat judgment summary); func init() { RegisterEventExtractor("codex",
    codexEventExtractor{}) }; stateless Extract — classify the CAPTURED terminal shape
    (expected per codex's event vocabulary: item.completed with item.type=="agent_message" —
    CAPTURE IS THE AUTHORITY, docs are design input) → EventTerminal with Message = the
    assembled text; turn.failed → EventError with ErrText (the terminal failure); candidate
    error shapes → EventError ONLY where the capture proves severity (per the mixed-severity
    gotcha — a benign-warning branch stays EventIgnored); everything else → EventIgnored
    (thread/turn.started, retry Reconnecting lines unless proven fatal, reasoning/command/web
    items, non-JSON). LAST-terminal-wins / terminal-beats-error semantics come from
    ParseEventStream — do not re-implement.
  - MODIFY builtinCodex(): add EventStream: []string{"--json"} (inline comment: dated
    verification + extractor file) + paste the harness's filled recording template into the doc
    comment (extend, never replace), with the heartbeat/sparse note filled from the judgment.
  - MODIFY events_ledger_test.go: add "codex": "<date>" (map literal only).
  - CREATE internal/provider/events_codex_test.go (always-on, package provider): paste the
    verbatim captured lines (dated comment): terminal event → EventTerminal + sentinel text;
    each error shape → its classification; representative ignored shapes; a composite
    ParseEventStream test (last-terminal-wins; terminal-beats-error); LookupEventExtractor(
    "codex") != nil; EventErrorHint non-empty over the error fixture.
  - RE-RUN Phase B: the harness now finds the real extractor — assert sentinel assembly
    (ParseEventStream + ParseOutput) and EventErrorHint on the error capture. RED→GREEN complete.

Task 3'' (FAIL — heartbeat-only/exit-burst with a working model): dated negative record
  - Same landing shape as Task 3 (no population), with the record naming the disqualified
    evidence: the offset table (fixed-cadence periodicity / exit-burst), which proof failed,
    and the standing consequence — codex stays print mode; the hard cap (FR-A2) remains its
    bound; re-verify on a future codex version.

Task 4: VERIFY — the full gate set (see Validation Loop)
```

### Integration Points

```yaml
CONSUMES (READ-ONLY):
  - S1's harness: TestEventStreamVerify/codex + probeRun + gap analysis + recording template.
  - Framework: ParseEventStream / ParseOutput / EventErrorHint / RegisterEventExtractor (no edits).
  - realagent precedent: initRepo fixture shape; realDefaults codex {"",""}.
PRODUCES:
  - The codex disposition (BLOCKED | PASS | FAIL), dated, in builtinCodex's doc comment (Mode A).
  - The heartbeat judgment, grounded in the impl-time capture (letter status + spirit status).
  - The harness cwd fix (probeRun git-init) — also unblocks any future codex re-verification.
  - PASS only: events_codex.go + events_codex_test.go + ledger entry + EventStream tokens.
  - research/codex_capture_<date>.log — the evidence artifact for every claim.
CONFLICT BOUNDARY (S3 in flight, parallel):
  - S4 touches: probeRun's dir setup (harness), builtinCodex, events_codex*.go (PASS only),
    ledger's codex key (PASS only), its own research/. S3's regions/files are untouched.
```

## Validation Loop

> Empirical, machine-local. The real-CLI run is the deliverable's evidence; the gates below prove
> the landing is clean in every branch. Substitute the branch's file set where indicated.

### Level 1: Build & static

```bash
cd /home/dustin/projects/stagecoach
go build ./...
go vet ./internal/provider/... ./internal/generate/
go vet -tags integration_real ./internal/generate/   # the Phase 0 edit compiles tagged AND untagged
gofmt -l internal/generate/events_verify_test.go internal/provider/   # (+ events_codex*.go if PASS)
# Expected: all clean, exit 0.
```

### Level 2: The ledger + harness gating

```bash
go test ./internal/provider/ -run TestEventStreamLedger -v
# Expected: PASS. BLOCKED/FAIL: no codex declaration, no codex entry. PASS: codex declared AND
#           "codex": "<date>" present — both directions green.
go test -tags integration_real ./internal/generate/ -run TestEventStreamVerify -v
# Expected: SKIP cleanly (no STAGECOACH_RUN_REAL) — never a compile error or FAIL.
```

### Level 3: No regressions

```bash
go test ./internal/provider/... ./internal/generate/... -race
go test ./... -race   # belt and braces
# Expected: GREEN — the harness edit adds no always-on behavior; PASS-branch fixtures pass.
```

### Level 4: Disposition discipline + scope guard

```bash
# BLOCKED/FAIL branches: codex declares NOTHING and the record exists:
rg -n 'EVENT-STREAM.*NOT POPULATED|EVENT-STREAM.*VERIFIED' internal/provider/builtin.go | grep -i codex
test -f internal/provider/events_codex.go && echo "FAIL: extractor landed without a PASS" || echo "OK: no extractor"
rg -n '"codex"' internal/provider/events_ledger_test.go && echo "FAIL: ledger entry without a PASS" || echo "OK: no ledger entry"
# PASS branch: the reverse set — tokens + record + ledger + extractor all present together.
rg -n 'git.*init' internal/generate/events_verify_test.go   # the Phase 0 fix landed
git status --porcelain
# Expected EXACTLY: M internal/generate/events_verify_test.go, M internal/provider/builtin.go,
#   ?? plan/022_856008a8cbb5/P2M2T1S4/research/codex_capture_<date>.log
#   (+ PASS: ?? events_codex.go ?? events_codex_test.go, M events_ledger_test.go) — nothing else.
```

## Final Validation Checklist

### Technical Validation
- [ ] Level 1–3 clean (build, vet both tag states, gofmt, suites -race)
- [ ] `TestEventStreamLedger` GREEN in the landed branch's state
- [ ] The harness SKIPS cleanly without the env gate (Phase 0 edit broke nothing)

### Feature Validation
- [ ] Phase 0: probeRun git-inits the probe dir; the codex subtest gets past the directory check
- [ ] Phase 1: dated run log(s) saved to this task's research/ (full stream, no head-piping)
- [ ] Phase 2: exactly one disposition landed per the decision tree; the sentinel gate honored
      (no PASS without a produced sentinel; a mechanically-green span on a failed run ≠ PASS)
- [ ] The heartbeat judgment is grounded in the impl-time capture: the §9.30 letter status
      (confirmed/refuted/refined with numbers) + the spirit status + the hard-cap consequence
- [ ] BLOCKED/FAIL: no EventStream/extractor/ledger/fixtures; record carries the matrix, the
      captured error shapes, the re-run conditions
- [ ] PASS: extractor + tokens + record + ledger + fixtures + Phase B re-run green (pi pattern)

### Scope-Boundary Validation
- [ ] Only sanctioned files touched (Level 4's git status set)
- [ ] events.go / parse.go / executor.go / render.go / realagent_test.go untouched
- [ ] S3's regions/files untouched (eventCandidates, subtest loop, events_{claude,cursor,agy}*)
- [ ] spec/ / PRD / plan (outside this task's research/) / tasks.json untouched
- [ ] The existing builtinCodex doc prose (2026-07-08 record, §12.7 revisions) preserved verbatim

### Documentation & Deployment
- [ ] Mode A honored: the dated builtinCodex header comment IS the documentation (no docs/ files)
- [ ] The record's model matrix + judgment are reproducible from the research/ logs alone

## Anti-Patterns to Avoid

- ❌ Don't interpret ANY codex result before the Phase 0 git-init fix — the bare-t.TempDir
  refusal masquerades as a proof-(i) failure and would produce a false-negative disposition.
- ❌ Don't treat a mechanically-green span check as a PASS — codex's retry cadence passes it while
  failing. The sentinel gate decides; the offset table discriminates.
- ❌ Don't declare event_stream (or register an extractor, or add a ledger entry) on BLOCKED/FAIL —
  FR-S2 forbids it; TestEventStreamLedger is the mechanical backstop, the record is the human one.
- ❌ Don't copy §9.30's heartbeat claim into the record as if proven — the 2026-10-20 capture
  refuted the letter while confirming the spirit; record what YOUR dated capture shows.
- ❌ Don't add --skip-git-repo-check to EventStream tokens (or the candidate table) — it is a
  run-context flag; production runs inside real repos; git-init is the hermetic fix.
- ❌ Don't classify every error-shaped codex line as fatal in a future extractor — the metadata
  warning and transport notice are error-SHAPED but benign; turn.failed is the terminal failure.
- ❌ Don't touch S3's in-flight regions of the harness file — S4's edit is confined to probeRun.
- ❌ Don't pipe codex stdout through head in manual probes — broken-pipe panic pollutes stderr
  evidence; tee the full stream.
- ❌ Don't conclude BLOCKED without exhausting the model matrix + fresh candidates
  (STAGECOACH_REAL_MODEL_CODEX) — the 2026-10-20 matrix is evidence, not clairvoyance.
- ❌ Don't bump/reword the existing builtinCodex verification prose — append the EVENT-STREAM
  record; the 2026-07-08 print-mode record remains true and load-bearing.

## Confidence Score

**One-pass success likelihood: 9/10.** The decisive uncertainty (does a working model exist at
impl time?) is not a risk to the deliverable — the decision tree makes every outcome a complete,
mechanically-checkable landing, and the expected branch (BLOCKED) is fully pre-researched with
dated captures of every shape the record must cite (refusal text, model matrix, error events,
heartbeat evidence — all in research/). The harness edit is three verified lines against a
trap that was reproduced live. The 1-point deduction: the PASS branch depends on codex behavior
(terminal agent_message shape, generation cadence) that remains unmeasured on this machine — if a
working model appears, the extractor must be authored from that run's capture, exactly as
specified (capture-authoritative, pi-pattern).
