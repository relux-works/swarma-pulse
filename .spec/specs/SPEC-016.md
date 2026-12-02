# SPEC-016: Product-Card v5 Self & Bounded Target Environment Projections (pulse-view/v6, v7)

<!-- axiloom-spec-sync: key=SPEC-016 type=spec state=accepted rev_no=5 rev_id=rev_cuhu5j7dzwnwmfbzzisiwdst7q -->

> **Key:** `SPEC-016` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_cuhu5j7dzwnwmfbzzisiwdst7q`)
> **Grounded On:** [SPEC-009](./SPEC-009.md), [SPEC-015](./SPEC-015.md)
> **Supports:** [CONF-004](./CONF-004.md), [REG-001](./REG-001.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for `haligward-pulse me --local-unsigned --view environment` on `product-card/v5` snapshots (`SPEC-015`): self environment projection (`pulse-view/v6` with `pulse-environment/v1`) and bounded explicit target environment projection via `--member EXACT_ID` (`pulse-view/v7` with `pulse-environment/v2` supporting nullable chat identities for non-chat targets), together with the strict authoring preservation ledger and usable-adoption boundary.

### Scope
- Strict validation of optional closed `pulse` (`pulse-member-environment/v1`) on v5 conversational agents (forbidden on humans and services).
- Closed 17-field `pulse-view/v6` (self mode, `self` object, `pulse-environment/v1`) and closed 17-field `pulse-view/v7` (target mode with `--member EXACT_ID`, `target` object, `pulse-environment/v2` with nullable `a2a.agent` and `a2a.resolved_name`).
- Direct-manager or explicit-self target authorization rule (strictly based on mechanical `responsibility` and exact `target.parent == caller.id`).
- Exact CLI evaluation and refusal ordering (`target_unknown`, `target_ineligible`, `target_forbidden`, `environment_invalid`).
- Explicit v3-to-v5 lossless authoring ledger rules and separation of staging, canonical replacement, and usable adoption.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns launching the target seat using canonical profile/runtime/working-root selections and proving actual profile/model readback; a `pulse-view/v7` receipt NEVER launches or restarts a session.
- **External Messaging Transport & Account Provisioning (Out of Scope)**: non-chat targets emit `resolved_name: null` and `a2a.agent: null` even when a prospective `domain-star-v1` tuple is declared; prospective tuples create zero accounts.
- **External Custodian & Canonical Card Swap (Out of Scope)**: staging, canonical card/pin replacement, rollback byte retention, and usable-adoption readback verification are separate custodian operations; card rollback restores bytes/pins only, NOT running sessions.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ENVV5-001` | `decided` | On `product-card/v5`, ONLY conversational `kind: "agent"` members (`responsibility != "service"`) MAY declare `pulse` (`pulse-member-environment/v1`); human and service members MUST forbid `pulse`. Both `--view environment` and `--view governance` MUST validate EVERY supplied `pulse` extension (including unselected members) BEFORE projection. |
| `HP-ENVV5-002` | `decided` | `--member VALUE` MUST be accepted ONLY with `--view environment` and ONLY on `product-card/v5` (other views or missing/empty/duplicate `--member` refuse `usage` exit `2` before file access; legacy v3/company cards with `--member` refuse `unsupported_schema` exit `1`). `VALUE` MUST match exact unqualified `member.id` with zero trimming, normalization, slash-splitting, or MXID/title interpretation. |
| `HP-ENVV5-003` | `decided` | Without `--member`, `--view environment` on v5 MUST emit `schema: "pulse-view/v6"`, `query: {"view": "environment"}`, `self` object, `hierarchy_status: "self-only; hierarchy not disclosed"`, and `self.environment.schema: "pulse-environment/v1"`. With `--member VALUE`, it MUST emit `schema: "pulse-view/v7"`, `query: {"view": "environment", "member": VALUE}`, `target` object (NO `self` key), `hierarchy_status: "target-only; hierarchy not disclosed"`, and `target.environment.schema: "pulse-environment/v2"`. |
| `HP-ENVV5-004` | `decided` | `caller` MUST ALWAYS identify the actual invoking local agent context (`cryptographically_verified: false`, `trust: "single-user local trust"`) even when `--member` selects another subject; a matching service caller MUST refuse `environment_invalid`, and humans MUST NEVER match as callers. |
| `HP-ENVV5-005` | `decided` | An eligible agent caller MAY select itself via `--member <own_id>`. Selecting a DIFFERENT target MUST require BOTH: (a) caller `responsibility in {"keeper", "orchestrator"}` (free `role` title grants ZERO privilege), AND (b) `target.parent` is a local string equal to caller's exact `member.id` (direct child ONLY; ancestors, peers, grandchildren, and another manager's children MUST refuse `target_forbidden`). |
| `HP-ENVV5-006` | `decided` | After source validation and caller eligibility, target refusals MUST evaluate in exact order: (1) `target_unknown` (absent from `members[]`), (2) `target_ineligible` (`kind == "human"` or `responsibility == "service"`), (3) `target_forbidden` (not self and not caller's direct child under keeper/orchestrator responsibility), (4) `environment_invalid` (invalid inherited coordinate). |
| `HP-ENVV5-007` | `decided` | In `pulse-environment/v2` (`pulse-view/v7`), a chat target emits its full MXID in `target.resolved_name` and `a2a.resolved_name` and bare localpart in `a2a.agent`; a non-chat target MUST emit `null` for ALL THREE even when a prospective `domain-star-v1` tuple is declared. `missing` is the sorted subset of `["a2a.agent", "a2a.config_profile", "a2a.resolved_name", "network", "working_root"]`; `state` is `"complete"` iff `missing` is empty. |
| `HP-ENVV5-008` | `decided` | `working_root` precedence by presence is `pulse.working_root` -> `member.clone` -> LOCAL `project.location.path` (a `remote` project's `project_locator` or `checkout_path` MUST NEVER supply `working_root`, though explicit `pulse.working_root` or `member.clone` remain card-relative coordinates even on a remote project). |
| `HP-ENVV5-009` | `open` | Usable operator adoption of canonical v5 environment declarations requires a separately reviewed lossless authoring ledger, canonical card/pin swap verification, and actual external manager launch with live profile/model readback (Out of Scope). |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Public CLI Evaluation Order (`--view environment`)
1. Selector validation (`usage`, exit `2`).
2. `getuid() == geteuid()` (`input_trust`, exit `1`).
3. Empty caller-context check (`caller_context`, exit `1`).
4. Safe nonsymlink owner-held file read (`<= 1 MiB`) (`input_path` / `input_trust` / `input_limit` / `input_unreadable`, exit `1`).
5. Raw SHA-256 digest match (`source_digest`, exit `1`).
6. Remaining caller-context syntax check (`caller_context`, exit `1`).
7. Schema dispatch (`product-card/v5` -> strict v5 validation + all `pulse` extensions -> `card_invalid`; legacy v3/company -> `SPEC-009` unless `--member` present -> `unsupported_schema`; `product-card/v4` -> `unsupported_schema`).
8. Caller resolution (`caller_unknown`, `caller_ambiguous`, service caller -> `environment_invalid`).
9. Subject eligibility (`target_unknown` -> `target_ineligible` -> `target_forbidden` -> `environment_invalid`).
10. Closed `pulse-view/v6` or `pulse-view/v7` projection, full buffer (`output_encoding`), stdout write (`output_write`).

### Target Authorization Matrix
| Caller `responsibility` | Target `kind` / `responsibility` | Relation to Caller | Result |
| --- | --- | --- | --- |
| Any eligible conversational agent | Absent from `members` | Any | Refuse `target_unknown` (exit `1`) |
| Any eligible conversational agent | `human` or `service` | Any (even direct child) | Refuse `target_ineligible` (exit `1`) |
| Any eligible conversational agent | Conversational agent | `target.id == caller.id` | `Admit` (`pulse-view/v7`) |
| `keeper` or `orchestrator` | Conversational agent (active/parked/retired) | `target.parent == caller.id` | `Admit` (`pulse-view/v7`) |
| `keeper` or `orchestrator` | Conversational agent | Peer, superior, grandchild, or other manager's report | Refuse `target_forbidden` (exit `1`) |
| Non-manager (`developer`, `tester`, `reviewer`, `architect`, `researcher`) | Conversational agent | `target.id != caller.id` | Refuse `target_forbidden` (exit `1`) |

### Verdict Semantics
- `Admit` (exit `0`): Complete closed 17-field `pulse-view/v6` or `pulse-view/v7` JSON + `\n`.
- `Refuse` (exit `1` or `2`): Empty stdout, single `RULE <rule>: $\n` on stderr.
- `Close`: `environment.state: "incomplete"` (explicit nulls + sorted `missing`), non-chat `resolved_name: null`, `sources[0].validation` limitation (`local declarations only; source attestations and star reservations unverified`), `freshness: "unknown"`, `observations.*: {"state": "unknown"}`.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
# Self mode -> pulse-view/v6 (pulse-environment/v1)
haligward-pulse me --local-unsigned --view environment \
  --card /absolute/clean/product-card.yaml --revision sha256:<64HEX> --format json

# Target mode -> pulse-view/v7 (pulse-environment/v2)
haligward-pulse me --local-unsigned --view environment --member <EXACT_MEMBER_ID> \
  --card /absolute/clean/product-card.yaml --revision sha256:<64HEX> --format json
```

### Closed `pulse-view/v6` & `pulse-view/v7` Root (17 Exact Keys)
`schema` (`"pulse-view/v6"` or `"pulse-view/v7"`), `mode` (`"local-unsigned"`), `query` (`{"view": "environment"}` or `{"view": "environment", "member": "<EXACT_ID>"}`), `caller`, `known_limit`, `sources` (1-item array with `id`, `schema: "product-card/v5"`, `revision`, `sha256`, `card_root`, `freshness: "unknown"`, `observed_at: null`, `validation: "local declarations only; source attestations and star reservations unverified"`), `self` (v6) OR `target` (v7), `peers: []`, `direct_reports: []`, `descendants: []`, `superiors: []`, `projects` (subject's single declared project), `products: []`, `boundaries: []`, `hierarchy_status` (`"self-only; hierarchy not disclosed"` for v6; `"target-only; hierarchy not disclosed"` for v7), `observations`, `query_observed_at`.

### Subject (`self` / `target`) & `pulse-environment/v1` vs. `v2`
- **Subject (13 exact keys):** `key`, `kind` (`"agent"`), `role` (title), `responsibility` (mechanical Role), `scope`, `desired_state`, `resolved_name` (full MXID, or `null` for non-chat v7 target), `execution_binding` (`{key, operator, host, connection}`), `profile` (`{requirement, selected}`), `project` (`<product>/<project>`), `project_state` (`"declared"`), `level` (`product`|`project`|`member`), `environment`.
- **`environment` (8 exact keys):** `schema` (`"pulse-environment/v1"` for v6; `"pulse-environment/v2"` for v7), `state` (`"complete"`|`incomplete`), `profile` (`{key, source, requirement, selected}`), `runtime` (`{kind, model, effort}`), `a2a` (`{agent, resolved_name, binding, operator, host, connection, server_name, config_profile}` — NO `homeserver`), `working_root` (`{source, base: "card", path, origin}` | `null`), `network` (`{mode: "direct"}` | `{mode: "proxy", ref}` | `null`), `missing` (sorted array).
- **V5 parser rules for `pulse` extension (`internal/cardv4`):** `null_value`, `missing_field`, `enum_value`, `object_shape`, `unknown_field`, `environment_selector_format`, `environment_path_format` (collapsed to `card_invalid` at Pulse CLI boundary).

## 5. Honest Threat Model, Security & Access Control Invariants

- **Bounded Disclosure Against Horizontal/Vertical Traversal:** Restricting `--member` to explicit self or direct children of a `keeper`/`orchestrator` prevents workers from inspecting peers' or managers' launch coordinates and prevents managers from traversing grandchildren or foreign-manager reports.
- **No Title Escalation:** Checking mechanical `responsibility` (not `role` display title) stops privilege escalation via free-form titles.
- **No Unrepresented Seat Fabrication:** A seat absent from `members[]` (such as a staffing slot) refuses `target_unknown` rather than synthesizing an environment.
- **Same-UID Trust Limit:** Identical to `SPEC-008`; single-UID local caller claims are unverified, and raw card filesystem permissions still control direct file reads.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Fixtures & Tests | Verification Gate |
| --- | --- | --- | --- |
| V5 `pulse` extension grammar & human/service prohibition (`HP-ENVV5-001`) | `CONF-004` | `docs/fixtures/v5/environment-authored-v5.json`, `internal/cardv4/environment_test.go`, `internal/cardv4/v5_test.go` | Closed extension validation, human/service refusal, unselected invalid extension refusal |
| `pulse-view/v6` self & `pulse-view/v7` bounded target (`HP-ENVV5-002`–`008`) | `CONF-004` | `internal/pulse/environment_v5_test.go`, `environment_effect_test.go`, `environment_preservation_test.go`, `environment_receipt_test.go` | Exact 17-field v6/v7 schemas, non-chat nullable identity (`pulse-environment/v2`), exact refusal ordering (`target_unknown` > `target_ineligible` > `target_forbidden` > `environment_invalid`), remote-project no-fallback |
| Authoring preservation ledger (`HP-ENVV5-009`) | `CONF-004` | `docs/fixtures/v5/environment-source-v3.json`, `docs/fixtures/v5/environment-preservation-ledger.json`, `internal/pulse/environment_preservation_test.go` | Two-way v3->v5 preservation checks pass; live manager launch remains `open` |
| Race & vet gate | `CONF-004` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse -run "TestEnvironmentV5|TestV5Environment|TestPreservation"` | 0 data races, 0 file mutations |
