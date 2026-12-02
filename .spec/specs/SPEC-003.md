# SPEC-003: Product-Card v3.1 Source Reader & Explicit Compatibility

<!-- axiloom-spec-sync: key=SPEC-003 type=spec state=accepted rev_no=5 rev_id=rev_m2usfigmjqdy77aemmppgmzjj4 -->

> **Key:** `SPEC-003` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_m2usfigmjqdy77aemmppgmzjj4`)
> **Grounded On:** [SPEC-002](./SPEC-002.md)
> **Supports:** [CONF-001](./CONF-001.md), [SPEC-004](./SPEC-004.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative `product-card/v3` (FORMAT v3.1) source reader contract and its explicit compatibility boundary with `product-card/v4` (`SPEC-004`) and `product-card/v5` (`SPEC-015`). It enables an independent Go (or other language) implementation to parse, expand, validate, and derive legacy messaging identities from `product-card/v3` documents without invoking any external validator binary.

### Scope
- Exact YAML/JSON decoding rules for `product-card/v3`, including bounded YAML anchor/alias expansion and merge-key (`<<`) prepass precedence.
- Carry-over structural inventory of root, product, connections, bindings (with `identity_prefix`), profiles, projects, members, optional `station`, optional `pulse` extension (`SPEC-009`), and optional paired `rooms` (`SPEC-012`).
- Exact mapping of validation refusals onto FORMAT v3.1 rule identifiers `R1`–`R16` plus `room_declaration` and exit code `2` parse/shape failures.
- Explicit rejection of `product-card/v4`, `product-card/v5`, and `company-card/v1` when v3 mode (`--version 3`) is selected.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Messaging Transport & Account Registry (Out of Scope)** (e.g., Matrix homeserver or A2A messaging bridge): owns account existence, legacy registration, room resolution, and membership. Validating a v3 card MUST NOT probe accounts or authorize legacy registration.
- **External Legacy Validators or Subprocesses (Out of Scope)** (e.g., historical Ruby validators): a conforming v3.1 reader MUST be self-contained and MUST NOT spawn child processes or delegate validation to an external interpreter.
- **External Session Host & Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns profile installation and runtime execution.
- **External Conversion & Publication (`SPEC-006`)**: reading a v3 card MUST be strictly read-only and MUST NOT rewrite or upgrade the card in place.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-V3-001` | `decided` | A v3 reader MUST require exact root discriminator `schema: "product-card/v3"`; any other discriminator (including `product-card/v4`, `product-card/v5`, or `company-card/v1`) MUST refuse with `not-a-product-card/v3-document` at `$.schema` (exit `2`). |
| `HP-V3-002` | `decided` | Unlike v4/v5, a v3 reader MUST expand YAML anchors/aliases and YAML merge keys (`<<`) in a mapping prepass BEFORE explicit mapping entries, preserving legacy merge precedence (explicit keys override merged keys) while enforcing strict cycle, node-count (`1,000,000`), and container-depth (`32`) bounds. |
| `HP-V3-003` | `decided` | A v3 reader MUST preserve legacy non-portable UTF-8 logical member IDs verbatim (e.g., `beacon=orch`) without trimming, case folding, or normalization, while rejecting member IDs that embed a host/binding `identity_prefix` (`R9`). |
| `HP-V3-004` | `decided` | For a chat-enabled v3 member, the legacy Matrix localpart MUST be derived deterministically as `effective_binding.identity_prefix + member.id` and the full MXID as `@<localpart>:<connection.server_name>`, where `effective_binding` is `member.binding` if declared or `product.default_binding` otherwise. |
| `HP-V3-005` | `decided` | Permitted legacy extension keys on v3 objects MUST NOT cause unknown-field refusals in standalone v3 mode, EXCEPT for closed opt-in sub-contracts (`product.rooms`, `projects[].rooms` per `SPEC-012`; `members[].pulse` when validated under `SPEC-009`), and EXCEPT for forbidden credential/secret/live-state fields (`R6`, `R8`), which MUST refuse everywhere. |
| `HP-V3-006` | `decided` | All v3 validation refusals MUST map deterministically to FORMAT v3.1 rule IDs `R1`–`R16`, `room_declaration` (for `SPEC-012`), or exit-2 encoding/parse/shape failures, emitting zero raw input values, zero input-controlled mapping keys, and empty stdout. |
| `HP-V3-007` | `decided` | Optional `members[].station` (reference to a native task-board station) MUST be preserved when present and valid when absent; it MUST NOT be treated as live assignment state. |
| `HP-V3-008` | `open` | Automatic in-place v3-to-v4 or v3-to-v5 upgrade on read is permanently forbidden; any migration MUST invoke an explicit conversion or reviewed authoring workflow (`SPEC-006`, `SPEC-016`). |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Evaluation Pipeline
1. **Input & Bounds Admission:** Verify raw UTF-8 encoding and byte budget (`<= 1 MiB` / `1,048,576` bytes). Parse single YAML document; reject multiple documents and non-string mapping keys (exit `2`).
2. **Bounded Alias & Merge Prepass:** Resolve YAML anchors/aliases and `<<` merges into a materialized mapping tree before explicit-entry override; refuse alias cycles, nesting depth `> 32`, or expanded node count `> 1,000,000` (exit `2`).
3. **Discriminator & Privacy Gate:** Verify `schema == "product-card/v3"` (else `not-a-product-card/v3-document`, exit `2`). Scan the entire tree in sorted-key order for forbidden credential fields (`R6`), forbidden secret values (`R6`), and forbidden live-state fields (`R8`).
4. **Structural & Relational Validation:** Check collection bounds (`<= 1,000` projects, `<= 10,000` members, `<= 64` reporting hops), required fields (`R13`), enum values (`R11`), relative paths (`R1`), profile/binding/connection/topology/project references (`R2`, `R12`, `R15`), member ID uniqueness & no host prefix (`R3`, `R9`), reviewer independence (`R4`), parent acyclicity & reporting lines (`R5`), full human MXID selectors (`R10`), result routes (`R14`), profile version compatibility (`R16`), and optional paired room declarations (`room_declaration`).
5. **Optional Layout Check (`--check-layout`):** Only after static admission, inspect local paths under admitted `os.Root`; layout failures map to FORMAT v3.1 `R7`.

