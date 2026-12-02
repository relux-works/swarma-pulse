# SPEC-004: Closed product-card/v4 Format & Admission Premises

<!-- axiloom-spec-sync: key=SPEC-004 type=spec state=accepted rev_no=5 rev_id=rev_qo7oupeecjrxuxp2ohcq3a57ju -->

> **Key:** `SPEC-004` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_qo7oupeecjrxuxp2ohcq3a57ju`)
> **Grounded On:** [SPEC-003](./SPEC-003.md)
> **Supports:** [CONF-001](./CONF-001.md), [SPEC-005](./SPEC-005.md), [SPEC-012](./SPEC-012.md), [SPEC-014](./SPEC-014.md), [SPEC-015](./SPEC-015.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the complete, closed `product-card/v4` document format, primitive type grammars, resource bounds, relational and role-branch invariants, lossless logical-id compatibility (`logical_source_ref`), mixed legacy/new identity resolution (`legacy-exact` and `domain-star-v1`), and admission premises. An independent engineer can implement a complete `product-card/v4` parser and semantic validator strictly from this specification without reading the reference implementation.

### Scope
- Strict UTF-8 YAML/JSON encoding subset (rejecting tags, anchors, aliases, merge keys, duplicate keys, nulls, and multi-document streams).
- Exhaustive closed field tables for all 24 `product-card/v4` object types.
- Exact primitive grammars, numeric bounds, cross-reference rules, service-member isolation, and subscription ownership semantics.
- Admission premise contracts (`LegacySource` manifest bytes and `domain-star-v1` star reservation premises).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Messaging Transport & Account Provisioning (Out of Scope)** (e.g., Matrix homeserver or A2A messaging bridge): owns account creation, MXID allocation, room JOINs, power levels, and message routing. A valid `product-card/v4` authorizes ZERO registrations or room operations.
- **External Supervised Session Host & Runtime Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns session startup, profile installation, and enforcement of runtime `service_session_forbidden`.
- **External Reservation & Source Custody Store (Out of Scope)** (e.g., VCS host or atomic namespace allocator): supplies independently admitted `LegacySource` bytes and `reviewed_reservation_premises`; `product-card/v4` readers MUST NOT fetch missing sources or allocate reservations.
- **External Key Custody & Secret Store (Out of Scope)** (e.g., hardware KMS or OS Keychain): credentials and private handles are strictly forbidden inside `product-card/v4`.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-V4-001` | `decided` | Input MUST be exactly one UTF-8 YAML mapping (JSON is an admitted subset). Duplicate mapping keys at any depth, non-string mapping keys, explicit YAML tags, anchors/aliases, merge keys (`<<`), null values, and additional YAML documents MUST refuse (exit `2`). |
| `HP-V4-002` | `decided` | Every object in `product-card/v4` is strictly closed: only the required and optional keys listed in Section 4 are legal. There is NO permissive extension object; no coercion, whitespace trimming, case folding, normalization, or truncation is permitted. |
| `HP-V4-003` | `decided` | Input MUST NOT exceed `1 MiB` raw bytes, `1,000` projects, `10,000` members, `32` container nesting levels (root = level `1`), `1,000,000` parsed nodes, `64` traversed superior reporting hops, or `64` ASCII bytes for any new-scheme Matrix localpart. |
| `HP-V4-004` | `decided` | Every member MUST select strictly ONE branch by `role`: `role == "service"` selects Service Member additions (`runtime.kind == "none"`, `context_mode == "none"`, `service_contract_ref`, `result_route`); any other role selects Conversational Member additions (`profile`, conversational `runtime`). Keys from the opposite branch MUST refuse. |
| `HP-V4-005` | `decided` | A logical member ID MUST be either a portable ID (`[a-z0-9][a-z0-9._-]{0,127}`) OR a lossless legacy UTF-8 string attested by `logical_source_ref` pinning an immutable valid `v3-card` or `service-descriptor`. If `logical_source_ref` is present on a portable ID, it MUST still be validated and MUST agree with `identity.source_ref` when both exist. |
| `HP-V4-006` | `decided` | Chat-admitted members MUST carry either `{scheme: "legacy-exact", mxid, source_ref}` (independently re-derived from supplied pinned source bytes; forbidden for non-chat members) or `{scheme: "domain-star-v1", star}` (validated against exact tuple equation and supplied `reviewed_reservation_premises`). Resolved full MXIDs MUST be unique across the card. |
| `HP-V4-007` | `decided` | Project `location.kind` MUST be `local` (`path` card-relative; `task_system.path` project-relative) or `remote` (`operator`, `execution_host`, `project_locator`, optional `checkout_path`; `task_system.locator` opaque). `product.host_project` MUST be a `local` project with `location.path == "."`. |
| `HP-V4-008` | `decided` | `a2a.subscriptions.required` and `a2a.subscriptions.self` MUST preserve declared list order and multiplicity; Spaces (including `product.topology.space` and `a2a.spaces[]`) MUST NOT appear in any selector. For `role == "service"` with `result_route == "a2a"`, both lists MUST be empty unless `selector_policy_ref` is declared. |
| `HP-V4-009` | `decided` | Credential fields, secret-shaped values, and live runtime state fields are strictly forbidden anywhere in the document (`credential_field_forbidden`, `secret_value_forbidden`, `live_state_forbidden`). |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Branch Discrimination Model
- **Member branch (`role`):**
  - `role == "service"` -> Common Member + Service Member additions + Service Runtime (`kind: "none"`).
    - `result_route == "a2a"` -> `a2a` (`ServiceA2a` with `result_destination`) REQUIRED; `native_result_ref` FORBIDDEN; `chat_admission` FORBIDDEN (governed by `service_contract_ref`); nonempty `required`/`self` selectors require `selector_policy_ref`.
    - `result_route == "parent-native"` -> `native_result_ref` REQUIRED; `a2a` and `selector_policy_ref` FORBIDDEN; `identity.scheme` MUST be `domain-star-v1`.
  - `role in {keeper, orchestrator}` -> Common Member + Conversational additions + Conversational Runtime; `a2a` REQUIRED; `result_route` and `chat_admission` FORBIDDEN/omitted as manager defaults; `staffing` OPTIONAL.
  - `role in {developer, tester, architect, reviewer, researcher}` -> Common Member + Conversational additions + Conversational Runtime; `staffing` FORBIDDEN; `result_route` REQUIRED (`"parent-native"` forbids `a2a`/`chat_admission`; `"a2a"` requires BOTH `a2a` and `chat_admission`).
