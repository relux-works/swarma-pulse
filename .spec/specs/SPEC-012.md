# SPEC-012: Optional Paired Room Metadata & Declaration Preservation

<!-- axiloom-spec-sync: key=SPEC-012 type=spec state=accepted rev_no=5 rev_id=rev_uz4zj7mfq7pfqwcu2yf2detmhm -->

> **Key:** `SPEC-012` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_uz4zj7mfq7pfqwcu2yf2detmhm`)
> **Grounded On:** [SPEC-004](./SPEC-004.md)
> **Supports:** [CONF-003](./CONF-003.md), [SPEC-013](./SPEC-013.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the optional closed paired room-metadata declarations (`product.rooms` and `projects[].rooms`) supported across `product-card/v3` (`SPEC-003`), `product-card/v4` (`SPEC-004`), and `product-card/v5` (`SPEC-015`), together with their all-or-nothing opt-in completeness invariant, routing-server equality rules, opaque room-ID preservation, and lossless conversion/preservation requirements.

### Scope
- Closed `RoomDeclaration` object grammar (`role`, `server_name`, optional `alias`, optional `room_id`) enforced strictly in v3, v4, and v5 cards.
- All-or-nothing completeness across `product.rooms` (`space`, `lobby`, `escalations`) and every `projects[].rooms` (`project_room`).
- Cross-scope room-ID uniqueness, routing-server validation against selected connection, and independent alias hosting-server preservation.
- Lossless preservation during explicit conversion (`SPEC-006`) and non-disclosure in legacy query views (`SPEC-008`–`SPEC-011`).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Messaging Transport & Room Directory (Out of Scope)** (e.g., Matrix homeserver or federation directory): owns room creation, alias-to-room-ID directory resolution, membership state, power levels, encryption settings, and JOIN operations. A paired `(alias, room_id)` declaration MUST NEVER be treated as proof that the alias resolves to that room ID, that the room exists, or that any member has joined it.
- **Company Cards (`SPEC-010`):** `company-card/v1` is unchanged and does NOT accept `rooms` collections.
- **Route Projection (`SPEC-013`):** Only `--view routes` (`pulse-view/v4`) projects `RoomDeclaration` entries; all older query views MUST NOT disclose them.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ROOM-001` | `decided` | `product.rooms` and `projects[].rooms` MUST follow all-or-nothing opt-in semantics: if NO scope declares `rooms`, legacy scalar topology/channel validation applies unchanged; if ANY scope declares `rooms`, then `product.rooms` MUST declare exactly ONE entry each for roles `space`, `lobby`, and `escalations`, AND EVERY project in `projects[]` MUST declare `rooms` containing exactly ONE entry with role `project_room` (`room_declaration`). |
| `HP-ROOM-002` | `decided` | Every `RoomDeclaration` entry is STRICTLY CLOSED even inside `product-card/v3`: required `role` and `server_name`; optional `alias` and `room_id`, with AT LEAST ONE of `alias` or `room_id` present. Unknown keys, null values, or empty strings MUST refuse. Existing `product.topology`, `projects[].channels`, `connections`, and `bindings` remain REQUIRED. |
| `HP-ROOM-003` | `decided` | Duplicate `role` within the same scope MUST refuse (`room_declaration`). Duplicate exact full `room_id` across DIFFERENT scopes (e.g., two projects, or product and a project) MUST refuse (`room_declaration`). Different roles within the SAME scope (e.g., `lobby` and `escalations` in `product.rooms`) MAY share the same `room_id`. Existing scalar topology/channel references MUST NOT be retroactively deduplicated or rejected. |
| `HP-ROOM-004` | `decided` | `server_name` MUST match the card version's canonical server grammar and MUST equal the selected routing connection's `server_name`: `connections[product.topology.connection].server_name` for `product.rooms`, and the project manager's effective binding connection's `server_name` for `projects[].rooms` (on `product-card/v5`, a human project manager uses `connections[bindings[product.default_binding].connection].server_name`). There MUST be NO fallback to caller server, alias suffix, room-ID suffix, or HTTPS endpoint. |
| `HP-ROOM-005` | `decided` | When present, `alias` MUST be a full qualified alias (`#local:server`). Its hosting server suffix is strictly independent of `server_name` (federated aliases routed via another `server_name` are VALID). |
| `HP-ROOM-006` | `decided` | When present, `room_id` MUST satisfy the source version's room-ID grammar (`!<opaque>` domainless OR `!<opaque>:<server>` legacy qualified) and MUST be preserved byte-for-byte with ZERO suffix appending, case folding, alias lookup, or normalization. |
| `HP-ROOM-007` | `decided` | Explicit v3-to-v4 conversion (`SPEC-006`) MUST preserve `product.rooms` and `projects[].rooms` arrays and values losslessly; `VerifyConversionPreservation` MUST refuse any drop or edit. |
| `HP-ROOM-008` | `decided` | Semantic violations of this contract MUST refuse with value-free diagnostic rule `room_declaration` (exit `1`) in both v3 and v4 (collapsed to `card_invalid` at the Pulse query boundary), while existing parser, shape, unknown-field, and forbidden-fact diagnostics retain higher precedence. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Opt-In Completeness Check
1. Scan `product.rooms` and every `projects[i].rooms` for presence.
2. If zero scopes supply `rooms`: opt-in inactive -> `Admit` (legacy scalar topology/channels only).
3. If `>= 1` scope supplies `rooms`:
   - Require `product.rooms` present with exact role set `{space, lobby, escalations}` (cardinality 3, no duplicate roles).
   - For every project `i`, require `projects[i].rooms` present with exact role set `{project_room}` (cardinality 1).
   - Validate every entry's closed fields, non-empty `alias`/`room_id` (at least one present), full qualified `alias` grammar, exact `room_id` grammar, and exact `server_name` match against the scope's routing connection.
   - Verify no exact `room_id` appears in two distinct scopes (`scope_key = product` vs. `project[i]`).

