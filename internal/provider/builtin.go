package provider

// BuiltinManifests returns the compiled-in default provider manifests (PRD §12.3 pi, §12.4 claude,
// §12.6 opencode, §12.7 codex + cursor, §12.5.1 agy), keyed by manifest name. These are
// the zero-config defaults a user override (config [provider.<name>]) merges onto via MergeManifest (S2) in
// the registry (P1.M2.T3).
//
// The manifests are constructed FRESH on every call (no package-level var): strPtr/boolPtr allocate new
// pointers and slice literals allocate new backing arrays each call, so no caller can corrupt a built-in
// by mutating a returned BareFlags/Env. MergeManifest (S2) already never mutates base, so the normal
// registry path is safe either way — fresh-per-call additionally guards against any direct mutation.
//
// The full set: pi + claude (the "explicit tool-disable switch" pair, S1), opencode (read-only constraint,
// S2 — `run` is already a read-only one-shot; delivery revised to stdin), codex + cursor (read-only
// constraint, S3 — codex's two revisions resolve the external_deps.md §codex discrepancy), and §12.5.1 agy
// (experimental — the Gemini-CLI successor; gemini-cli itself is EOL and no longer shipped). Six providers:
// pi, claude, opencode, codex, cursor, agy.
func BuiltinManifests() map[string]Manifest {
	return map[string]Manifest{
		"pi":       builtinPi(),
		"claude":   builtinClaude(),
		"opencode": builtinOpenCode(),
		"codex":    builtinCodex(),
		"cursor":   builtinCursor(),
		"agy":      builtinAgy(),
	}
}

