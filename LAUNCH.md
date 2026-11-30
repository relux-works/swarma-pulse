# Haligward Pulse (`haligward-pulse`) — Haligward & Sanctuary Launch Specification

- **Axiloom Project:** `Archon Pulse` (current historical slug `archon-pulse`, `proj_xd5glidyhdre7dpgbkmv47uoum`); product renamed Haligward Pulse
- **Required Haligward Profile:** `tech-lead` (from `https://github.com/relux-works/agentic-profiles`)
- **Supervisor:** `haligward-sanctuary` (`/Users/alexis/.local/bin/haligward-sanctuary`), compatibility `archon-sanctuary`
- **Environment Manager:** `haligward` (`/Users/alexis/.local/bin/haligward`), compatibility `archon`

Use `HALIGWARD_PROFILE=tech-lead`; older environment-manager installations accept
compatibility `ARCHON_PROFILE=tech-lead`. On those installations, substitute
`archon` / `archon-sanctuary` for the commands below and use the compatibility
profile variable with the same profile and supervision workflow.

## 1. How to Launch a Supervised Lead or Worker Session (Codex or Claude)

Never launch raw `codex` or `claude` without its resolved Haligward environment and `haligward-sanctuary` supervision.

### Step A — Verify / Sync Profile Environment
```bash
/Users/alexis/.local/bin/haligward profile sync tech-lead
```
Resolved managed homes:
- **Codex (`codex_cli`):** `CODEX_HOME=/Users/alexis/.curator/environments/tech-lead/codex_cli`
- **Claude (`claude_code`):** `CLAUDE_CONFIG_DIR=/Users/alexis/.curator/environments/tech-lead/claude_code`

### Step B — Start Session Under `haligward-sanctuary` with `GoalChain` & `WakeHook`
```bash
EXEC_ID="haligward-pulse-lead"
SHOME="/Users/alexis/.archon/sanctuary"
mkdir -m 0700 -p "$SHOME/sessions/$EXEC_ID"

cat > "$SHOME/sessions/$EXEC_ID/plan.json" << 'PLAN'
{
  "binary": "/opt/homebrew/bin/codex",
  "args": ["exec", "--dangerously-bypass-approvals-and-sandbox", "<YOUR_TASK_PROMPT>"],
  "cwd": "/Users/alexis/src/relux-works/haligward-pulse",
  "env": [
    "CODEX_HOME=/Users/alexis/.curator/environments/tech-lead/codex_cli",
    "HALIGWARD_PROFILE=tech-lead",
    "PATH=/Users/alexis/.local/bin:/Users/alexis/src/relux-works/axiloom-client/bin:/Users/alexis/src/relux-works/axiloom-configurator-client/bin:/opt/homebrew/bin:/usr/bin:/bin"
  ]
}
PLAN

/Users/alexis/.local/bin/haligward-sanctuary start \
  --home "$SHOME" --execution "$EXEC_ID" --adapter json-fixture --input-state idle \
  --vendor openai --model gpt-6.1-sol --reasoning high \
  --workspace "/Users/alexis/src/relux-works/haligward-pulse" --plan "$SHOME/sessions/$EXEC_ID/plan.json" &

# Attach WakeHook (wakes supervisor only when session + all spawned subagents are quiescent)
/Users/alexis/.local/bin/haligward-sanctuary hooks add \
  --home "$SHOME" --execution "$EXEC_ID" --id "wake-supervisor" \
  --on "quiescent,goal_step,goal_completed,goal_stalled" \
  --notify-execution "cto"

# Attach Quiescence-Aware GoalChain (will NOT nudge while spawned subagents are running)
/Users/alexis/.local/bin/haligward-sanctuary goal set \
  --home "$SHOME" --execution "$EXEC_ID" --grace-ms 1500 \
  --step "Step 1: Orient via axiloom guide --with-status and execute task" \
  --step "Step 2: Verify axiloom validate --strict (0/0)::axiloom validate --strict"
```

Current-generation worker harnesses use Codex `gpt-6.1-sol` or Claude
`claude-sonnet-5-5` through Sanctuary with the resolved profile environment. For
Claude, select its managed home and the matching vendor/model rather than the
Codex-specific plan above. The Lead adversarially reviews worker diffs and
offloads heavy Go test, race, and vet suites to `work-mac` (with a private
`0700` `TMPDIR` under `$HOME/Library/Caches`).

## 2. Profile Governance Rule
- **Do NOT create ad-hoc or duplicate profiles.** If a worker requires a new capability or profile change, request it from the CTO (`cto`) so `relux-works/agentic-profiles` remains a single clean taxonomy.
