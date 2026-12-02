# SPEC-013: Declared Directed DM Descriptors & Exact Room Routes (pulse-view/v4)

<!-- axiloom-spec-sync: key=SPEC-013 type=spec state=accepted rev_no=5 rev_id=rev_ky363c7tm2gcyd6gsctnxmfuke -->

> **Key:** `SPEC-013` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_ky363c7tm2gcyd6gsctnxmfuke`)
> **Grounded On:** [SPEC-011](./SPEC-011.md), [SPEC-012](./SPEC-012.md)
> **Supports:** [CONF-003](./CONF-003.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for the declared routes projection (`haligward-pulse me --local-unsigned --view routes`) over one explicitly pinned `product-card/v3` or `product-card/v4` snapshot, returning closed 19-field `pulse-view/v4`: the complete one-card hierarchy (`SPEC-011`) augmented with declaration-only directed DM descriptors (`dm_routes`, contract `a2a-agent-dm/v1`) and deterministic room routes (`room_routes`).

### Scope
- CLI invocation and closed 19-field `pulse-view/v4` output schema (`pulse-view/v3` fields + `dm_routes` + `room_routes`).
- Deterministic directed DM descriptor generation (`a2a-agent-dm/v1`), exact SHA-256 symmetric `pair_key` binary preimage, outgoing MXID grammar check (`identity_conflict`), and unsupported-class reason precedence.
- Deterministic 8-field `room_routes` projection from legacy scalar topology/channels or complete optional `RoomDeclaration` sets (`SPEC-012`), including bytewise null-first sorting and exact 8-field deduplication.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Messaging Transport & DM Room Provisioning (Out of Scope)** (e.g., Matrix homeserver or A2A bridge): owns DM room creation, pair-key-to-room-ID lookup tables, alias resolution, room existence, membership, power levels, and JOIN operations. Pulse ALWAYS emits `dm_routes[].descriptor.room_id: null`, `descriptor.state: "unknown"`, and `room_routes[].membership: "unknown"`.
- **External Stable-Class Chat Admission & Policy (Out of Scope)**: Desired roles (`keeper`, `orchestrator`) determine `a2a-agent-dm/v1` descriptor eligibility ONLY; they do NOT prove actual chat-class admission or permission to send messages.
- **V5 & Company Cards (Out of Scope):** `company-card/v1` and `product-card/v5` refuse `--view routes` (`unsupported_schema`); discovery selectors refuse `usage` (exit `2`).

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ROUTE-001` | `decided` | `--view routes` MUST accept ONLY one pinned `product-card/v3` or `product-card/v4` product card (refusing `company-card/v1` and `product-card/v5` with `unsupported_schema`, and refusing `--sources`/`--sources-revision`/`--root`/`--member` with `usage` exit `2`). Existing views (`v1`, `v2`, `v3`) MUST remain unchanged. |
| `HP-ROUTE-002` | `decided` | `dm_routes` MUST contain exactly ONE entry per unique related logical member returned in `peers ∪ direct_reports ∪ descendants ∪ superiors` (excluding `self`), sorted lexicographically by qualified member key (`<product>/<member>`). |
| `HP-ROUTE-003` | `decided` | A DM descriptor (`contract: "a2a-agent-dm/v1"`) MUST be emitted ONLY when BOTH caller and target are chat-admitted AND have roles in `{keeper, orchestrator}`. Otherwise `descriptor` MUST be `null` and `reason` MUST follow exact precedence: (1) `"non_chat"` if target has no chat `resolved_name`, (2) `"caller_class_unsupported"` if caller role is not in `{keeper, orchestrator}`, (3) `"target_class_unsupported"` if target role is not in `{keeper, orchestrator}`. |
| `HP-ROUTE-004` | `decided` | Before constructing any `a2a-agent-dm/v1` descriptor, BOTH `sender_mxid` and `recipient_mxid` MUST satisfy the strict outgoing full-MXID grammar (`@[a-z0-9._=/-]{1,255}:<canonical DNS>`); any unsupported MXID MUST refuse the entire query with `identity_conflict` (exit `1`) and empty stdout. |
| `HP-ROUTE-005` | `decided` | `pair_key` MUST be computed as lowercase 64-hex `SHA-256` over exact raw UTF-8 bytes: `"a2a-agent-dm/v1\x00" || u32be(len(A)) || A || u32be(len(B)) || B`, where `A` and `B` are the two exact full MXID byte strings sorted lexicographically (`A <= B`) with ZERO case folding, ZERO localpart substitution, and NO self-pairs. Swapping sender and recipient MUST yield the exact same `pair_key`. |
| `HP-ROUTE-006` | `decided` | `room_routes` MUST ALWAYS include product-scope routes and MUST include project-scope routes ONLY for projects returned in the hierarchy `projects` list. Product routing `server_name` MUST come from `connections[product.topology.connection].server_name`; project routing `server_name` MUST come from the project manager's validated effective binding connection (`a2a.connection == binding.connection`). |
| `HP-ROUTE-007` | `decided` | When the complete optional `RoomDeclaration` set (`SPEC-012`) is present, its entries MUST replace the corresponding legacy scalar roles (`space`, `lobby`, `escalations` for product; `project_room` mapped to `role: "team_room"` for each project) while retaining both `alias` and `room_id`; optional legacy `upward_escalations` and `grouped_room` routes remain from `product.topology`. When absent, legacy `!` scalars map to `room_id` (`alias: null`) and `#` scalars map to `alias` (`room_id: null`). |
| `HP-ROUTE-008` | `decided` | `room_routes` MUST sort lexicographically in UTF-8 byte order by `(scope, key, role, server_name, alias, room_id)` with `null` sorting BEFORE any string, and MUST deduplicate ONLY entries whose full 8-field tuples are identical (preserving distinct roles or scopes sharing the same room). |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Exact `pair_key` Binary Construction
```text
Let m1 = UTF-8 bytes of sender_mxid
Let m2 = UTF-8 bytes of recipient_mxid
Let (A, B) = (m1, m2) if bytes.Compare(m1, m2) <= 0 else (m2, m1)
preimage = "a2a-agent-dm/v1" || 0x00
           || uint32_big_endian(len(A)) || A
           || uint32_big_endian(len(B)) || B
pair_key = hex_lower(SHA256(preimage))
```