// builtinPi returns the pi manifest per PRD §12.3 (FULLY VERIFIED vs `pi --help`, external_deps.md §pi).
// Per FR-D2 (PRD §9.16/§12.3), the shipped pi default is DECOUPLED from any one subscription:
// default_model AND default_provider are both "" (NON-NIL empty). config init fills per-role models
// from the FR-D4 table; the user/config picks the backend. The original commit-pi setup
// (e.g. provider=anthropic, model=claude-haiku) is a documented PERSONAL OVERRIDE, not the shipped default —
// see TestBuiltinManifests_RenderedCommand_Pi_PersonalOverride.
//
// NOTE: ReasoningLevels is populated — pi `--thinking` high/medium/low (verified `pi --help`,
// external_deps.md §pi); off ⇒ no-op (no entry). minimal/xhigh have no stagecoach level.
// Per FR-D2 (PRD §9.16/§12.3), the shipped pi default is DECOUPLED from any one subscription:
// default_model is "". config init fills per-role models from the FR-D4 table; the user/config
// picks the backend (inference provider) via the model slash-prefix (v3 FR-R5b).
//
// CHROME-DISABLE (FR-C5, §9.28): verified vs `pi --help` (external_deps.md §pi, 2026-06-29).
// Per chrome surface: extensions — disabled by --no-extensions (bare_flags); skills — disabled by
// --no-skills (bare_flags); prompt-templates — disabled by --no-prompt-templates (bare_flags);
// context files (AGENTS.md/CLAUDE.md) — disabled by --no-context-files (bare_flags). MCP servers
// are NOT disabled: pi has NO --no-mcp flag (only --mcp-config <path>). --no-tools suppresses MCP
// tool USE, but configured servers may still be discovered/connected at startup. This is a
// documented, tracked LIMITATION (FR-C3), never an assumption that MCP is off.
//
// EVENT-STREAM (§9.30 FR-S1/FR-S2) — VERIFIED 2026-10-20 (pi 1.0.2), harness P2.M2.T1.S1
// (`STAGECOACH_RUN_REAL=1 go test -tags integration_real ./internal/generate/ -run TestEventStreamVerify/pi -v`;
// full evidence: plan/022_856008a8cbb5/P2M2T1S2/research/pi_capture_2026-10-20.log):
//
//	(i)   PROGRESSIVE: 41 lines over 1.567s (first @220.9ms, exit @1.788s; max inter-line gap
//	      848.8ms, 0 gaps >1s) — no exit-burst. The 849ms max gap is first-token latency (session
//	      header → assistant message_start), then dense message_update deltas while generating:
//	      liveness AND progress; fits naive sub-second idle clocks and 60s clocks alike.
//	(ii)  TERMINAL EVENT (verbatim, trimmed): {"type":"message_end","message":{"role":"assistant",
//	      "content":[{"type":"thinking",…},{"type":"text","text":"stagecoach-event-verify"}],
//	      "stopReason":"stop",…}} — the authoritative final message; Message = concat of text
//	      blocks. (The stream's LAST line is {"type":"agent_settled"} — a lifecycle marker, NOT a
//	      message carrier.) Secondary shapes turn_end/agent_end carry the same message payload.
//	(iii) ERROR (forced invalid-model probe): exit=0 (EVIDENCE — never asserted; FR-S3's
//	      no-reliable-nonzero-exit premise proven). Error event (verbatim, trimmed):
//	      {"type":"message_end","message":{"role":"assistant","content":[],"stopReason":"error",
//	      "errorMessage":"400: {…}",…}} (+ twin message_start; turn_end/agent_end{willRetry:false}
//	      carry the same payload). No auto_retry events fired (400 is non-retryable).
//	model override: deepseek/deepseek-flash (harness env STAGECOACH_REAL_MODEL_PI/
//	      STAGECOACH_REAL_INFERENCE_PI; the seeded anthropic default had no API key on this
//	      machine — an auth condition, not a mode failure; the mode itself proved out).
//	extractor: internal/provider/events_pi.go (stateless; registered via init).
func builtinPi() Manifest {
	return Manifest{
		Name:              "pi",
		Detect:            strPtr("pi"),
		Command:           strPtr("pi"),
		ListModelsCommand: []string{"pi", "--list-models"}, // VERIFIED 2026-07-03 via `pi --list-models` (exit 0); FLAG form, not a subcommand. FR-L2/FR-D5.
		PromptDelivery:    strPtr("stdin"),
		PrintFlag:         strPtr("-p"),
		ModelFlag:         strPtr("--model"),
		DefaultModel:      strPtr(""), // FR-D2: was a personal-override model; decoupled from any one subscription
		SystemPromptFlag:  strPtr("--system-prompt"),
		ProviderFlag:      strPtr("--provider"),
		SessionMode:       strPtr("append"), // VERIFIED 2026-07-05 via `pi --session-id X <isolation-flags-minus-no-session> -p "remember BANANA"` then recall returns BANANA; FR-T9.
		BareFlags: []string{
			"--no-tools",
			"--no-extensions",
			"--no-skills",
			"--no-prompt-templates",
			"--no-context-files",
			"--no-session",
		},
		// REASONING LEVELS (v3; §12.1, FR-R6). pi exposes `--thinking off|minimal|low|medium|high|xhigh`
		// (verified `pi --help`, external_deps.md §pi). off ⇒ no entry (natural zero no-op); stagecoach's
		// level set is off|low|medium|high, so minimal/xhigh are not mapped. Tokens append after the model flag.
		ReasoningLevels: map[string][]string{
			"high":   {"--thinking", "high"},
			"medium": {"--thinking", "medium"},
			"low":    {"--thinking", "low"},
		},
		// TOOLED MODE (v2 §11.5 — the stager role). pi has NO git-scoped allowlist flag (--help shows only
		// the all-or-nothing --no-tools), so pi's tooled profile = bare MINUS --no-tools: pi's native tool
		// system ON, everything else still off (chrome-less + ephemeral). There is no way to scope pi's tools
		// to staging-only git subcommands without disabling tools entirely (--no-tools would bar the stager
		// from running git at all).
		//
		// SAFETY MODEL — HONEST: unlike claude (whose stager IS structurally constrained by a staging-only
		// git allowlist — Bash(git add:*,git apply:*,git status:*,git diff:*), see builtinClaude), pi's
		// stager is NOT structurally/flag-scoped. A misbehaving pi stager CAN run arbitrary Bash, including
		// `git commit`, `git push`, `git update-ref`, `git reset`, and `rm -rf`. PRD §19's "structurally
		// constrained … cannot commit/amend/push" claim therefore does NOT hold for pi. pi's stager is
		// instead:
		//   1. INSTRUCTIONALLY constrained — by the §17.6 stager task prompt (it is instructed to stage only).
		//   2. BEST-EFFORT guarded — by the HEAD-movement defense-in-depth check (P1.M2.T1.S3): HEAD is
		//      snapshotted before each stager call and the run aborts (treated as a safety violation) if HEAD
		//      has moved when the stager returns. THE SAFETY NET IS THIS GUARD, NOT FLAG-SCOPING.
		// (stagecoach's ref-mutation monopoly, §13.6.2/§19, holds only insofar as the stager cannot itself
		// move a ref — for pi that relies on the §17.6 prompt + the S3 guard, not on TooledFlags.)
		TooledFlags: []string{
			"--no-extensions",
			"--no-skills",
			"--no-prompt-templates",
			"--no-context-files",
			"--no-session",
		},
		Output:         strPtr("raw"),
		StripCodeFence: boolPtr(true),
		// EVENT-STREAM (§9.30 FR-S1/FR-S2) — VERIFIED 2026-10-20 via the S1 harness (pi 1.0.2);
		// extractor: events_pi.go. Progressive; terminal = message_end{assistant}; errors in-stream
		// (FR-S3 — pi does not reliably exit nonzero on failure). See the ctor doc comment record.
		EventStream: []string{"--mode", "json"},
		// Subcommand, PromptFlag, JsonField, RetryInstruction, Env: nil (absent in §12.3).
	}
}