- **Identity branch (`identity.scheme`):** `legacy-exact` vs. `domain-star-v1` (mutually exclusive keys).
- **Location branch (`location.kind`):** `local` vs. `remote` (selects `Local TaskSystem` vs. `Remote TaskSystem`).
- **Profile source:** Exclusively `path` (resolved under `profiles_root`) OR `registry` (`repo` + `directory`).

### Structural Graph Invariants
- Exactly one local member has `role == "keeper"`, `scope == "product"`, `project == product.host_project`, and `parent` equal to an `External` object declared verbatim in `external_members` (with `external.product != product.id`).
- Every `orchestrator` has `scope == "project"` and `parent == product.keeper`.
- Every other role has `scope == "member"` and `parent == project.orchestrator` of its declared `project`.
- In `orchestrator_mode == "member"` (or omitted), `project.orchestrator` MUST name an `orchestrator` member of that project; in `orchestrator_mode == "keeper"`, `project.orchestrator` MUST equal `product.keeper`, `orchestrator_ref` is REQUIRED, and any separate `orchestrator` member on that project MUST have `desired_state in {parked, retired}`.
- `binding.identity_domain == connections[binding.connection].server_name`; if `a2a` is present, `a2a.connection == binding.connection`.
- Every selector room, `parent_route`, `result_destination`, and `a2a.spaces[]` entry MUST appear in `a2a.rooms[]`; `a2a.rooms[0]` is the member's own team room.
- `reviewer` members and `reviewer` staffing slots MUST set `context_mode == "fresh"` and `independent_of_producer == true`.

## 4. Wire / CLI / Config / Registry Contract

