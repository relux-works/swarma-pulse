# SPEC-005: Read-Only Card Validator, Rooted Layout & Deterministic Diagnostics

<!-- axiloom-spec-sync: key=SPEC-005 type=spec state=accepted rev_no=5 rev_id=rev_6uewqwihdwurfkzkblelgxy4ee -->

> **Key:** `SPEC-005` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_6uewqwihdwurfkzkblelgxy4ee`)
> **Grounded On:** [CONF-001](./CONF-001.md), [SPEC-004](./SPEC-004.md)
> **Supports:** [SPEC-006](./SPEC-006.md), [SPEC-008](./SPEC-008.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative behavior of the read-only product-card validator (`card-v4-validate` CLI and `internal/cardv4` library): deterministic five-stage first-failure diagnostic ordering, rooted filesystem layout verification (`os.Root` with narrow `profiles_root` handle), closed premise file schemas (`--source-manifest` and `--reservations`), read-only comparison APIs (`VerifyConversionPreservation`, `VerifyPilotPreservation`), and static no-effect/no-subprocess admission invariants.

### Scope
- CLI invocation, flags, exit codes (`0`/`1`/`2`), and safe stderr diagnostic format for `card-v4-validate`.
- Exact five-stage deterministic first-failure evaluation ordering across v3 (`SPEC-003`), v4 (`SPEC-004`), and optional rooms (`SPEC-012`).
- Rooted read-only layout verification (`CheckLayout`, `CheckLayoutVersion`) hardened against trailing-separator escapes (CVE-2026-39822) and concurrent component-swap races.
- Pure read-only comparison APIs (`VerifyConversionPreservation`, `VerifyPilotPreservation`).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Version-Control & Source Custody (Out of Scope)** (e.g., Git hosting or artifact store): supplies admitted manifest/source bytes and reservation files; the validator MUST NOT fetch missing sources or allocate reservations.
- **External Supervised Session Host & Runtime Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): enforces live `service_session_forbidden` and session custody; static validation grants no launch permission.
- **External Messaging Transport & Account Registry (Out of Scope)** (e.g., Matrix homeserver or A2A bridge): room existence, alias resolution, and membership are never probed during validation.
- **Explicit Card Conversion & Writing (`SPEC-006`)**: `card-v4-validate` is strictly read-only and MUST NEVER create or modify product artifacts.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-VAL-001` | `decided` | `card-v4-validate` and `internal/cardv4` MUST remain strictly read-only with zero network client, child-process (`os/exec`), write, `unsafe`, or plugin imports in production code; filesystem access in `internal/cardv4` MUST pass solely through the read-only metadata interface `LayoutFS`. |
| `HP-VAL-002` | `decided` | Validation MUST report the FIRST failure in the exact five-stage deterministic evaluation order defined in Section 3; callers MUST NOT treat first-failure output as an exhaustive defect list. |
| `HP-VAL-003` | `decided` | Every refusal MUST exit `1` (contract/rule/layout refusal) or `2` (usage, encoding, YAML parse, limit, or collection-shape failure), write empty stdout, and write exactly one safe line `RULE <rule>: <safe_location>\n` to stderr containing zero input values, zero input-controlled mapping keys, zero raw paths, and zero parser exceptions or backtraces. |
| `HP-VAL-004` | `decided` | Optional layout verification (`--check-layout`) MUST require BOTH `--root <ABS_DIR>` and `--card-directory <REL_DIR>`, MUST execute ONLY after static validation succeeds, and MUST open the admitted root via Go's native `os.Root` (`Go >= 1.25.12` or `>= 1.26.5` fixing CVE-2026-39822). |
| `HP-VAL-005` | `decided` | During layout verification, `CheckLayout` MUST acquire a narrow rooted directory handle pinned to `profiles_root` BEFORE inspecting profile descendants so ancestor renames cannot redirect reads outside `profiles_root`; nested component-swap escapes MUST refuse atomically with zero outside destination reads. |
| `HP-VAL-006` | `decided` | `--source-manifest` MUST open source files relative to the manifest's directory via `os.OpenRoot`, verify exact lowercase 64-hex SHA-256 against the read bytes, and pass raw source bytes (NEVER a precomputed identity map) to the library. |
| `HP-VAL-007` | `decided` | `VerifyConversionPreservation` and `VerifyPilotPreservation` MUST compare supplied snapshots read-only without emitting a converted card or performing restoration; unsupported source extensions, dropped/edited `station`, changed profile locks, altered `required`/`self` selector multiplicity/ownership, or non-pilot edits MUST refuse. |
| `HP-VAL-008` | `open` | Native Linux qualification of `os.Root` trailing-separator and symlink-hop controls remains an explicit platform qualification item alongside verified macOS arm64 execution. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Deterministic 5-Stage First-Failure Evaluation Order
Validation MUST execute stages `1` through `5` strictly in order, stopping at the first error:

1. **Stage 1 — Raw Bytes, Encoding & YAML AST Restrictions (exit `2`):**
   - Raw byte budget (`<= 1 MiB`), valid UTF-8, single YAML document, mapping root, no additional documents.
   - **V4/V5 node walk (input order):** for each node, check explicit tag (`explicit_tag`), anchor/alias (`yaml_alias`), merge (`yaml_merge`), container depth (`<= 32`, `nesting_limit`), total node budget (`<= 1,000,000`, `node_limit`); for each mapping key, apply same checks + string-key shape (`non_string_key`) + duplicate key (`duplicate_key`), then recurse immediately into value subtree; sequence children run in declared order.
   - **V3 node walk:** expand merge (`<<`) inputs in a mapping prepass before explicit entries (preserving v3 merge precedence) with cycle/depth/node limits.
2. **Stage 2 — Discriminator, Privacy & Collection Bounds:**
   - Schema discriminator (`product-card/v4`, `product-card/v3`, etc.).
   - Forbidden credential fields (`credential_field_forbidden`), secret-shaped values (`secret_value_forbidden`), and live-state fields (`live_state_forbidden`) in **sorted mapping-key order**.
   - Collection bounds (`projects_limit` `<= 1,000`, `members_limit` `<= 10,000`).
3. **Stage 3 — Closed Object Shapes & Branch Fields:**
   - Unknown fields in **sorted-key order** (`unknown_field`), then required fields, then optional fields in **sorted-key order**; named maps iterate in sorted key order; arrays iterate in declared order.
   - **Service-branch precedence:** before generic object traversal on a service member, reject `profile` (`service_profile_forbidden`), `staffing` (`service_staffing_forbidden`), `independent_of_producer` (`service_independent_of_producer_forbidden`), `chat_admission` (`service_chat_admission_forbidden`) in that exact order; inside service `runtime`, reject `model` then `effort` (`service_runtime_forbidden`) before generic runtime checks.
   - Profile source exclusivity (`profile_source`) and SemVer version satisfaction (`profile_version_incompatible`) run immediately after that profile's generic fields.
   - Branch discriminators (`role`, `identity.scheme`, `location.kind`) select a branch before traversing branch fields; fields from opposite branches are never merged.
4. **Stage 4 — Cross-References, Graph & Premise Verification:**
   - Member ID uniqueness, then project ID uniqueness; `default_binding`; sorted binding/connection consistency; `topology.connection`; keeper role; `host_project` anchor (`local`, `path == "."`); `external_members` uniqueness & non-self product.
   - Members in **document order**: binding & v3 prefix; profile/project references; v4 scope/host/logical pin (`logical_source_ref`); reporting line; reviewer/staffing; `result_route`/service constraints; `a2a` constraints; identity (`legacy-exact` source re-derivation or `domain-star-v1` tuple + reservation + 64-byte localpart + duplicate resolved MXID). Source checks execute at the referencing member.
   - Keeper count (`== 1`), sorted local parent-graph cycle & 64-hop checks (`reporting_cycle`, `superior_hop_limit`), project-manager consistency in project order, and optional paired rooms (`room_declaration`).
5. **Stage 5 — Optional Local Rooted Layout (`--check-layout`):**
   - Executed ONLY after Stage 4 succeeds. Checks existence and in-root containment of local `projects[].location.path`, local `task_system.path`, and local `profiles` under narrow `profiles_root` handle. Skips `remote` projects/task locators. Checks `clone`/`git_dir` lexical/containment bounds without requiring those checkouts to exist. Maps v3 layout failures to `R7`.