// builtinClaude returns the claude manifest per PRD §12.4 (VERIFIED vs `claude --help`, external_deps.md
// §claude). claude disables tools via `--tools ""` (documented "Use \"\" to disable all tools") and
// settings via `--setting-sources ""`; `--no-session-persistence` makes it ephemeral (valid only with -p).
//
// NOTE: (1) ProviderFlag is strPtr("") — §12.4 WRITES `provider_flag = "" # n/a` (non-nil empty); the
// §12.2 renderer's model-prefix fold (FR-R5b) does NOT split for provider_flag="" (claude has
// no sub-provider concept). (2) ReasoningLevels is populated — claude `--effort` (verified,
// external_deps.md §claude); off ⇒ no-op.
// (3) BareFlags has TWO "" value tokens (the args to --tools / --setting-sources) — do NOT drop them.
//
// CHROME-DISABLE (FR-C5, §9.28): verified vs `claude --help` (external_deps.md §claude). Chrome is
// COVERED via two mechanisms: --tools "" disables ALL built-in tools (MCP surfaces as tools), and
// --setting-sources "" blocks the settings files where MCP servers, skills, and extensions are
// configured. Both are in bare_flags. No per-surface gap.
//
// EVENT-STREAM (§9.30 FR-S1/FR-S2) — NOT VERIFIED 2026-10-20 (claude 2.1.198→2.1.329, auto-updated
// between runs): FAILED-RUN on this machine — the CLI streams and authenticates, but no real
// generation is possible (credit balance too low; see (c)). Evidence:
// plan/022_856008a8cbb5/P2M2T1S3/research/{streamjson,claude}_capture_2026-10-20.log (first runs)
// + claude_authretry_capture_2026-10-20.log (auth-mapped re-run). Harness P2.M2.T1.S1,
// TestEventStreamVerify/claude:
//
//	(a) FLAG FINDING (2.1.198): `-p --output-format stream-json` REQUIRES `--verbose` — the bare
//	    FR-S1 form exits 1 with "Error: When using --print, --output-format=stream-json requires
//	    --verbose" before any stream byte. Any retry MUST include --verbose.
//	(b) MECHANICS PROVEN, TWICE: with --verbose the mode streams progressively (4 lines: system/
//	    init → system/status{requesting} → assistant → result; first @340ms/@1.17s, exit @843ms/
//	    @2.07s; spans 502ms/898ms ≥ 500ms; no exit-burst). The captured failing result shape:
//	    {"type":"result","subtype":"success","is_error":true,…,"result":"<text>"} — subtype stays
//	    "success" even on failure, so a future extractor must key on is_error (the S3 PRP's
//	    candidate branch — validated by capture).
//	(c) FAILED-RUN (the dispositive fact): (i) without an auth mapping the run ends in-stream with
//	    "Not logged in · Please run /login" (assistant "error":"authentication_failed" + result
//	    {is_error:true}, apiKeySource:"none", exit 1); (ii) mapping
//	    ANTHROPIC_API_KEY=$CLAUDE_API_KEY (a valid sk-ant-… key the CLI accepts —
//	    apiKeySource:"ANTHROPIC_API_KEY", served_by_anthropic:true) authenticates BUT both happy
//	    and error probes return result{is_error:true, api_error_status:400,
//	    api_error_type:"invalid_request_error", result:"Credit balance is too low",
//	    terminal_reason:"api_error", output_tokens:0, exit 1}. FR-S2's proof (ii) needs a REAL
//	    assistant message; an auth/credit shell cannot produce one, and the error probe captured
//	    the credit failure, not a model-level error path.
//	RETRY CONDITIONS: an account that can actually generate (top up the CLAUDE_API_KEY account,
//	    or claude.ai login — note ANTHROPIC_API_KEY takes precedence over the login per stderr,
//	    disabling claude.ai connectors), then re-run the harness with
//	    STAGECOACH_VERIFY_EVENT_FLAGS_CLAUDE='--output-format stream-json --include-partial-messages
//	    --verbose'. No EventStream, no extractor, no ledger entry until all three proofs pass on a
//	    real generation.
func builtinClaude() Manifest {
	return Manifest{
		Name:             "claude",
		Detect:           strPtr("claude"),
		Command:          strPtr("claude"),
		PromptDelivery:   strPtr("stdin"),
		PrintFlag:        strPtr("-p"),
		ModelFlag:        strPtr("--model"),
		DefaultModel:     strPtr("sonnet"),
		SystemPromptFlag: strPtr("--system-prompt"),
		ProviderFlag:     strPtr(""), // §12.4 explicit empty (NON-NIL) — n/a for claude
		BareFlags: []string{
			"--tools", "", // disable ALL built-in tools (value arg = "")
			"--setting-sources", "", // load no settings sources (value arg = "")
			"--no-session-persistence", // ephemeral (only valid with -p)
		},
		// TOOLED MODE (v2 §11.5 — the stager role). INVERTS claude's bare mode: instead of --tools "" (disable
		// ALL tools), ENABLE tools RESTRICTED via an allowlist to Bash(git add:*,git apply:*,git status:*,git diff:*)
		// + Read + Edit — the staging-relevant toolset ONLY. This makes ref-mutating git subcommands
		// (commit/push/update-ref/reset/rebase/amend) STRUCTURALLY UNREACHABLE for the stager, delivering the
		// §19 "cannot commit/amend/push" guarantee for claude. --setting-sources "" + --no-session-persistence
		// carry over from bare.
		// # TO CONFIRM (integration, P3.M2.T3): external_deps.md §claude records --tools;
		// the item contract + codebase use --allowed-tools (the explicit-enable allow-list flag). Verify against
		// a real claude --help at the first stager run; if wrong, swap the flag token (the value is the allowlist).
		TooledFlags: []string{
			"--allowed-tools", "Bash(git add:*,git apply:*,git status:*,git diff:*),Read,Edit",
			"--setting-sources", "",
			"--no-session-persistence",
		},
		// REASONING LEVELS (v3; §12.1, FR-R6). claude exposes `--effort low|medium|high` (verified vs
		// `claude --help`, external_deps.md §claude — NOT --thinking-effort). off has no entry ⇒ no-op.
		ReasoningLevels: map[string][]string{
			"high":   {"--effort", "high"},
			"medium": {"--effort", "medium"},
			"low":    {"--effort", "low"},
		},
		Output:         strPtr("raw"),
		StripCodeFence: boolPtr(true),
		// Subcommand, PromptFlag, JsonField, RetryInstruction, Env: nil (absent in §12.4).
	}
}