### Verdict Semantics
- `Admit`: Complete valid opt-in set (or complete absence).
- `Refuse`: Partial opt-in, duplicate role, cross-scope duplicate `room_id`, mismatched `server_name`, unqualified `alias`, neither `alias` nor `room_id` present (`room_declaration`, exit `1`), or closed-object/null/type error (`unknown_field`/`null_value`/`object_shape`).
- `Close`: Declared `(alias, room_id)` pairs remain unverified declarations; room existence, alias resolution, and membership remain `unknown`.

## 4. Wire / CLI / Config / Registry Contract

### Closed `RoomDeclaration` Schema
| Field | Required | Exact Grammar / Constraint |
| --- | --- | --- |
| `role` | REQUIRED | Product scope: `"space"`, `"lobby"`, or `"escalations"`. Project scope: `"project_room"`. |
| `server_name` | REQUIRED | Canonical DNS server name matching the scope's selected routing connection's `server_name`. |
| `alias` | OPTIONAL* | Full qualified alias `#[a-z0-9][a-z0-9._-]{0,63}:<DNS>`. Independent of `server_name`. |
| `room_id` | OPTIONAL* | Opaque domainless `![A-Za-z0-9_.~-]{8,255}` OR legacy qualified `![A-Za-z0-9_.~-]{8,255}:<DNS>`. Preserved verbatim. |

*At least ONE of `alias` or `room_id` MUST be present (alias-only, room_id-only, and paired alias+room_id are all valid).

### Refusal Codes
- `room_declaration` (exit `1`): Incomplete opt-in set, wrong/duplicate role, missing both `alias` and `room_id`, unqualified alias, invalid room ID, routing `server_name` mismatch, or cross-scope duplicate `room_id`.
- Higher-precedence parser/schema rules (`unknown_field`, `null_value`, `object_shape`, `credential_field_forbidden`, `live_state_forbidden`) fire first per `SPEC-005`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **No Implicit Alias-to-ID Trust:** Declaring both `alias: "#team:secondary.example"` and `room_id: "!opaqueId12345"` MUST NOT be interpreted by any reader or downstream consumer as proof that the alias points to that room ID; alias verification requires an explicit authenticated lookup against the External Messaging Transport (Out of Scope).
- **Routing Server Authority Isolation:** Enforcing exact equality between `server_name` and the validated routing connection prevents silently redirecting room routing via an alias suffix or HTTPS endpoint hostname.
- **Zero Transport Side Effects:** Validation performs zero network requests, DNS lookups, or Matrix room JOINs.
- **Value-Free Diagnostics:** `room_declaration` diagnostics never echo room IDs, aliases, or server names.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| All-or-nothing completeness & role uniqueness (`HP-ROOM-001`, `HP-ROOM-003`) | `CONF-001` | `internal/cardv4/rooms_test.go` | Absent-everywhere passes; complete set passes; missing project/product role or duplicate role refuses `room_declaration` |
| Closed v3/v4/v5 entries & alias/ID independence (`HP-ROOM-002`, `HP-ROOM-005`, `HP-ROOM-006`) | `CONF-001`, `CONF-004` | `internal/cardv4/rooms_test.go`, `internal/cardv4/v5_test.go` | Federated alias + domainless opaque ID accepted; unqualified alias, missing both refs, or unknown key refuses |
| Routing server matching & cross-scope ID uniqueness (`HP-ROOM-003`, `HP-ROOM-004`) | `CONF-001` | `internal/cardv4/rooms_test.go` | Same-scope shared ID accepted; cross-scope duplicate ID refuses; wrong `server_name` refuses |
| Conversion preservation & route projection (`HP-ROOM-007`, `HP-ROOM-008`) | `CONF-002`, `CONF-003` | `internal/cardv4/conversion_test.go`, `internal/pulse/routes_test.go` | Full room arrays preserved across v3->v4 conversion; dropped/edited room refuses preservation |