### DM Route Eligibility Decision Table
| Target Chat? | Caller Role | Target Role | `descriptor` | `reason` |
| --- | --- | --- | --- | --- |
| No (`resolved_name == null`) | Any | Any | `null` | `"non_chat"` |
| Yes | Not `keeper`/`orchestrator` | Any | `null` | `"caller_class_unsupported"` |
| Yes | `keeper`/`orchestrator` | Not `keeper`/`orchestrator` | `null` | `"target_class_unsupported"` |
| Yes | `keeper`/`orchestrator` | `keeper`/`orchestrator` | Closed `DMDescriptor` (after outgoing MXID check) | `null` |

### Verdict Semantics
- `Admit` (exit `0`): Complete closed 19-field `pulse-view/v4` JSON document + `\n`.
- `Refuse` (exit `1` or `2`): Empty stdout, single `RULE <rule>: $\n` line on stderr (including `identity_conflict` when an eligible pair carries an invalid outgoing MXID).
- `Close`: `dm_routes[].descriptor.room_id: null`, `descriptor.state: "unknown"`, `room_routes[].state: "declared"`, `room_routes[].membership: "unknown"`; external hierarchy boundaries remain `external_unresolved`.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
haligward-pulse me --local-unsigned --view routes \
  --card /absolute/clean/product-card.yaml \
  --revision sha256:<64-lowercase-hex> \
  --format json
```

### Closed `pulse-view/v4` Root (19 Exact Keys)
All 17 closed keys of `pulse-view/v3` (`SPEC-011`) with `schema: "pulse-view/v4"` and `query: {"view": "routes"}`, PLUS:
1. `dm_routes`: array of closed `DMRoute` objects:
   - `member`: string (qualified `<product>/<member>`)
   - `descriptor`: `null` OR closed `{ "contract": "a2a-agent-dm/v1", "sender_mxid": "<full MXID>", "recipient_mxid": "<full MXID>", "pair_key": "<64-lower-hex>", "room_id": null, "state": "unknown" }`
   - `reason`: `null` OR `"non_chat"` | `"caller_class_unsupported"` | `"target_class_unsupported"`
2. `room_routes`: array of closed 8-field `RoomRoute` objects:
   - `scope`: `"product"` or `"project"`
   - `key`: `"<product_id>"` (for product) or `"<product_id>/<project_id>"` (for project)
   - `role`: product -> `"space"` | `"lobby"` | `"escalations"` | `"upward_escalations"` | `"grouped_room"`; project -> `"team_room"`
   - `server_name`: string (routing connection's canonical `server_name`)
   - `alias`: string (`#...`) or `null`
   - `room_id`: string (`!...`) or `null`
   - `state`: literal `"declared"`
   - `membership`: literal `"unknown"`

### Refusal Codes
All `SPEC-011` refusal codes plus `identity_conflict` (exit `1`) when an eligible DM endpoint MXID violates the outgoing identity grammar.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Canonical Length-Prefixed Pair Key:** Length-prefixing (`u32be`) both sorted full MXIDs after a NUL-terminated domain separator (`"a2a-agent-dm/v1\x00"`) makes `pair_key` collision-free across boundary splits, strictly symmetric under sender/recipient reversal, and immune to localpart collisions across distinct homeservers.
- **Strict Outgoing MXID Check:** Even when legacy v3 source admission allowed permissive characters elsewhere, `--view routes` validates both complete MXIDs before emitting an `a2a-agent-dm/v1` descriptor (`identity_conflict`), preventing malformed addresses from reaching messaging consumers.
- **No Space Subscription Implication:** Projecting `role: "space"` in `room_routes` is purely structural; Spaces MUST NEVER become subscription targets.
- **Zero Network or State Probing:** Emitting a DM descriptor or room route NEVER queries a homeserver, never resolves an alias, and never joins a room.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| 19-field `pulse-view/v4` & DM descriptor symmetry (`HP-ROUTE-001`–`005`) | `CONF-003` | `internal/pulse/routes_test.go` | Exact `pair_key` symmetry across reversed caller/target, exact reason precedence (`non_chat` > `caller_class_unsupported` > `target_class_unsupported`), invalid outgoing MXID refuses `identity_conflict` |
| Room routes legacy vs. paired `RoomDeclaration` (`HP-ROUTE-006`–`008`) | `CONF-003` | `internal/pulse/routes_test.go`, `testdata/before-routes-v3-self.json`, `testdata/before-routes-v4-self.json` | Paired replacement (`project_room` -> `team_room`), legacy `upward_escalations`/`grouped_room` retention, bytewise null-first sorting, exact 8-field dedup |
| Race & vet gate | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse -run TestRoutes` | 0 data races, 0 file mutations |