// builtinAgy returns the agy (Google Antigravity CLI) manifest per PRD §12.5.1 (the Gemini-CLI successor,
// superseded gemini on 2026-06-18). Flag surface RE-VERIFIED vs `agy --help` + live stdin runs on
// 2026-07-08 against agy v1.1.0. The Antigravity CLI has DIVERGED from the gemini-cli lineage it forked
// from: the bare-roles invocation the 2026-07-03 manifest assumed (`--approval-mode default -p` + stdin)
// no longer works on v1.1.0. Two corrections:
//
//   - PROMPT DELIVERY: `-p`/`--print`/`--prompt` is VALUE-TAKING (the prompt is its argument), NOT a
//     boolean print-mode flag. A bare `-p` fails with "flag needs an argument: -p". Empirically, agy
//     reads the prompt from STDIN when `-p` is ABSENT (or empty) and stdin is a pipe (non-TTY): a no-`-p`
//     run with piped stdin prints the response and exits 0. So stagecoach uses prompt_delivery="stdin" with
//     PrintFlag="" (NO bare -p). This also routes ~300 KB diffs over stdin — a bare `-p` would demand a
//     value, and argv/positional delivery would hit Linux's 128 KB MAX_ARG_STRLEN ceiling.
//   - READ-ONLY CONSTRAINT: agy v1.1.0 has NO `--approval-mode` flag (the gemini-cli lineage's flag was
//     removed). The read-only, never-ask equivalent is `--mode plan` (choices: accept-edits | plan).
//     Verified: `--mode plan` + stdin yields CLEAN commit-message output — no plan-mode formatting noise —
//     so bare roles stay read-only without polluting the message.
//
// The model flag is `--model` ONLY (`-m` is rejected: "flags provided but not defined"; agy defines short
// aliases only for -c/-i/-p). agy has no first-class system-prompt flag → sys is PREPENDED to the payload
// (§12.2).
//
// MODEL NAMES (verified 2026-07-08): agy's --model takes the DISPLAY LABEL from `agy models` VERBATIM,
// reasoning level included — e.g. "Gemini 3.5 Flash (Low)" / "GPT-OSS 120B (Medium)". Reasoning is NOT a
// separate flag (ReasoningLevels stays nil); it is baked into the label's parenthesized suffix. API-style
// ids are NOT recognized and SILENTLY fall back to agy's own default — so these labels, spaces and all,
// are the only safe tokens. NOTE: GPT-OSS 120B is subject to transient backend 503 "No capacity available"
// errors; retries succeed — that is an external capacity issue, not a stagecoach bug.
//
// §12.5.1.1 status (2026-07-08, v1.1.0): item 1 (issue #76, non-TTY stdout drop) NO LONGER REPRODUCES —
// live stdin runs from a non-TTY return stdout correctly (PONG, full commit messages). Items 2 (`--model`)
// and 3 (no system-prompt flag) CLEARED. Item 4 (tooled/stager flags) is VERIFIED 2026-07-09 (agy
// v1.1.11): `--mode accept-edits --dangerously-skip-permissions` + stdin stages exactly the requested
// paths end-to-end. agy is therefore STAGER-CAPABLE (TooledFlags non-nil); it stays Experimental=true
// pending a full --help re-verification pass.
//
// STAGER: TooledFlags = ["--mode","accept-edits","--dangerously-skip-permissions"]. accept-edits is the
// mutating counterpart of bare's --mode plan; --dangerously-skip-permissions is agy's ONLY non-
// interactive tool auto-approve knob (no scoped allowlist — §12.7.1 UNSCOPED, same model as pi).
// TooledRepoDirFlag = "--add-dir": agy does NOT auto-adopt its cwd as the workspace, so the stager
// appends --add-dir <repo> (stageConcept threads deps.RepoDir).
//
// NOTE: (1) PrintFlag="" (NON-NIL empty — agy reads stdin; a bare -p is value-taking and breaks delivery).
// (2) SystemPromptFlag/ProviderFlag are strPtr("") — §12.5.1 WRITES them "" (NON-NIL empty): no sys flag
// (sys prepended, §12.2), no sub-provider. (3) DefaultModel="Gemini 3.5 Flash (Low)" (label form; verified
// 2026-07-08). (4) Experimental=boolPtr(true) (full re-verification pending; item 4 is cleared). (5) BareFlags=
// ["--mode","plan"] (the v1.1.0 read-only equivalent of the removed --approval-mode default). (6) TooledFlags
// + TooledRepoDirFlag set (stager-capable). (7) Subcommand/PromptFlag/JsonField/RetryInstruction/Env/
// ReasoningLevels are nil (absent). agy is a Gemini-CLI-lineage provider (it superseded the EOL'd
// gemini-cli on 2026-06-18); it differs from codex/cursor in its model flag (--model), delivery (stdin w/o
// -p), bare flag (--mode plan), default model + Experimental.
//
// CHROME-DISABLE (FR-C5, §9.28): verified vs `agy --help` (agy v1.1.0, 2026-07-08). agy exposes NO
// per-surface chrome-disable switch for skills/extensions/context-files/MCP. --mode plan
// (bare_flags) is the read-only, never-ask CONSTRAINT (mutation safety, §12.7.1) — it is NOT a chrome
// substitute. Chrome MAY load; the call stays read-only and never-mutate. Documented LIMITATION
// (FR-C4), not an assumption. Re-check at the next agy --help re-verification.
//
// EVENT-STREAM (§9.30 FR-S1/FR-S2) — VERIFIED 2026-10-20 (agy 1.4.3), harness P2.M2.T1.S1
// (`STAGECOACH_RUN_REAL=1 go test -tags integration_real ./internal/generate/ -run
// TestEventStreamVerify/agy -v`; full evidence:
// plan/022_856008a8cbb5/P2M2T1S3/research/agy_capture_2026-10-20.log):
//
//	(i)   PROGRESSIVE: 5 lines over 19.590s (first @2.530s, exit @22.121s; max gap 19.179s,
//	      1 gap >1s) — no exit-burst. HEARTBEAT/SPARSE JUDGMENT: SPARSE — init + step_update
//	      lifecycle arrive @~2.5s, then ~19.2s of SILENCE while the model generates (agy buffers
//	      server-side; the whole response text arrives in ONE text_delta at completion; there is
//	      NO partial-message switch to densify — FR-S1 plain form), then the delta/DONE/result
//	      burst @21.7–21.8s. Liveness proven (early init, completion burst); idle clocks must
//	      tolerate ≥20s silence (a 60s clock is fine; sub-second is NOT).
//	(ii)  TERMINAL EVENT (verbatim): {"event":"result","result":{"conversation_id":"…",
//	      "status":"SUCCESS","response":"stagecoach-event-verify\n","duration_seconds":19.23,
//	      "num_turns":1,"usage":{…}}} — Message = response (trimmed). step_update text_delta
//	      lines are delta-only, never accumulated.
//	(iii) ERROR (forced invalid model): exit=1 (EVIDENCE — never asserted); error event
//	      (verbatim): {"event":"result","result":{"conversation_id":"","status":"ERROR",
//	      "response":"","error":"invalid model selection (--model …): … Available models: …"}}
//	      (same text echoed on stderr). In-stream; EventErrorHint surfaces it.
//	model override: STAGECOACH_REAL_MODEL_AGY="Gemini 3.8 Flash (Low)" — the manifest default
//	      label "Gemini 3.5 Flash (Low)" is NOT a valid model on this machine's agy 1.4.3 (its
//	      own error lists the valid labels). Refreshing DefaultModel is a separate task, NOT
//	      this one; recorded here so no one reads the default as verified.
//	extractor: internal/provider/events_agy.go (stateless; registered via init).
func builtinAgy() Manifest {
	return Manifest{
		Name:              "agy",
		Detect:            strPtr("agy"),
		Command:           strPtr("agy"),
		ListModelsCommand: []string{"agy", "models"}, // VERIFIED 2026-07-08 via `agy models` (exit 0); FR-L2/FR-D5.
		PromptDelivery:    strPtr("stdin"),
		PrintFlag:         strPtr(""),                       // NON-NIL empty — agy reads stdin; a bare -p is value-taking and breaks delivery (verified 2026-07-08, agy v1.1.0)
		ModelFlag:         strPtr("--model"),                // `-m` is REJECTED by agy (verified 2026-07-08)
		DefaultModel:      strPtr("Gemini 3.5 Flash (Low)"), // display LABEL, verbatim incl. reasoning suffix (verified 2026-07-08)
		SystemPromptFlag:  strPtr(""),                       // §12.5.1 NON-NIL empty — no sys flag; sys prepended to payload (§12.2)
		ProviderFlag:      strPtr(""),                       // §12.5.1 NON-NIL empty — agy has no sub-provider
		BareFlags: []string{
			"--mode", "plan", // read-only, never-ask profile. agy v1.1.0 has NO --approval-mode; plan = read-only (verified 2026-07-08).
		},
		// TOOLED (stager) — VERIFIED 2026-07-09 (agy v1.1.11) end-to-end: stdin task + this combo stages
		// exactly the requested paths and nothing else. `--mode accept-edits` is the mutating counterpart
		// of `--mode plan`; `--dangerously-skip-permissions` is agy's ONLY non-interactive tool auto-approve
		// knob (no scoped allowlist exists — §12.7.1 UNSCOPED, same safety model as pi: the §17.6 stager
		// prompt + the HEAD-movement guard + verifyFreezeSubset are the safety net, not flag-scoping).
		// TooledRepoDirFlag: agy does NOT auto-adopt its cwd as the workspace — it needs `--add-dir <repo>`.
		TooledFlags: []string{
			"--mode", "accept-edits",
			"--dangerously-skip-permissions",
		},
		TooledRepoDirFlag: strPtr("--add-dir"),
		Output:            strPtr("raw"),
		StripCodeFence:    boolPtr(true),
		// EVENT-STREAM (§9.30 FR-S1/FR-S2) — VERIFIED 2026-10-20 via the S1 harness (agy 1.4.3);
		// extractor: events_agy.go. Progressive but SPARSE (init early, completion burst — see the ctor
		// doc comment record); terminal = result{status:"SUCCESS"}; errors in-stream (FR-S3). NO -p
		// (Gotcha 7): PrintFlag stays NON-NIL empty — these tokens alone switch the mode.
		EventStream:  []string{"--output-format", "stream-json"},
		Experimental: boolPtr(true), // §12.5.1.1 item 4 (stager) is now VERIFIED; kept experimental pending a full --help re-verification pass.
		// Subcommand, PromptFlag, JsonField, RetryInstruction, Env, ReasoningLevels: nil (absent).
	}
}