### Verdict Semantics
- `Admit` (exit `0`): Complete v3 graph satisfies all v3.1 constraints (and optional layout when requested).
- `Refuse` (exit `1` for `R1`–`R16`/`room_declaration`; exit `2` for usage, encoding, YAML parse, alias/depth/byte limit, wrong discriminator, or malformed collection shape): stdout empty; single safe `RULE <rule>: <location>\n` line on stderr.
- `Close`: External parents declared in `external_members` and uninspected remote/unselected extensions remain opaque boundaries without local resolution.

## 4. Wire / CLI / Config / Registry Contract

### CLI Invocation
```text
card-v4-validate --version 3 [--check-layout --root <ABS_ROOT> --card-directory <REL_DIR>] <CARD_PATH>
```

### V3.1 Carry-Over Object Structure
| Object | Key Fields | V3.1 Specifics |
| --- | --- | --- |
| Root | `schema`, `product`, `external_members`, `connections`, `bindings`, `profiles_root`, `profiles`, `projects`, `members` | `schema` MUST equal `"product-card/v3"`. Legacy extra keys allowed in v3 read mode (refused during explicit v4 conversion unless supported). |
| `product` | `id`, `description`, `privacy`, `keeper`, `default_binding`, `topology`, optional `rooms` | No `host_project` required in v3; keeper MAY omit `project`. |
| `connections.<k>` | `homeserver` (HTTPS origin), `server_name` (canonical DNS domain) | Public routing metadata only; zero credentials. |
| `bindings.<k>` | `operator`, `host`, `connection`, `identity_prefix` | `identity_prefix` concatenated verbatim before `member.id` to derive legacy Matrix localpart. |
| `profiles.<k>` | `requirement` (`context`, `compatible`), `selected` (`version`, `source_rev`, `lock_sha256`), and exclusive `path` or `registry` (`repo`, `directory`) | `selected.version` MUST satisfy `requirement.compatible` (`R16`). |
| `projects[]` | `id`, `description`, `repo`, `path` (local card-relative), `desired_state`, `orchestrator`, optional `orchestrator_mode`/`orchestrator_ref`, `task_system`, `channels`, optional `rooms` | V3 uses scalar `path` instead of v4 discriminated `location`. |
| `members[]` | `id`, `role`, optional `project` (keeper may omit), `parent`, `profile`, `runtime` (`kind`, `model`, optional `effort`), `lifecycle`, `desired_state`, `context_mode`, optional `binding`, `capabilities`, `clone`, `git_dir`, `station`, `staffing`, `independent_of_producer`, `result_route`, `chat_admission`, `a2a`, `pulse` | `binding` defaults to `product.default_binding` when omitted. |

