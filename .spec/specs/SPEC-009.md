# SPEC-009: Legacy Declared Self Environment & Launch-Coordinate Boundary

<!-- axiloom-spec-sync: key=SPEC-009 type=spec state=accepted rev_no=5 rev_id=rev_brcx3eeyxbaufpt55wylpb445y -->

> **Key:** `SPEC-009` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_brcx3eeyxbaufpt55wylpb445y`)
> **Grounded On:** [SPEC-008](./SPEC-008.md)
> **Supports:** [CONF-003](./CONF-003.md), [SPEC-010](./SPEC-010.md), [SPEC-016](./SPEC-016.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for the legacy declared self-environment projection (`haligward-pulse me --local-unsigned --view environment`) over one explicitly pinned `product-card/v3` or `company-card/v1` snapshot, returning closed `pulse-view/v2` with `self.environment` (`pulse-environment/v1`), together with the closed optional member extension `pulse-member-environment/v1`.

### Scope
- Closed optional member extension `pulse` (`schema: "pulse-member-environment/v1"`) on `product-card/v3` and `company-card/v1` members.
- Closed 17-field `pulse-view/v2` root schema and closed `pulse-environment/v1` payload schema for self-only declared profile, runtime, messaging (`a2a`), `working_root`, and `network` coordinates.
- Deterministic `working_root` precedence (`pulse.working_root` -> `member.clone` -> local `project.path`), `complete` vs. `incomplete` state, and sorted `missing` field array.
- Whole-card validation of all supplied member extensions prior to projecting only the caller's environment.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): consumes declared environment coordinates only after independently admitting working root, profile installation, config profile, and proxy configuration; a `state: "complete"` declaration NEVER grants launch permission.
- **External Proxy & Network Configuration Provider (Out of Scope)**: symbolic `network.ref` and `a2a.config_profile` selectors are opaque names resolved solely by the downstream consumer's admitted config; Pulse never inspects proxy configs or dials networks.
- **External Filesystem & Profile Custody (Out of Scope)**: Pulse validates declared relative coordinate syntax ONLY; it NEVER opens, stats, or checks existence/symlinks of `working_root`, `profiles_root`, or `profile.path`.
- **Product-Card v5 Environment & Explicit Targets (`SPEC-016`)**: `product-card/v5` uses `pulse-view/v6` / `pulse-view/v7`; `product-card/v4` refuses `--view environment` (`unsupported_schema`).

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ENV-001` | `decided` | Legacy `--view environment` MUST accept ONLY one pinned `product-card/v3` or `company-card/v1` snapshot (never opening referenced cards, refusing `--sources`/`--sources-revision`/`--root` with `usage` exit `2`, and refusing `product-card/v4` with `unsupported_schema` exit `1`; `product-card/v5` follows `SPEC-016`). |
| `HP-ENV-002` | `decided` | Every supplied `members[].pulse` extension across ALL members in the card (including non-self members) MUST be validated strictly against closed `pulse-member-environment/v1` BEFORE projecting the caller; any unknown key, wrong version, wrong type, null value, malformed selector, or malformed relative coordinate anywhere in the card MUST refuse `environment_invalid` (exit `1`) with empty stdout. |
| `HP-ENV-003` | `decided` | `self.environment.working_root` MUST select by presence in exact precedence: (1) `pulse.working_root` (`origin: "pulse.working_root"`), (2) `member.clone` (`origin: "member.clone"`), (3) caller's local `project.path` (`origin: "project.path"`), or `null` if none is declared. An invalid present higher-precedence value MUST refuse rather than fall through. |
| `HP-ENV-004` | `decided` | `self.environment.a2a` MUST export `agent`, `resolved_name`, `binding`, `operator`, `host`, `connection`, `server_name`, and `config_profile` (nullable) and MUST NOT export `connections[k].homeserver` HTTPS endpoints or any credential material. |
| `HP-ENV-005` | `decided` | `self.environment.network` MUST be `null` when undeclared, `{ "mode": "direct" }`, or `{ "mode": "proxy", "ref": "<SELECTOR>" }`; there MUST be NO implicit fallback to `direct`. |
| `HP-ENV-006` | `decided` | When any of `a2a.config_profile`, `network`, or `working_root` is `null`, `self.environment.state` MUST be `"incomplete"` and `self.environment.missing` MUST contain the lexicographically sorted subset of `["a2a.config_profile", "network", "working_root"]` corresponding to the null fields; otherwise `state` MUST be `"complete"` and `missing` MUST be `[]`. Optional `runtime.effort: null` MUST NOT be listed in `missing`. |
| `HP-ENV-007` | `decided` | The default view without `--view` (`SPEC-008`) MUST preserve its `pulse-view/v1` output and MUST NOT be altered by the presence of a valid `pulse` extension on a v3 card. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Launch-Coordinate Derivation & Completeness Model
1. Admit CLI selectors (`--view environment`, no `--sources`/`--root`, no `--member` on legacy cards -> `unsupported_schema` if `--member` passed on v3/company), UID trust, safe nonsymlink file custody, exact SHA-256 digest, and caller localpart (`SPEC-008`).
2. Validate complete `product-card/v3` or `company-card/v1` graph AND validate every member's optional `pulse` extension (`environment_invalid`).
3. Derive `self.level`: `"company"` for `company-card/v1` members; `"product"` for `keeper`, `"project"` for `orchestrator`, `"member"` for all other roles on `product-card/v3`.
4. Compute `working_root` via exact precedence; compute `missing` as sorted list of null fields among `a2a.config_profile`, `network`, `working_root`.
5. Set `state = "complete"` iff `len(missing) == 0`, else `"incomplete"`.
6. Emit buffered closed 17-field `pulse-view/v2` JSON document with `query: {"view": "environment"}`, single-element `sources: [SourceReceipt]`, empty `peers`/`direct_reports`/`descendants`/`superiors`/`products`/`boundaries`, and `hierarchy_status: "self-only; hierarchy not disclosed"`.