### Primitive Type Vocabulary
| Type | Exact Grammar / Constraint |
| --- | --- |
| `text` | Nonempty UTF-8 string with NO NUL or ASCII control characters (`0x00`–`0x1F`, `0x7F`). |
| `id` (portable) | `^[a-z0-9][a-z0-9._-]{0,127}$` |
| `logical-id` | Portable `id` OR exact nonempty UTF-8 string attested by valid `logical_source_ref` (exception to control-char ban; never echoed in diagnostics). |
| `slug` | `^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`, length `1`–`40` ASCII bytes (product, project, star). |
| `revision` | `^[A-Za-z0-9._:/-]{1,200}$` (nonsecret immutable locator revision). |
| `sha256` | `^[0-9a-f]{64}$` (exact 64 lowercase hex characters). |
| `ref` | Nonempty opaque nonsecret `text` reference; zero embedded credentials. |
| `path` | Nonempty relative filesystem string; NO leading `/` or `~`, NO NUL/control characters. |
| `DNS domain` | Lowercase ASCII DNS name, `>= 2` labels, each `1`–`63` bytes (`[a-z0-9]` edges, internal `-` allowed), total `<= 253` bytes, no trailing dot or port. |
| `HTTPS origin` | `https://<host>[:<port>][/]`; NO userinfo, NO query, NO fragment, NO non-slash path. |
| `Repository` | `<host>/<owner>/<name>` with nonempty components; NO scheme, whitespace, userinfo, query, fragment, token, or password. |
| `Room` | `#[a-z0-9][a-z0-9._-]{0,63}(:<DNS>)?` OR `![A-Za-z0-9_.~-]{8,255}(:<DNS>)?`. |
| `Full MXID` | `@[a-z0-9._=/-]{1,255}:<DNS>` (canonical server domain). |
| `SemVer range` | 1 or 2 space-separated comparators from `{=, >, >=, <, <=}` against `MAJOR.MINOR.PATCH` arbitrary-precision nonnegative integers; `selected.version` MUST satisfy all listed comparators. |
| `State` | Closed enum: `active`, `parked`, `retired`. |
| `Role` | Closed enum: `keeper`, `orchestrator`, `developer`, `tester`, `architect`, `reviewer`, `researcher`, `service`. |
| `Scope` | Closed enum: `product` (keeper), `project` (orchestrator), `member` (all others). |
| `Kind` | Closed enum: `proposal`, `question`, `answer`, `decision`, `ack`, `notice`, `offer`, `request`, `accept`, `decline`, `handover`, `subscribe`, `unsubscribe`, `owner-needed`, `system`. `subtypes` legal ONLY when `kinds` contains `system`. |