### Verdict Semantics
- `Admit`: Exit `0`, stdout `"valid\n"`, stderr empty.
- `Refuse`: Exit `1` (Stages 2–5 semantic/layout/premise rules) or Exit `2` (CLI usage, unreadable input/manifest, Stage 1 parse/shape/encoding/limit errors); stdout empty; stderr `RULE <rule>: <location>\n`.
- `Close`: Remote project locations and remote task locators are skipped without error; local snapshot validation without `--source-manifest`/`--reservations` (when invoked via Pulse query `SPEC-008`/`SPEC-015`) explicitly marks external attestations/reservations unverified.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax & Flags
```text
card-v4-validate [flags] <CARD_FILE>
```
| Flag | Type | Requirement / Semantics |
| --- | --- | --- |
| `--version` | int (`3` or `4`, default `4`) | Selects v3.1 (`SPEC-003`) or v4 (`SPEC-004`) validation mode. Any other value refuses `usage` (exit `2`). |
| `--source-manifest` | path | Optional JSON file supplying immutable legacy source pins: `{"source_pins": [{"file": "<rel>", "revision": "<rev>", "sha256": "<64hex>"}]}`. Exact case-sensitive keys; unknown keys refuse `source_manifest_invalid` (exit `2`). Each `file` is opened via `os.OpenRoot(filepath.Dir(manifest))` without trimming trailing separators. |
| `--reservations` | path | Optional JSON file supplying `{"reviewed_reservation_premises": [{"holder": "<prod/member>", "domain": "<dns>", "product": "<slug>", "primary_role": "<role>", "star": "<slug>"}]}`. Exact case-sensitive keys; unknown keys or empty strings refuse `reservations_invalid` (exit `2`). Other top-level fixture observation keys are ignored. |
| `--check-layout` | bool | Enables Stage 5 local layout verification. Requires both `--root` and `--card-directory` (else `layout_root_required`, exit `2`). |
| `--root` | abs/admitted path | Physical root opened with `os.OpenRoot` for Stage 5 layout checks. |
| `--card-directory` | relative path | Card directory relative to `--root`. |

### CLI & Layout Refusal Codes
- Usage / I/O (exit `2`): `usage`, `input_unreadable`, `source_manifest_unreadable`, `source_manifest_invalid`, `source_path_escape`, `source_unreadable`, `source_invalid`, `source_digest_mismatch`, `reservations_invalid`, `layout_root_required`, `layout_root_unreadable`, `internal_error`.
- Layout (exit `1`, or `R7` in `--version 3`): `path_root_escape`, `path_symlink_escape`, `path_symlink_cycle`, `path_symlink_unreadable`, `layout_missing`, `layout_type`, `layout_unreadable`.
- Preservation comparison (exit `1`): `conversion_product_preservation`, `conversion_connection_preservation`, `conversion_binding_preservation`, `conversion_external_preservation`, `conversion_project_preservation`, `conversion_member_preservation`, `conversion_identity_preservation`, `conversion_path_preservation`, `conversion_profile_selection_preservation`, `conversion_selector_ownership_preservation`, `conversion_required_selectors_preservation`, `conversion_source_pin_preservation`, `conversion_station_preservation`, `conversion_extension_unsupported`, `conversion_external_mapping_required`, `conversion_host_project`, `conversion_location_disposition_required`, `nonpilot_preservation`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **CVE-2026-39822 Root Containment:** `go.mod` MUST pin Go `>= 1.25.12` (or `>= 1.26.5` on the 1.26 branch). Production manifest loading passes `file` to `Root.Open` without trimming trailing path separators, and the CLI uses `File.Stat` (not `Root.Stat`). Adversarial tests MUST verify trailing-separator escapes and two-hop symlinks across all five `os.Root` read/metadata methods.
- **TOCTOU / Component-Swap Narrowing:** `CheckLayout` pins an `os.Root` handle directly to `profiles_root` so an ancestor rename outside `profiles_root` cannot redirect profile traversal to an outside inode.
- **Static Capability Admission:** Repository tests statically parse Go AST imports of production packages to reject `os/exec`, `net/http`, `net`, `syscall` writes, `unsafe`, `plugin`, and unadmitted dependencies. This is a source admission check, NOT an OS sandbox.
- **Zero Value Leakage:** Diagnostics MUST NEVER print input-controlled map keys (such as unknown field names or credential keys); indexed locations (`$[3][1][4]`, `$.projects[2].location[4]`) are used instead.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Test Files | Verification Gate |
| --- | --- | --- | --- |
| Deterministic 5-stage validation (`HP-VAL-002`, `HP-VAL-003`) | `CONF-001` | `internal/cardv4/validate_test.go`, `vectors_test.go`, `review_regressions_test.go`, `cmd/card-v4-validate/main_test.go` | Exact rule/location/exit triples + empty stdout |
| Narrow `os.Root` & CVE-2026-39822 trailing-separator controls (`HP-VAL-004`, `HP-VAL-005`) | `CONF-001` | `cmd/card-v4-validate/root_methods_test.go`, `cmd/card-v4-validate/root_paths_test.go` | 5 `os.Root` methods tested against trailing-separator escapes, second-hop symlinks, and component swaps with zero outside reads |
| Premise manifest & reservations (`HP-VAL-006`) | `CONF-001` | `internal/cardv4/metadata_test.go`, `cmd/card-v4-validate/main_test.go` | Case-sensitive closed key checks + manifest-root escape refusal |
| Preservation APIs & static import scan (`HP-VAL-001`, `HP-VAL-007`) | `CONF-001`, `CONF-005` | `internal/cardv4/effects_test.go`, `contracts_test.go`, `conversion_test.go` | Planted forbidden import control fails; real production code passes `-race` + `go vet` |