### Verdict Semantics
- `Admit` (exit `0`): Complete `pulse-view/v2` emitted; `state: "complete"` or `state: "incomplete"` is explicit declarative data.
- `Refuse` (exit `1` or `2`): Malformed extension anywhere refuses `RULE environment_invalid: $`; wrong view/flags refuse `RULE usage: $` (exit `2`); v4 refuses `RULE unsupported_schema: $`.
- `Close`: `state: "incomplete"` with explicit `null` fields and sorted `missing` array; `freshness: "unknown"`; all `observations.*` remain `{"state": "unknown"}`. Consumers MUST refuse launching from an `incomplete` environment rather than inventing values.

## 4. Wire / CLI / Config / Registry Contract

### Closed Member Extension (`pulse-member-environment/v1`)
```yaml
pulse:
  schema: pulse-member-environment/v1   # REQUIRED literal
  a2a_config_profile: primary-config    # OPTIONAL selector
  working_root: ../project-dir          # OPTIONAL relative coordinate
  network:                              # OPTIONAL closed union
    mode: proxy                         # "direct" (no ref) OR "proxy" (ref REQUIRED)
    ref: proxy-main                     # selector
```
- **Selector grammar (`a2a_config_profile`, `network.ref`):** `^[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}$` (case preserved).
- **Relative coordinate grammar (`working_root`):** Nonempty UTF-8 string; NO NUL or ASCII control characters; NO leading `/`, `~`, or `\`; NO `\` anywhere; NO URI scheme (`scheme:`) or Windows drive prefix (`C:`). Relative `.` and sibling `..` components ARE allowed as declarative coordinates.

### Closed `pulse-view/v2` Root (17 Exact Keys)
`schema` (`"pulse-view/v2"`), `mode` (`"local-unsigned"`), `query` (`{"view": "environment"}`), `caller`, `known_limit`, `sources` (array of 1 `SourceReceipt` with `id`, `schema`, `revision`, `sha256`, `card_root`, `freshness`, `observed_at`), `self` (baseline v1 fields + `level` + `environment`), `peers` (`[]`), `direct_reports` (`[]`), `descendants` (`[]`), `superiors` (`[]`), `projects` (0 or 1 item; always `[]` for `company-card/v1`), `products` (`[]`), `boundaries` (`[]`), `hierarchy_status` (`"self-only; hierarchy not disclosed"`), `observations`, `query_observed_at`.
*(Note: root-level `product`, `member`, and singular `source` from `pulse-view/v1` are ABSENT in `pulse-view/v2`.)*

### Closed `self.environment` (`pulse-environment/v1`, 8 Exact Keys)
| Field | Exact Closed Shape |
| --- | --- |
| `schema` | Literal `"pulse-environment/v1"` |
| `state` | `"complete"` or `"incomplete"` |
| `profile` | `{ "key": "<profile_key>", "source": LocalProfileSource \| RegistryProfileSource, "requirement": { "context", "compatible" }, "selected": { "version", "source_rev", "lock_sha256" } }`. Local source: `{ "source": "<card_id>", "base": "profiles_root", "profiles_root": "<rel>", "path": "<rel>" }`. Registry source: `{ "source": "<card_id>", "base": "registry", "repo": "<repo>", "directory": "<rel>" }`. |
| `runtime` | `{ "kind": "codex_cli"\|"claude_code", "model": "<text>", "effort": "<text>" \| null }` |
| `a2a` | `{ "agent": "<localpart>", "resolved_name": "<full MXID>", "binding": "<key>", "operator": "<text>", "host": "<text>", "connection": "<key>", "server_name": "<DNS>", "config_profile": "<selector>" \| null }` |
| `working_root` | `{ "source": "<card_id>", "base": "card", "path": "<rel>", "origin": "pulse.working_root"\|"member.clone"\|"project.path" }` or `null` |
| `network` | `{ "mode": "direct" }` or `{ "mode": "proxy", "ref": "<selector>" }` or `null` |
| `missing` | Sorted array of strings drawn from `["a2a.config_profile", "network", "working_root"]` |

### Refusal Codes
All `SPEC-008` refusal codes apply, plus `environment_invalid` (exit `1`) for any malformed `pulse` extension or invalid coordinate anywhere in the card, and `unsupported_schema` (exit `1`) for `product-card/v4` or `--member` on legacy v3/company cards.

## 5. Honest Threat Model, Security & Access Control Invariants

- **No Implicit Filesystem or Native-Home Inspection:** Pulse MUST NOT open `working_root`, resolve symlinks on declared coordinates, inspect `$HOME`, probe installed profiles, or read proxy/messaging configs. All coordinate checks are pure syntax validation; actual filesystem admission belongs to the External Session Host / Launcher (Out of Scope).
- **No Endpoint or Secret Disclosure:** `connections.<k>.homeserver` HTTPS endpoints, bearer tokens, proxy credentials, and other members' `pulse` extensions are strictly excluded from output.
- **Whole-Card Validation Gate:** A malformed `pulse` extension on a non-self member still refuses the entire query (`environment_invalid`) without echoing the offending value or member key.
- **Single-UID Trust Limit:** Identical to `SPEC-008`; `known_limit` and `caller.cryptographically_verified: false` remain mandatory.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| Complete & incomplete self environment on v3 & company cards (`HP-ENV-001`, `HP-ENV-006`) | `CONF-003` | `internal/pulse/environment_test.go`, `internal/pulse/testdata/legacy-v3-environment.json`, `legacy-company-environment.json`, `before-routes-v3-environment.json` | Exact 17-field `pulse-view/v2` + `pulse-environment/v1`, sorted `missing`, explicit nulls |
| Precedence & non-self extension refusal (`HP-ENV-002`, `HP-ENV-003`) | `CONF-003` | `internal/pulse/environment_test.go` | Precedence `pulse.working_root > member.clone > project.path`; bad non-self extension refuses `environment_invalid` |
| No endpoint leakage, no direct fallback, v4 rejection (`HP-ENV-004`, `HP-ENV-005`) | `CONF-003` | `internal/pulse/environment_test.go`, `internal/pulse/v4_test.go` | `homeserver` absent; omitted `network` is `null`; v4 refuses `unsupported_schema` |
| Race & vet gate | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse -run TestEnvironment` | 0 data races, 0 file mutations |
