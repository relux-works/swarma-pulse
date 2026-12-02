# CONF-001: V3/V4 Product-Card Conformance Corpus & Refusal Oracles

<!-- axiloom-spec-sync: key=CONF-001 type=conformance state=accepted rev_no=5 rev_id=rev_ehsghf2eeamif7zokswa4syqhy -->

> **Key:** `CONF-001` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_ehsghf2eeamif7zokswa4syqhy`)
> **Grounded On:** [SPEC-003](./SPEC-003.md), [SPEC-004](./SPEC-004.md)
> **Supports:** [SPEC-005](./SPEC-005.md)

## 1. Abstract, Scope & Non-Goals

This executable conformance vector suite defines the language-agnostic positive, intended-negative, and forbidden-effect oracles for `product-card/v3` (`SPEC-003`), `product-card/v4` (`SPEC-004`), and the read-only validator and layout checker (`SPEC-005`).

### Conformance Metadata
- **Vector Paths (`vector_path`):** `docs/fixtures/v4/full/coverage.json`, `internal/cardv4/testdata/vector-oracles.json`, `internal/cardv4/testdata/negative-oracles.json`, `internal/cardv4/testdata/v3-rule-cases.json`, `docs/specs/conformance-v1.json`
- **Primary Runner Tool (`runner_tool`):** `TOOL-005` (`go test -race -count=1 ./internal/cardv4 ./cmd/card-v4-validate`) and `TOOL-002` (`card-v4-validate`)
- **Executable Case Count:** `37` core isolated vectors + `7` full-card negative oracles + `15` v3.1 rule oracles (`R1`–`R16` static) + rooted layout (`R7`) and trailing-separator escape suites (`>= 59` named oracle cases).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Illustrative Signed-Caller & Live-Migration Vectors (Out of Scope):** The signed-caller (`pulse-caller/v1`) and live-migration scenarios in `docs/specs/conformance-v1.json` are illustrative specification data only; they MUST NOT be claimed as executed production cryptographic verification or live account migration.
- **External Launcher Runtime Enforcement (Out of Scope):** The `service_session_forbidden` launcher control in `docs/fixtures/v4/full/operation-cases.json` defines the required boundary for an External Supervised Session Host / Launcher (Out of Scope); static v4 service acceptance MUST NOT claim that an external launcher executed that control.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONF1-001` | `decided` | Every negative conformance vector MUST pair with a nearby valid positive control and MUST assert the exact `(result, rule, location, exit)` quadruple plus empty stdout; an unrelated parse or setup failure MUST NOT count as the intended rejection. |
| `HP-CONF1-002` | `decided` | Conformance runners MUST assert zero forbidden side effects via byte-inventory checks, captured-output checks, and inert known-violation controls (including an outside-access spy and static source/API import admission scan). |
| `HP-CONF1-003` | `decided` | All 37 vectors in `internal/cardv4/testdata/vector-oracles.json`, all 7 full-card negatives in `internal/cardv4/testdata/negative-oracles.json`, and all 15 static v3 rule cases in `internal/cardv4/testdata/v3-rule-cases.json` MUST execute and pass under both `go test -count=1` and `go test -race -count=1`. |
| `HP-CONF1-004` | `decided` | Illustrative signed-caller JSON vectors in `docs/specs/conformance-v1.json` MUST remain explicitly labeled non-executable specification data until a signed-caller verifier (`SPEC-019`) is independently implemented and qualified. |
| `HP-CONF1-005` | `open` | Cross-implementation (`dual-impl`) qualification and live-platform Linux/macOS runtime qualification remain open until an independent second implementation and target Linux runner execute this corpus. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Oracle Record Schema (`vector-oracles.json` & `negative-oracles.json`)
Each oracle entry is a closed JSON object:
- `id` (string, required): Unique kebab-case vector identifier matching `docs/fixtures/v4/full/coverage.json`.
- `result` (enum, required): `"accept"` (`Admit`) or `"refuse"` (`Refuse`).
- `rule` (string, required when `result == "refuse"`): Exact implementation-owned refusal rule code (e.g., `legacy_source_missing`, `duplicate_key`, `path_symlink_escape`).
- `location` (string, required when `result == "refuse"`): Exact safe JSONPath-style indexed location (`$`, `$.members[0].identity.source_ref`, `$[3][1][4]`), NEVER containing input-controlled keys or values.
- `exit` (integer, required): `0` (`accept`), `1` (contract/rule/pin refusal), or `2` (usage/encoding/parse/bounds/shape refusal).

