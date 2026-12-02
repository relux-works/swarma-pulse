# SPEC-011: Caller-Relative One-Card Hierarchy (pulse-view/v3) & External-Parent Boundaries

<!-- axiloom-spec-sync: key=SPEC-011 type=spec state=accepted rev_no=5 rev_id=rev_h7aj5juf2xppm6epg5dk6qdovm -->

> **Key:** `SPEC-011` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_h7aj5juf2xppm6epg5dk6qdovm`)
> **Grounded On:** [SPEC-008](./SPEC-008.md), [SPEC-010](./SPEC-010.md)
> **Supports:** [CONF-003](./CONF-003.md), [SPEC-013](./SPEC-013.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for the caller-relative one-card hierarchy projection (`haligward-pulse me --local-unsigned --view hierarchy`) over one explicitly pinned `product-card/v3` or `product-card/v4` snapshot, emitting closed `pulse-view/v3` with same-level peers, direct reports, descendants, nearest-first superiors, full qualified MXIDs, and unresolved external-parent boundaries.

### Scope
- CLI invocation and closed 17-field `pulse-view/v3` output schema derived from a single pinned v3 or v4 product card.
- Responsibility-level peer computation (`product` / `project` / `member`) independent of parent-graph depth.
- Preservation of declared external keeper parents as external boundaries even when a legacy alias matches a local member ID.
- Shared-display full-MXID preservation (`@localpart:server_name`) and cross-homeserver caller ambiguity refusal (`caller_ambiguous`).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Multi-Card & Company Discovery (`SPEC-010`):** `--view hierarchy` reads ONE product card only; it refuses `--sources`, `--sources-revision`, `--root` (`usage` exit `2`), and refuses `company-card/v1` and `product-card/v5` (`unsupported_schema` exit `1`).
- **External Messaging Transport & Shared Display Renderers (Out of Scope)** (e.g., Matrix homeserver or A2A chat clients): Pulse emits exact full `@localpart:server` strings; downstream display formatting, addressing, and message-event deduplication belong to the external messaging client.
- **External Supervised Session Host & Authorization (Out of Scope)**: Organizational rank (`keeper` / `orchestrator` / `superiors` / `descendants`) is structural topology ONLY and grants ZERO operational or execution authority.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-HIER-001` | `decided` | `--view hierarchy` MUST accept ONLY one pinned `product-card/v3` or `product-card/v4` card (refusing `company-card/v1` and `product-card/v5` with `unsupported_schema`, and refusing discovery selectors `--sources`/`--sources-revision`/`--root` and `--member` with `usage` exit `2`). |
| `HP-HIER-002` | `decided` | Every supplied member and relation in the card MUST pass full validation BEFORE projecting any hierarchy; cycles, dangling local parents, duplicate resolved MXIDs, or exceeding 64 reporting hops MUST refuse the entire query (`card_invalid` / `relation_conflict` / `identity_conflict` / `input_limit`). |
| `HP-HIER-003` | `decided` | `peers` MUST contain every OTHER member in the card sharing `self`'s responsibility level (`product` for `keeper`, `project` for `orchestrator`, `member` for all other roles), independent of graph depth or parent; a `keeper` managing a project in `keeper` mode remains `product`-level, and a worker reporting directly to that keeper remains `member`-level. Self MUST be excluded from `peers`, `direct_reports`, `descendants`, and `superiors`. |
| `HP-HIER-004` | `decided` | `direct_reports` MUST contain immediate children (`child.parent == self.id`); `descendants` MUST contain all reachable reports (including direct reports) with zero duplicates; `superiors` MUST list local ancestors ordered nearest-parent-first and stop at an external boundary without fabricating a root. `peers`, `direct_reports`, and `descendants` MUST sort lexicographically by qualified `key`. |
| `HP-HIER-005` | `decided` | On a `product-card/v3` card, a product keeper's declared external parent MUST remain an unresolved external parent boundary (`{"source": "<product_id>", "external": "<alias>"}`) even if its string alias equals a local member ID; on `product-card/v4`, the keeper's `External {product, member}` parent ALWAYS produces an `external_unresolved` boundary (`{"source": "<product_id>", "external": "<ext.product>/<ext.member>"}`). |
| `HP-HIER-006` | `decided` | All projected `resolved_name` values MUST retain the full `@localpart:server_name` derived from the member's effective binding connection's `server_name` (NEVER the HTTPS endpoint hostname or execution host). If two members match the caller's bare localpart on different homeservers, the query MUST refuse `caller_ambiguous` (exit `1`) with empty stdout. |
| `HP-HIER-007` | `decided` | Parked and retired members MUST remain included in `peers`, `direct_reports`, `descendants`, and `superiors` with their declared `desired_state`. `boundaries` MUST list every unresolved external edge in the card, setting `hierarchy_status: "partial"` whenever `len(boundaries) > 0` (else `"complete"`). |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Projection Derivation
1. Perform `SPEC-008` CLI, UID, safe-ancestry file read, SHA-256 digest verification, and caller context check.
2. Validate entire v3 or v4 product card (for v4, local-declarations-only mode sets `sources[0].validation = "local declarations only; source attestations and star reservations unverified"`).
3. Build local parent graph (preserving keeper external parent distinctly from local member IDs); validate acyclicity and `<= 64` reporting hops.
4. Resolve unique caller localpart (`caller_unknown` / `caller_ambiguous`).
5. Compute `peers`, `direct_reports`, `descendants`, `superiors`, `projects` (self's + returned summaries' projects sorted by qualified key), `products: []`, and `boundaries` (every external parent edge in the card, sorted deterministically).
6. Emit closed 17-field `pulse-view/v3` JSON document + `\n`.