// builtinOpenCode returns the opencode manifest per PRD §12.6 (VERIFIED vs `opencode run --help`,
// external_deps.md §opencode), with ONE revision (delivery). opencode `run` is non-interactive and prints
// the final message to stdout. It has no global tool-disable switch and no bare flags — `run` is already a
// read-only, non-interactive one-shot (§12.7.1 "read-only constraint").
//
// REVISION (delivery): PromptDelivery="stdin" (§12.6 said "positional"). opencode `run [message..]` reads
// the prompt from STDIN when no positional message is given (verified 2026-07-08, opencode 1.1.23). stdin
// avoids the 128 KB MAX_ARG_STRLEN ceiling that positional delivery hits on ~300 KB diffs (Appendix E #1)
// — the same reason codex ships stdin (and the former gemini did). (opencode accepts a positional message too, but a single
// argv string is capped, so stdin is required for large diffs.)
//
// NOTE: (1) Subcommand = ["run"] (§12.6 writes subcommand = ["run"] → NON-NIL 1-element). (2)
// PrintFlag/DefaultModel/SystemPromptFlag/ProviderFlag are strPtr("") — §12.6 WRITES them "" (NON-NIL
// empty): `run` is already non-interactive (no print flag), user MUST set model (no single sensible
// default — model space is huge), no sys-prompt flag (sys prepended), provider is part of the model string.
// (3) BareFlags = []string{} — §12.6 writes bare_flags = []; a present empty array decodes NON-NIL empty
// (FINDING D). (4) ReasoningLevels is nil — §12.6 OMITS the key.
//
// CHROME-DISABLE (FR-C5, §9.28): verified vs `opencode run --help` (external_deps.md §opencode,
// opencode 1.1.23, 2026-07-08). opencode has NO per-surface chrome-disable switch. NOTE: the earlier
// "run is read-only by design" claim is WRONG — verified 2026-07-09, `opencode run` mutates the repo
// when the task asks it to (it staged files end-to-end); tool execution is gated by the user's opencode
// permission config (the `build` agent), not by `run` itself. bare roles stay safe in practice because a
// commit-message/planner task does not request mutation. Chrome MAY load; the call is NOT structurally
// read-only — documented LIMITATION (FR-C4).
func builtinOpenCode() Manifest {
	return Manifest{
		Name:              "opencode",
		Detect:            strPtr("opencode"),
		Command:           strPtr("opencode"),
		ListModelsCommand: []string{"opencode", "models"}, // VERIFIED 2026-07-03 via `opencode models` (exit 0); FR-L2/FR-D5.
		Subcommand:        []string{"run"},                // §12.6 `subcommand = ["run"]` → NON-NIL 1-element slice
		PromptDelivery:    strPtr("stdin"),
		PrintFlag:         strPtr(""), // §12.6 explicit empty (NON-NIL) — `run` is already non-interactive
		ModelFlag:         strPtr("-m"),
		DefaultModel:      strPtr(""), // §12.6 explicit empty (NON-NIL) — user MUST set model (Appx E #3)
		SystemPromptFlag:  strPtr(""), // §12.6 explicit empty (NON-NIL) — no sys flag on `run`; sys prepended (§12.2)
		ProviderFlag:      strPtr(""), // §12.6 explicit empty (NON-NIL) — provider is part of the model string
		BareFlags:         []string{}, // §12.6 `bare_flags = []` → NON-NIL empty slice (FINDING D); do NOT omit
		// TOOLED (stager) — VERIFIED 2026-07-09 (opencode 1.1.23) end-to-end: `run` stages exactly the
		// requested paths. opencode has NO CLI permission flag; tool execution relies on the user's opencode
		// permission config (the `build` agent's permissions — `"permission":{"*":"allow"}`). `--agent build`
		// selects that write-capable primary agent explicitly (it is also the default, but naming it makes the
		// tooled mode non-empty + unambiguous). opencode operates on its cwd, so NO TooledRepoDirFlag.
		// §12.7.1 UNSCOPED — same model as pi/agy/codex.
		TooledFlags: []string{
			"--agent", "build",
		},
		Output:         strPtr("raw"),
		StripCodeFence: boolPtr(true),
		// PromptFlag, JsonField, RetryInstruction, Env, ReasoningLevels: nil (absent in §12.6).
	}
}