### Complete FORMAT v3.1 Refusal Rule Mapping (`R1`–`R16`)
| Rule | Exit | Invariant Enforced |
| --- | --- | --- |
| `R1` | `1` | All filesystem paths MUST be nonempty relative paths (no leading `/` or `~`, no control chars). |
| `R2` | `1` | Member and staffing `profile` references MUST resolve to a declared key in `profiles`. |
| `R3` | `1` | Member IDs and project IDs MUST be unique; duplicate IDs refuse. |
| `R4` | `1` | Reviewers and reviewer slots MUST set `context_mode: fresh` and `independent_of_producer: true`. |
| `R5` | `1` | Parent references MUST resolve locally or to `external_members`, form an acyclic graph (`<= 64` hops), and satisfy keeper/orchestrator/member reporting lines. |
| `R6` | `1` | Credential fields (`credential`, `token`, `password`, `secret`, `api_key`, etc.) and secret-shaped values are strictly forbidden everywhere. |
| `R7` | `1` | Optional rooted layout check (`--check-layout`): local projects, task entries, and profiles MUST exist inside the admitted root without symlink or lexical escape. |
| `R8` | `1` | Live runtime state fields (`pid`, `status`, `session_id`, `liveness`, `current_task`, etc.) are strictly forbidden everywhere. |
| `R9` | `1` | Logical member IDs MUST NOT carry a host/binding `identity_prefix` (e.g., `station_...` when `identity_prefix: "station_"`). |
| `R10` | `1` | Human Matrix selectors (`from_mxid`) MUST be full qualified MXIDs (`@localpart:server`), never short names; Spaces MUST NOT appear in selectors. |
| `R11` | `1` | Enum fields (`lifecycle`, `desired_state`, `context_mode`, `role`, `runtime.kind`, `channels.mode`, `task_system.kind`, selector `kinds`) MUST match closed allowed values. |
| `R12` | `1` | Explicit `member.binding`, `product.default_binding`, and `binding.connection` MUST resolve to declared map entries. |
| `R13` | `1` | Required fields across root, product, connections, bindings, profiles (`selected.lock_sha256`, `source_rev`, `version`, etc.), projects, and members MUST be present and nonempty. |
| `R14` | `1` | Non-manager conversational members MUST declare valid `result_route` (`a2a` or `parent-native`) consistent with `a2a` / `chat_admission`. |
| `R15` | `1` | `product.topology.connection` and `a2a.connection` MUST resolve and match the member's effective binding connection. |
| `R16` | `1` | Each profile's `selected.version` MUST satisfy its `requirement.compatible` SemVer comparator range. |
| `room_declaration` | `1` | Optional `product.rooms` / `projects[].rooms` completeness, role uniqueness, routing server match, and cross-scope room ID uniqueness (`SPEC-012`). |
| `not-a-product-card/v3-document` | `2` | Root `schema` is not `"product-card/v3"`. |

## 5. Honest Threat Model, Security & Access Control Invariants

- **YAML Bomb / Billion Laughs Defense:** Because v3.1 admits YAML anchors, aliases, and merge keys, readers MUST enforce strict raw byte (`1 MiB`), nesting depth (`32`), alias-cycle, and total expanded node (`1,000,000`) budgets BEFORE materializing Go structs or running semantic checks.
- **No Raw Input Reflection:** Legacy logical keys may contain non-portable characters; diagnostics MUST use indexed locations (e.g., `$[3][3][2]`, `$.members[3].id`) and MUST NEVER print raw key names or field values.
- **Zero Side Effects:** Reading a v3 card MUST NOT open network sockets, spawn subprocesses, write files, or probe local checkouts unless `--check-layout` is explicitly passed with an admitted `--root`.
- **Optional External Integration Input Boundary:** The optional operator integration test (`HALIGWARD_PULSE_V3_INTEGRATION_INPUT`, fallback `CARD_V3_INTEGRATION_INPUT`) reads a caller-supplied path read-only without persisting its contents in the repository and reports skipped when unset.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Fixtures / Tests | Expected Outcome |
| --- | --- | --- | --- |
| `HP-V3-001` (v3 discriminator & v4 refusal) | `CONF-001` | `legacy-old-reader-schema` in `internal/cardv4/testdata/vector-oracles.json` | Refuse `not-a-product-card/v3-document` at `$.schema` (exit `2`) |
| `HP-V3-002` (bounded alias & merge expansion) | `CONF-001` | `internal/cardv4/v3_test.go`, `docs/fixtures/v4/full/source-v3.json` | Valid aliases/merges expand; cycles/excess depth refuse (exit `2`) |
| `HP-V3-003`, `HP-V3-004` (legacy IDs & prefix derivation) | `CONF-001` | `compat-id-source-v3.json`, `v3-R9-prefix` | Exact non-portable keys preserved; embedded prefix refuses `R9` |
| `HP-V3-006` (R1–R16 rule oracles) | `CONF-001` | `internal/cardv4/testdata/v3-rule-cases.json` (15 static cases) + `cmd/card-v4-validate/root_paths_test.go` (`R7`) | Exact `(rule, location, exit)` triples matched; empty stdout on refusal |
| `HP-V3-005` (closed optional rooms in v3) | `CONF-001` | `internal/cardv4/rooms_test.go` | Complete set accepted; partial/mismatched refuses `room_declaration` |
| Race & static safety gate | `CONF-001`, `CONF-005` | `go test -race -count=1 ./internal/cardv4 ./cmd/card-v4-validate` + `go vet ./...` | 0 data races, 0 forbidden imports/process APIs |