### V3 Rule Case Schema (`v3-rule-cases.json`)
- `id`: `v3-R<N>-<slug>`
- `citation`: FORMAT v3.1 rule citation
- `positive_patches` (optional): RFC-6902-like patches establishing the valid neighbor control
- `patches`: Minimal mutation triggering the exact FORMAT v3.1 rule `R1`–`R16`
- `rule`, `location`, `exit`: Exact expected refusal triple.

### Verdict Semantics
- `Admit`: Runner executes all selected vectors with exact `(result, rule, location, exit)` match, zero unexpected file writes, and zero data races.
- `Refuse`: Any mismatched rule, mismatched location, mismatched exit code, non-empty refusal stdout, or unintended mutation fails the conformance suite.
- `Close`: Unselected optional external integration lanes (e.g., unset `HALIGWARD_PULSE_V3_INTEGRATION_INPUT`) MUST report explicitly as `SKIP`, NEVER `PASS`.

## 4. Wire / CLI / Config / Registry Contract

### Executing Command Contract
```text
# Isolated private 0700 TMPDIR required outside repository checkout
TMPDIR="$PRIVATE_0700_TMP" go test -p 2 -count=1 ./internal/cardv4 ./cmd/card-v4-validate
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./internal/cardv4 ./cmd/card-v4-validate
TMPDIR="$PRIVATE_0700_TMP" go vet -p 2 ./internal/cardv4 ./cmd/card-v4-validate
```

