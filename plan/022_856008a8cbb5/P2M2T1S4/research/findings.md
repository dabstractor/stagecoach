# P2.M2.T1.S4 findings — codex (--json) verification + heartbeat judgment

Dated empirical pre-research, **2026-10-20**, `codex-cli 0.147.0` (`/home/dustin/.local/bin/codex`;
the manifest's 2026-07-08 verification was against 0.143.0 — version drift to record). Machine auth:
an **api.openai.com API key** (no ChatGPT login); `~/.codex/config.toml` sets `model = "glm-5.2"`
(routed to api.openai.com, which does not serve it). Raw captures:
`codex_capture_2026-10-20.log` (same directory).

## §1 CRITICAL harness artifact — S1's bare t.TempDir() is refused by codex

`internal/generate/events_verify_test.go`'s `probeRun` sets `cmd.Dir = t.TempDir()` — a bare
temp dir, **not a git repo**. `codex exec` refuses to run there:

```
Reading prompt from stdin...
Not inside a trusted directory and --skip-git-repo-check was not specified.
```

**No events are emitted.** As landed, the codex subtest would fail proof (i) with a confusing
"NOT progressive" message that is actually a **cwd artifact, not a stream property** — a
false-negative trap. Without a pre-authorized fix, an implementer could land a FAIL disposition
for a reason that has nothing to do with event streaming.

**Fix (verified 2026-10-20):** `git init -q` the probe dir before spawning — codex then runs fine
in an untrusted, empty-but-git-initialised dir (no identity, no commits needed). This mirrors
`realagent_test.go`'s `initRepo(t, repo)` fixture. `--skip-git-repo-check` also works but is a
run-context flag that must NOT leak into `EventStream` tokens — prefer git-init. Production
stagecoach never hits this (it runs codex inside the user's real repo).

Note: piping codex output through `head` makes codex **panic on broken pipe**
(`stdio.rs:116` in stderr) — always capture the full stream, post-filter locally.

## §2 No usable model on this machine today → happy path unmeasurable

Probe matrix 2026-10-20 (all via `codex exec --json --sandbox read-only --ephemeral -m <model>`):

| model            | outcome |
| ---------------- | ------- |
| `glm-5.2` (config default) | 404 "does not exist or you do not have access" → 2 full retry cycles (WS + HTTPS fallback) → `turn.failed`, exit 1 |
| `gpt-5.5`       | streams start, then "You have no credits remaining" → retries → `turn.failed`, exit 1 (25s) |
| `gpt-5.4`       | same no-credits failure |
| `o4-mini`       | same no-credits failure |
| `gpt-5.4-nano`  | 400 `Tool 'tool_search' is not supported with gpt-5.4-nano` (auth OK; codex-0.147-tooling vs model incompatibility) |
| `gpt-5.1-codex-mini` / `gpt-5.5-codex` | 404 not found / no access |

**Conclusion:** every model this auth can reach fails (no credits) or 404s. FR-S2's proofs
(i)/(ii) — progressive emission + terminal-event shape on a REAL generation — **cannot be
captured today**. Per the item contract ("installed codex CLI (else ship [] + record)" — the
no-usable-model case is the moral equivalent), the expected disposition is **BLOCKED**: no
`EventStream`, no extractor, no ledger entry, dated record + re-run conditions. The PRP keeps the
PASS/FAIL branches fully specified in case credits/a working model exist at implementation time.

## §3 Error shapes captured (proof-(iii)-class evidence — rich, dated)

From RUN 1/RUN 2 (`codex_capture_2026-10-20.log`), verbatim shapes on stdout JSONL:

- Lifecycle: `{"type":"thread.started","thread_id":"…"}`, `{"type":"turn.started"}`
- Retry events: `{"type":"error","message":"Reconnecting... 2/5 (unexpected status 404 …)"}`
  (N = 1..5, per transport; WS cycle then HTTPS fallback cycle observed)
- Error ITEMS: `{"type":"item.completed","item":{"id":"item_0","type":"error","message":"Model
  metadata for \`glm-5.2\` not found. Defaulting to fallback metadata; …"}}` (a WARNING-grade
  error item on every non-OpenAI model name) and `item_1` = "Falling back from WebSockets to
  HTTPS transport. …" (transport-notice grade)
- TERMINAL FAILURE: `{"type":"turn.failed","error":{"message":"unexpected status 404 … , url:
  https://api.openai.com/v1/responses, cf-ray: …, request id: …"}}`
- **Exit code 1 observed on turn.failed runs** (evidence; FR-S3's premise is about never RELYING
  on exit codes — codex here happened to exit nonzero).

Future-extractor guidance (record for the eventual PASS run): `turn.failed` is the terminal
failure; `type:"error"` retry events and `item.completed{item.type:"error"}` vary in severity
(metadata warning / transport notice / hard API error) — an extractor must not classify every
error-shaped item as fatal, or healthy runs with the benign metadata warning would misclassify.
The healthy-path terminal shape (expected `item.completed` with `item.type == "agent_message"`
+ `turn.completed`, per codex's documented event vocabulary) remains **unverified on this
machine** — capture-authoritative when a working model exists.

## §4 Heartbeat judgment (the item's core duty) — evidence 2026-10-20, 0.147.0

- **The letter of FR-A2/§9.30 did NOT reproduce**: no steady ~27-byte stderr heartbeat every ~2s.
  Across a 25s run including a full 2×5 retry cycle, stderr was a **single 29-byte line**
  ("Reading prompt from stdin...") at +0.08s, then silence. The heartbeat claim stays a
  HYPOTHESIS — unconfirmed in this capture (different codex version / failure mode than the
  2026-10-11/12 v3.5 measurement).
- **The SPIRIT is confirmed**: periodic **non-progress** stdout events during hopeless retries —
  "Reconnecting... N/5" at ~1.5–4s cadence for 25s while the run could never succeed. In event
  mode these feed the idle clock's pipe channel: an idle-keyed kill would NOT fire during an
  endless retry loop; only the **600s hard cap (FR-A2) bounds it**. Activity ≠ progress — exactly
  the pathology class the hard cap exists for.
- The ~1.1MB file re-read / read-counter claims (FR-A3(b)) were NOT re-measured here — out of
  this item's scope; the read-counter channel remains the honest signal per FR-S2 regardless.
- Healthy-generation cadence (proof (i) beyond heartbeat) is **unmeasured** — no credits. This is
  an OPEN question, not an answered-no.

## §5 Framework + pattern ground truth (verified at HEAD)

- Harness: `internal/generate/events_verify_test.go` — codex candidate entry
  `{"--json"}` (~:95), subtest runnable via `-run TestEventStreamVerify/codex`; env knobs
  `STAGECOACH_VERIFY_EVENT_FLAGS_CODEX`, `STAGECOACH_REAL_MODEL_CODEX`,
  `STAGECOACH_VERIFY_MIN_SPAN_MS`; gap analysis auto-reports max gap + >1s gaps; recording
  template auto-emitted via t.Logf.
- `realDefaults["codex"] = {"", ""}` → happy probe renders WITHOUT `-m` → uses
  `~/.codex/config.toml`'s model (glm-5.2 today → guaranteed 404; set
  `STAGECOACH_REAL_MODEL_CODEX` if any working model appears).
- S2's landed PASS pattern to follow if credits appear: `events_pi.go` (init-registered
  stateless extractor + dated doc comment), `builtinPi()`'s EVENT-STREAM record block +
  `EventStream: []string{"--mode","json"}` field, ledger entry `"pi": "2026-10-20"`.
- S3 (in flight, parallel) also edits `events_verify_test.go` (agy candidate + subtest loop) and
  adds claude/cursor/agy extractors + ledger entries — S4's harness edit must stay scoped to
  `probeRun`'s cwd/git-init (different region of the file); ledger edits are additive map keys.
- `builtinCodex()` doc comment currently ends with the CHROME-DISABLE paragraph — the dated
  EVENT-STREAM record (positive OR negative/BLOCKED) appends after it (Mode A).