### Exhaustive Closed Object Field Tables (24 Objects)
| Object | Required Keys & Types | Optional Keys & Types |
| --- | --- | --- |
| `Card` | `schema`: `"product-card/v4"`; `product`: Product; `external_members`: list External; `connections`: nonempty map Connection; `bindings`: nonempty map Binding; `profiles_root`: path; `profiles`: nonempty map Profile; `projects`: nonempty list Project; `members`: nonempty list Member | none |
| `Product` | `id`: slug; `description`: text; `privacy`: text; `keeper`: logical-id; `default_binding`: binding key; `host_project`: project id; `topology`: Topology | `rooms`: nonempty list RoomDeclaration (`SPEC-012`) |
| `RoomDeclaration` | `role`: `space`/`lobby`/`escalations` (Product) or `project_room` (Project); `server_name`: DNS | `alias`: full `#local:server`; `room_id`: Room ID (at least one of `alias`/`room_id` REQUIRED) |
| `External` | `product`: slug; `member`: logical-id | none |
| `Connection` | `homeserver`: HTTPS origin; `server_name`: DNS | none |
| `Binding` | `operator`: text; `host`: text; `connection`: connection key; `identity_domain`: DNS | none |
| `Profile` | `requirement`: Requirement; `selected`: Selection; exclusively `path`: path OR `registry`: Registry | none |
| `Registry` | `repo`: Repository; `directory`: path | none |
| `Requirement` | `context`: text; `compatible`: SemVer range | none |
| `Selection` | `version`: `MAJOR.MINOR.PATCH`; `source_rev`: `^[0-9a-f]{7,40}$`; `lock_sha256`: sha256 | none |
| `Topology` | `connection`: connection key; `space`: Room; `lobby`: Room; `escalations`: Room | `grouped_rooms`: list Room; `upward_escalations`: Room |
| `Project` | `id`: slug; `description`: text; `repo`: Repository or `"local"`; `location`: Location; `desired_state`: State; `orchestrator`: logical-id; `task_system`: TaskSystem; `channels`: Channels | `desired_state_ref`: ref; `orchestrator_mode`: `member` or `keeper`; `orchestrator_ref`: ref; `rooms`: nonempty list RoomDeclaration |
| `Local Location` | `kind`: `"local"`; `path`: path | none |
| `Remote Location` | `kind`: `"remote"`; `operator`: text; `execution_host`: text; `project_locator`: ref | `checkout_path`: path |
| `Local TaskSystem` | `kind`: `task-board` or `tasks-md`; `path`: path | none |
| `Remote TaskSystem` | `kind`: `task-board` or `tasks-md`; `locator`: ref | none |
| `Channels` | `mode`: `shared` or `separate`; `team_room`: Room | none |
| `Common Member` | `id`: logical-id; `role`: Role; `project`: project id; `parent`: local logical-id OR External; `scope`: Scope; `binding`: binding key; `identity`: Identity; `lifecycle`: `persistent` or `on-demand`; `desired_state`: State; `context_mode`: `continue`, `fresh`, or service-only `none`; `runtime`: Runtime | `desired_state_ref`: ref; `capabilities`: list Role; `clone`: path; `git_dir`: path; `station`: ref; `logical_source_ref`: LegacySource |
| `Conversational Additions` | `profile`: profile key | `staffing`: list Slot; `independent_of_producer`: bool; `result_route`: `a2a` or `parent-native`; `chat_admission`: ref; `a2a`: A2a |
| `Service Additions` | `service_contract_ref`: ref; `result_route`: `a2a` or `parent-native` | `a2a`: ServiceA2a; `native_result_ref`: ref; `selector_policy_ref`: ref |
| `Conversational Runtime` | `kind`: `codex_cli` or `claude_code`; `model`: text | `effort`: text |
| `Service Runtime` | `kind`: `"none"` | none |
| `Slot` | `role`: non-service Role; `profile`: profile key; `count`: int `>= 0`; `lifecycle`: `persistent`/`on-demand`; `context_mode`: `continue`/`fresh` | `independent_of_producer`: bool |
| `Legacy Identity` | `scheme`: `"legacy-exact"`; `mxid`: Full MXID; `source_ref`: LegacySource | none |
| `New Identity` | `scheme`: `"domain-star-v1"`; `star`: slug | none |
| `LegacySource` | `kind`: `v3-card` or `service-descriptor`; `revision`: revision; `sha256`: sha256; `member`: `<product>/<logical-id>` | none |
| `A2a` / `ServiceA2a` | `connection`: connection key; `parent_route`: Room; `rooms`: nonempty list Room; `subscriptions`: Subscriptions (+ `result_destination`: Room for `ServiceA2a`) | `spaces`: list Room |
| `Subscriptions` | `required`: list Selector; `self`: list Selector | none |
| `Room Selector` | `rooms`: nonempty list Room; `kinds`: nonempty list Kind | `subtypes`: nonempty list text |
| `Human Selector` | `from_mxid`: Full MXID | `rooms`: nonempty list Room; `all_events`: literal `true` (`all_events: true` MUST include `rooms`) |

### `domain-star-v1` Identity Equation & Reservation Premise
```text
localpart = <binding.identity_domain> + "_" + <product.id> + "_" + <member.project> + "_" + <role_code> + "_" + <identity.star>
mxid      = "@" + localpart + ":" + <connection.server_name>
```
- `len(localpart) <= 64` ASCII bytes (else `localpart_overflow`).
- Role codes: `keeper->keeper`, `orchestrator->orch`, `developer->dev`, `tester->tester`, `architect->arch`, `reviewer->reviewer`, `researcher->researcher`, `service->service`.
- Full-admission validation requires a matching `reviewed_reservation_premises` record `{holder, domain, product, primary_role, star}` (exact case-sensitive keys, nonempty strings; conflicting holder refuses `star_reservation_conflict`, absent refuses `star_reservation_required`).