### Complete 7-Family Vector Coverage Matrix (`coverage.json` + `vector-oracles.json` + `negative-oracles.json`)
| Family | Positive Controls | Exact Refusal Oracles (`id` -> `rule` @ `location`, exit) |
| --- | --- | --- |
| `legacy-conversion` | `source-v3.json`, `converted-v4.json`, `expectations.json` | `legacy-missing-source` (`legacy_source_missing` @ `$.members[0].identity.source_ref`, 1); `legacy-rehashed-wrong-logical-id` (`legacy_source_key_missing` @ `$.members[1].identity.source_ref`, 1); `legacy-changed-endpoint` (`legacy_source_connection_mismatch` @ `$.members[0].identity.source_ref`, 1); `legacy-changed-key` (`legacy_source_key_mismatch` @ `$.members[1].identity.source_ref`, 1); `legacy-duplicate-resolved-mxid` (`duplicate_resolved_identity` @ `$.members[2].identity`, 1); `legacy-old-reader-schema` (`not-a-product-card/v3-document` @ `$.schema`, 2); `legacy-reject-nonpilot-change` (`legacy_source_mismatch` @ `$.members[2].identity.mxid`, 1); `legacy-reject-source-pin` (`source_digest_mismatch` @ `$.members[1].identity.source_ref`, 1) |
| `mixed-cutover` | `pilot-v4.json`, `rollback-v4.json`, `mixed-no-registration` (exit 0) | `mixed-nonpilot-preservation` (`nonpilot_preservation` @ `$.members[2]`, 1); `mixed-partial-output` (`conversion_interrupted` @ `$.members`, 1); `mixed-registration-tripwire-control` (`forbidden_registration_attempt` @ `$`, 1) |
| `service` | `services-v4.json`, `legacy-service-source.json` | `service-native-has-a2a` (`parent_native_a2a_forbidden` @ `$.members[5].a2a`, 1); `service-conversational-profile` (`service_profile_forbidden` @ `$.members[4].profile`, 1); `service-reject-service-owner-selector` (`service_selector_policy_required` @ `$.members[4].a2a.subscriptions`, 1); `service-reject-service-model` (`service_runtime_forbidden` @ `$.members[5].runtime`, 1) |
| `locations` | `converted-v4.json`, `remote-v4.json`, `locations-remote-not-missing-locally` (exit 0) | `locations-absolute` / `locations-home` / `locations-empty` (`relative_path` @ `$.projects[1].location.path`, 1); `locations-root-escape` (`path_root_escape` @ `$.projects[1].location.path`, 1); `locations-symlink-escape` (`path_symlink_escape` @ `$.projects[1].location.path`, 1); `locations-remote-as-local` (`unknown_field` @ `$.projects[2].location[4]`, 1) |
| `carry-over` | `converted-v4.json`, `expectations.json`, `compatibility-expectations.json` | `carry-over-reject-station-loss` & `carry-over-reject-station-change` (`conversion_station_preservation` @ `$.members[1].station`, 1); `carry-over-required-selector-loss` (`conversion_required_selectors_preservation` @ `$.members[1].a2a.subscriptions.required`, 1); `carry-over-profile-lock-change` (`conversion_profile_selection_preservation` @ `$.profiles`, 1); `carry-over-live-state` (`live_state_forbidden` @ `$[3][1][9]`, 1); `carry-over-credentials` (`credential_field_forbidden` @ `$[3][1][4]`, 1); `carry-over-reject-unknown-field` (`unknown_field` @ `$.members[1][15]`, 1) |
| `parser-bounds` | `converted-v4.json`, `bounds-tuple-64-v4.json` | `parser-duplicate-key` (`duplicate_key` @ `$[1]`, 2); `parser-tag` (`explicit_tag` @ `$[1][1]`, 2); `parser-alias` (`yaml_alias` @ `$[1][1]`, 2); `parser-merge` (`yaml_merge` @ `$[4][0][0]`, 2); `parser-multiple-documents` (`multiple_documents` @ `$`, 2); `bounds-bytes-1-over` (`raw_byte_limit` @ `$`, 2); `bounds-projects-1-over` (`projects_limit` @ `$.projects`, 1); `bounds-members-1-over` (`members_limit` @ `$.members`, 1); `bounds-depth-1-over` (`nesting_limit` @ 32-level index, 2); `bounds-hops-1-over` (`superior_hop_limit` @ `$.parent`, 1); `bounds-tuple-65` (`localpart_overflow` @ `$.members[4].identity`, 1) |
| `compatibility` | `compat-id-source-v3.json`, `compat-id-converted-v4.json`, `compat-id-pilot-v4.json`, `compat-repeated-required-*`, `compat-cross-group-*` | `compatibility-missing-logical-pin` (`logical_source_required` @ `$.members[1].logical_source_ref`, 1); `compatibility-wrong-logical-key` (`legacy_source_key_mismatch` @ `$.members[1].logical_source_ref`, 1); `compatibility-self-ownership-loss` (`conversion_selector_ownership_preservation` @ `$.members[1].a2a.subscriptions.self`, 1) |
| `v3-rules` | 6 v3 fixture sources (4 members, 3 projects, 1 profile) | `v3-rule-cases.json`: `R1`, `R2`, `R3`, `R4`, `R5`, `R6`, `R8`, `R9`, `R10`, `R11`, `R12`, `R13`, `R14`, `R15`, `R16` (all exit 1) + `R7` rooted layout checks |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Synthetic Premises Only:** All fixture names, reservations, and manifests in `docs/fixtures/` are synthetic test premises, NEVER real admissions or operational appointments.
- **Instrument Calibration Controls:** Known-violation controls MUST verify that byte-inventory diffs catch a planted extra/modified file, captured-output checks catch a planted leaked value, outside-access spies record inert forbidden inspections, and the static import scanner catches a planted `os/exec` or `net/http` call.
- **Bounded Claims:** Passing `CONF-001` proves bounded Go source/fixture conformance (`maturity: vectors`) on the tested OS/architecture. It MUST NOT claim OS-level sandboxing, syscall tracing, dual implementation, or live operator adoption.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Gate | Command / Package | Required Result |
| --- | --- | --- |
| Full v3/v4 vector & oracle suite | `go test -race -count=1 ./internal/cardv4` | All 37 isolated vectors + 7 negatives + 15 v3 rule cases + rooms/layout/effects pass with 0 races |
| CLI validator & rooted-path escape suite | `go test -race -count=1 ./cmd/card-v4-validate` | Trailing-separator escapes across all 5 `os.Root` methods + second-hop symlink escapes refuse with zero out-of-root reads |
| Static analysis | `go vet ./internal/cardv4 ./cmd/card-v4-validate` | 0 diagnostics |
| Linked tooling | `TOOL-002` (`card-v4-validate`), `TOOL-005` (`go test` runner), `TECH-001` (Go >= 1.25.12), `TECH-002` (`go.yaml.in/yaml/v3`) | Dual-pinned to governing `SPEC-003`/`SPEC-004`/`SPEC-005` and `CONF-001` |