// builtinCodex returns the codex manifest per PRD §12.7 (VERIFIED vs `codex exec --help`, external_deps.md
// §codex), with TWO revisions that resolve the §codex discrepancy flagged in external_deps.md:
//
//	(1) PromptDelivery="stdin" (§12.7 said "positional") — codex exec reads stdin via "-" (external_deps.md
//	    §codex BONUS FINDING); stdin avoids arg-length limits on ~300 KB diffs.
//	(2) BareFlags=["--sandbox","read-only","--ephemeral"] (§12.7 said
//	    ["--sandbox","read-only","--ask-for-approval","never"]) — --ask-for-approval is NOT a codex exec
//	    flag (it lives on interactive `codex`; codex exec is already non-interactive); --ephemeral keeps
//	    the one-shot session-clean.
//
// codex has no global tool-disable switch; --sandbox read-only constrains it to a read-only, never-ask
// profile (§12.7.1 "read-only constraint").
//
// NOTE: (1) Subcommand=["exec"] (§12.7 subcommand = ["exec"] → NON-NIL 1-element). (2) PrintFlag/
// DefaultModel/SystemPromptFlag/ProviderFlag are strPtr("") — §12.7 WRITES them "" (NON-NIL empty): exec
// is already non-interactive (no print flag), model comes from ~/.codex/config.toml (no default), no
// sys-prompt flag (sys PREPENDED to the payload per §12.2), no sub-provider. (3) ReasoningLevels is nil
// — §12.7 OMITS the key. (4) The sys prompt is prepended (no --system-prompt flag on codex exec).
//
// VERIFIED (integration, 2026-07-08, codex-cli 0.143.0): `codex exec` writes the assistant's final
// answer to stdout and exits 0 on success — confirmed end-to-end through a z.ai OpenAI-compatible proxy
// (openai_base_url). The full flag surface above (`exec` subcommand, `-m` model, `--sandbox read-only`,
// `--ephemeral`, stdin delivery with NO positional prompt so codex reads the prompt from stdin) is valid
// against 0.143.0. Event/progress chatter — including a benign "426 Upgrade Required" when the proxy
// rejects the responses-websocket and codex falls back to HTTP — goes to STDERR; stdout carries only the
// answer. `-o <file>` (write last message to file) and `--json` (JSONL events) remain fallback channels if
// a future stdout regression appears.
//
// CHROME-DISABLE (FR-C5, §9.28): verified vs `codex exec --help` (external_deps.md §codex,
// codex-cli 0.143.0, 2026-07-08). codex exec exposes NO per-surface chrome-disable switch for
// MCP/AGENTS.md/skills. --sandbox read-only + --ephemeral (bare_flags) are the read-only,
// session-clean CONSTRAINT (mutation safety, §12.7.1), NOT chrome. Chrome MAY load; the call stays
// read-only and never-mutate. Documented LIMITATION (FR-C4).
func builtinCodex() Manifest {
	return Manifest{
		Name:             "codex",
		Detect:           strPtr("codex"),
		Command:          strPtr("codex"),
		Subcommand:       []string{"exec"}, // §12.7 `subcommand = ["exec"]` → NON-NIL 1-element slice
		PromptDelivery:   strPtr("stdin"),  // REVISED #1 from §12.7 "positional" (codex exec reads stdin via "-")
		PrintFlag:        strPtr(""),       // §12.7 explicit empty (NON-NIL) — exec is already non-interactive
		ModelFlag:        strPtr("-m"),
		DefaultModel:     strPtr(""), // §12.7 explicit empty (NON-NIL) — model from ~/.codex/config.toml
		SystemPromptFlag: strPtr(""), // §12.7 explicit empty (NON-NIL) — no sys flag on exec; sys prepended (§12.2)
		ProviderFlag:     strPtr(""), // §12.7 explicit empty (NON-NIL) — codex has no sub-provider
		BareFlags: []string{
			"--sandbox", "read-only", // read-only, never-mutate profile
			"--ephemeral", // REVISED #2: run without persisting session files (replaces invalid --ask-for-approval)
		},
		// TOOLED (stager) — VERIFIED 2026-07-09 (codex-cli 0.143.0) end-to-end: stages exactly the requested
		// paths. codex's `workspace-write` sandbox keeps `.git` READ-ONLY (git add can't take the index lock),
		// so staging requires `danger-full-access`. exec mode defaults approval to "never" (non-interactive).
		// §12.7.1 UNSCOPED — same model as pi/agy: the §17.6 stager prompt + the HEAD-movement guard +
		// verifyFreezeSubset are the safety net, not sandbox-scoping. codex auto-uses its cwd as the workdir
		// (verified: "workdir: <cwd>"), so NO TooledRepoDirFlag.
		TooledFlags: []string{
			"--sandbox", "danger-full-access",
		},
		Output:         strPtr("raw"),
		StripCodeFence: boolPtr(true),
		// PromptFlag, JsonField, RetryInstruction, Env, ReasoningLevels: nil (absent in §12.7).
	}
}