### Key Refusal Codes
- Exit `2` (parse/shape/limits): `raw_byte_limit`, `utf8_invalid`, `yaml_parse`, `multiple_documents`, `non_string_key`, `duplicate_key`, `explicit_tag`, `yaml_alias`, `yaml_merge`, `nesting_limit`, `node_limit`, `object_shape`, `null_value`.
- Exit `1` (closed schema & semantics): `unknown_field`, `missing_field`, `required_nonempty`, `enum_value`, `text_format`, `relative_path`, `projects_limit`, `members_limit`, `superior_hop_limit`, `credential_field_forbidden`, `secret_value_forbidden`, `live_state_forbidden`, `service_profile_forbidden`, `service_staffing_forbidden`, `service_independent_of_producer_forbidden`, `service_chat_admission_forbidden`, `service_runtime_forbidden`, `service_selector_policy_required`, `service_native_result_forbidden`, `parent_native_a2a_forbidden`, `parent_native_selector_policy_forbidden`, `native_result_required`, `nonchat_legacy_forbidden`, `logical_source_required`, `legacy_source_missing`, `legacy_source_invalid`, `legacy_source_key_missing`, `legacy_source_key_mismatch`, `legacy_source_connection_mismatch`, `legacy_source_mismatch`, `source_digest_mismatch`, `star_reservation_required`, `star_reservation_conflict`, `localpart_overflow`, `duplicate_resolved_identity`, `duplicate_member`, `duplicate_project`, `duplicate_external`, `external_self_product`, `host_project_anchor`, `binding_connection_mismatch`, `binding_domain_mismatch`, `profile_source`, `profile_version_incompatible`, `scope_role`, `reporting_line`, `reporting_cycle`, `reviewer_independence`, `staffing_manager_only`, `a2a_contract`, `route_contract`, `topology_contract`, `room_declaration`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Independent Source Re-Derivation:** For `legacy-exact`, verifying only a hash of a precomputed expected MXID map is strictly insufficient. The validator MUST parse the actual pinned `v3-card` (or `service-descriptor`) bytes, verify exact SHA-256 and revision, locate the unchanged member key, re-derive `identity_prefix + member.id` and `server_name`, and verify connection equality.
- **Opaque Legacy Keys Isolation:** Qualified keys (`<product>/<member>`) split at the FIRST `/` only. Legacy logical keys MUST NEVER be interpolated into filesystem paths, shell commands, registration names, or diagnostics.
- **Secret & Live-State Hard Ban:** Every mapping key and scalar value is scanned before field validation to guarantee credentials, bearer tokens, private keys, PIDs, and session tokens cannot be smuggled into product cards.
- **No Ambient Fetching:** `LegacySource` and `reviewed_reservation_premises` are caller-supplied immutable test/custody inputs; a validator MUST NEVER contact a network endpoint or mutable reservation store.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Contract Area | Conformance Suite | Vectors / Tests | Verification Gate |
| --- | --- | --- | --- |
| Parser & bounds (`HP-V4-001`, `HP-V4-003`) | `CONF-001` | `parser-duplicate-key`, `parser-tag`, `parser-alias`, `parser-merge`, `parser-multiple-documents`, `bounds-bytes-1-over`, `bounds-projects-1-over`, `bounds-members-1-over`, `bounds-depth-1-over`, `bounds-hops-1-over`, `bounds-tuple-64-v4.json`, `bounds-tuple-65` | Exact `(rule, location, exit)` assertions in `internal/cardv4/vectors_test.go` |
| Closed objects & privacy (`HP-V4-002`, `HP-V4-009`) | `CONF-001` | `carry-over-reject-unknown-field`, `carry-over-live-state`, `carry-over-credentials`, `locations-remote-as-local` | Exact refusal + empty stdout |
| Service branch (`HP-V4-004`, `HP-V4-008`) | `CONF-001` | `services-v4.json`, `service-native-has-a2a`, `service-conversational-profile`, `service-reject-service-owner-selector`, `service-reject-service-model` | Exact service refusal precedence verified |
| Legacy & compatibility (`HP-V4-005`, `HP-V4-006`) | `CONF-001` | `compat-id-*`, `legacy-missing-source`, `legacy-rehashed-wrong-logical-id`, `legacy-changed-endpoint`, `legacy-changed-key`, `legacy-duplicate-resolved-mxid`, `compatibility-missing-logical-pin`, `compatibility-wrong-logical-key` | Re-derived MXID & opaque logical key verified under `-race` |
| Locations & layout (`HP-V4-007`) | `CONF-001` | `remote-v4.json`, `locations-remote-not-missing-locally`, `locations-absolute`, `locations-home`, `locations-empty`, `locations-root-escape`, `locations-symlink-escape` | Zero out-of-root destination access |