### Verdict Semantics
- `Admit` (exit `0`): Complete `pulse-view/v3` JSON emitted.
- `Refuse` (exit `1` or `2`): Empty stdout, single `RULE <rule>: $\n` line on stderr.
- `Close`: Unresolved external parents appear as `{"source": "<product_id>", "external": "<ref>"}` in `parent` and as `external_unresolved` entries in `boundaries` (producing `hierarchy_status: "partial"`). Non-chat related members emit `resolved_name: null`.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
haligward-pulse me --local-unsigned --view hierarchy \
  --card /absolute/clean/product-card.yaml \
  --revision sha256:<64-lowercase-hex> \
  --format json
```

### Closed `pulse-view/v3` Root (17 Exact Keys)
| Key | Value / Closed Shape |
| --- | --- |
| `schema` | Literal `"pulse-view/v3"` |
| `mode` | Literal `"local-unsigned"` |
| `query` | Closed `{ "view": "hierarchy" }` |
| `caller` | `{ "agent", "cryptographically_verified": false, "trust": "single-user local trust" }` |
| `known_limit` | Literal `"caller not cryptographically verified; single-user local trust"` |
| `sources` | 1-element array `[SourceReceipt]` (`id`, `schema`, `revision`, `sha256`, `card_root`, `freshness: "unknown"`, `observed_at: null`, optional `validation` for v4) |
| `self` | Baseline self fields + `level` (`product`\|`project`\|`member`); NO `environment` field |
| `peers` | Sorted array of 7-field `MemberSummary` (`key`, `role`, `level`, `desired_state`, `resolved_name`, `project`, `parent`) |
| `direct_reports` | Sorted array of 7-field `MemberSummary` |
| `descendants` | Sorted array of 7-field `MemberSummary` (transitive closure of reports, deduplicated) |
| `superiors` | Nearest-first array of 7-field `MemberSummary` |
| `projects` | Sorted array of projects referenced by `self` and returned summaries |
| `products` | `[]` (always empty in single-card hierarchy) |
| `boundaries` | Sorted array of `{ "from": "<product/member>", "relation": "parent", "target": { "source": "<product>", "external": "<ref>" }, "reason": "external_unresolved" }` |
| `hierarchy_status` | `"partial"` if `len(boundaries) > 0`, else `"complete"` |
| `observations` | `{ "runtime", "registration", "installed_profile", "assignment" }` each `{"state": "unknown"}` |
| `query_observed_at` | UTC RFC3339Nano timestamp |

### Refusal Codes
`usage` (exit 2); exit 1: `input_path`, `input_trust`, `input_limit`, `input_unreadable`, `source_digest`, `caller_context`, `unsupported_schema`, `card_invalid`, `identity_conflict`, `relation_conflict`, `caller_unknown`, `caller_ambiguous`, `output_encoding`, `output_write`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Alias-Collision Defense:** Treating a v3 keeper's external parent alias as a local edge merely because a local member happens to share that string would forge a false local parent chain or spurious cycle. Preserving the keeper's external parent edge strictly as external eliminates that class of graph spoofing.
- **Cross-Homeserver Spoofing Defense:** Retaining full `@localpart:server_name` in all outputs and refusing `caller_ambiguous` when identical localparts exist on two homeservers prevents silent domain conflation.
- **No Implicit Authority:** Appearing in `superiors` or having `level: "product"` conveys declared reporting topology only, NEVER filesystem, messaging, or runtime authority.
- **Same-UID Trust Limit:** Single-user local trust from `SPEC-008` applies unchanged.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| One-card v3 & v4 hierarchy projection (`HP-HIER-001`–`004`, `HP-HIER-007`) | `CONF-003` | `internal/pulse/hierarchy_test.go`, `testdata/before-routes-v3-hierarchy.json`, `testdata/before-routes-v4-hierarchy.json` | Exact 17-field `pulse-view/v3`, level-based peers (including combined keeper-manager), nearest-first superiors, parked/retired inclusion |
| External keeper alias preservation (`HP-HIER-005`) | `CONF-003` | `internal/pulse/hierarchy_test.go`, `internal/pulse/discovery_test.go` | External parent alias equal to local member ID remains `external_unresolved`, not local cycle |
| Full MXID & cross-homeserver ambiguity (`HP-HIER-006`) | `CONF-003` | `internal/pulse/federation_test.go` | Equal localparts on distinct domains refuse `caller_ambiguous` with empty stdout |
| Race & vet gate | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse -run "TestHierarchy|TestFederation"` | 0 data races, 0 file mutations |