// builtinCursor returns the cursor manifest per PRD §12.7 (VERIFIED vs `agent --help`, external_deps.md
// §cursor), VERBATIM (no revisions). The standalone Cursor Agent binary is `agent` (so Detect/Command =
// "agent", NOT "cursor" — cursor is the ONLY provider where detect ≠ name). cursor's -p print mode
// defaults to FULL tool access; we override with --mode ask ("Q&A style, read-only, no edits") + --trust
// (skip the workspace-trust prompt) so it cannot mutate the repo (§12.7.1 "read-only constraint").
//
// NOTE: (1) Detect/Command = "agent" (≠ Name "cursor") — §12.7 writes detect/command = "agent". (2)
// Subcommand = []string{} — §12.7 writes subcommand = []; a present empty array decodes NON-NIL empty
// (FINDING D); write it explicitly (do NOT omit → nil). (3) DefaultModel/SystemPromptFlag/ProviderFlag
// are strPtr("") — §12.7 WRITES them "" (NON-NIL empty): cursor has per-account model availability (no
// single default), no sys-prompt flag (sys prepended), no sub-provider. (4) ReasoningLevels is nil —
// §12.7 OMITS the key. (5) The sys prompt is prepended (no --system-prompt flag on agent).
//
// CONFIRMED (integration, 2026-07-09, cursor-agent): `--mode ask` DOES win over `-p`'s default
// full-tools profile — the bare combo (-p --mode ask --trust) is genuinely read-only (emitted clean
// JSON with no mutation). cursor is STAGER-CAPABLE: tooled omits --mode so -p's full tool access
// applies, plus --yolo to auto-approve non-interactively (verified: staged exactly the requested paths).
// §12.7.1 UNSCOPED (like pi/agy/codex/opencode). NOTE: free Cursor plans allow ONLY `--model auto`;
// an invalid/non-entitled model errors to STDERR with empty stdout.
//
// CHROME-DISABLE (FR-C5, §9.28): verified vs `agent --help` (external_deps.md §cursor). cursor
// exposes NO per-surface chrome-disable switch. --mode ask + --trust (bare_flags) are the read-only
// Q&A CONSTRAINT (mutation safety, §12.7.1), NOT chrome. Chrome MAY load; the call stays read-only.
// Documented LIMITATION (FR-C4).
//
// EVENT-STREAM (§9.30 FR-S1/FR-S2) — NOT VERIFIED 2026-10-20 (agent 2026.08.04-aaa8809):
// UNAUTHENTICATED on this machine. What was run (harness P2.M2.T1.S1, TestEventStreamVerify/cursor;
// evidence: plan/022_856008a8cbb5/P2M2T1S3/research/streamjson_capture_2026-10-20.log):
// STAGECOACH_VERIFY_EVENT_FLAGS_CURSOR='--output-format stream-json --stream-partial-output'
// (FR-S1's full form). The happy probe produced ZERO stdout lines and exited 1 at 572ms with
// stderr "Error: Authentication required. Please run 'agent login' first, or set CURSOR_API_KEY
// environment variable." — nothing to prove (i)/(ii)/(iii) on. `agent models` from the same shell
// confirms (auth required; findings.md §cursor noted the same condition in July 2026). No model
// override was applicable (realDefaults.cursor is "" — per-account default; auth comes first).
// RETRY CONDITIONS: authenticate (`agent login`, or CURSOR_API_KEY/CURSOR_AUTH_TOKEN) with a
// usable per-account model, then re-run the harness with the full FR-S1 form. No EventStream, no
// extractor, no ledger entry.
func builtinCursor() Manifest {
	return Manifest{
		Name:              "cursor",
		Detect:            strPtr("agent"),             // §12.7 detect = "agent" — the binary is `agent` (≠ Name "cursor")
		Command:           strPtr("agent"),             // §12.7 command = "agent"
		ListModelsCommand: []string{"agent", "models"}, // VERIFIED 2026-07-03: `agent --help` lists `models`; live run exits 1 (auth required) — valid for authed users, FR-L1 fallback covers unauthed. Binary is `agent` (≠ name). FR-L2/FR-D5.
		Subcommand:        []string{},                  // §12.7 `subcommand = []` → NON-NIL empty slice (FINDING D); do NOT omit
		PromptDelivery:    strPtr("positional"),
		PrintFlag:         strPtr("-p"), // §12.7 `-p` = non-interactive (writes answer to stdout)
		ModelFlag:         strPtr("--model"),
		DefaultModel:      strPtr(""), // §12.7 explicit empty (NON-NIL) — user must set (per-account availability)
		SystemPromptFlag:  strPtr(""), // §12.7 explicit empty (NON-NIL) — no sys flag on agent; sys prepended (§12.2)
		ProviderFlag:      strPtr(""), // §12.7 explicit empty (NON-NIL) — cursor has no sub-provider
		BareFlags: []string{
			"--mode", "ask", // "Q&A style, read-only" — overrides -p's default full-tools profile
			"--trust", // skip the workspace-trust prompt (else -p would block)
		},
		// TOOLED (stager) — VERIFIED 2026-07-09 (cursor-agent) end-to-end: stages exactly the requested
		// paths. `-p` (PrintFlag, shared with bare) is non-interactive WITH FULL TOOLS (write+shell);
		// `--mode ask` (bare) overrides that to read-only, so tooled OMITS --mode. `--yolo` (= --force)
		// auto-approves tool calls non-interactively; `--trust` skips the workspace prompt. cursor defaults
		// to its cwd as the workspace, so NO TooledRepoDirFlag. §12.7.1 UNSCOPED (like pi/agy/codex/opencode).
		TooledFlags: []string{
			"--trust", // skip the workspace-trust prompt (else -p would block)
			"--yolo",  // auto-approve tool calls non-interactively (alias for --force)
		},
		Output:         strPtr("raw"),
		StripCodeFence: boolPtr(true),
		// PromptFlag, JsonField, RetryInstruction, Env, ReasoningLevels: nil (absent in §12.7).
	}
}
