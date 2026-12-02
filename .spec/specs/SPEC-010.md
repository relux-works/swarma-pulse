# SPEC-010: Company Inventory (company-card/v1) & Explicit Pinned-Source Discovery

<!-- axiloom-spec-sync: key=SPEC-010 type=spec state=accepted rev_no=5 rev_id=rev_nul5acsosbxeoflcgqwwdi6acu -->

> **Key:** `SPEC-010` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_nul5acsosbxeoflcgqwwdi6acu`)
> **Grounded On:** [SPEC-009](./SPEC-009.md)
> **Supports:** [CONF-003](./CONF-003.md), [SPEC-011](./SPEC-011.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the closed `company-card/v1` inventory format, the closed JSON `pulse-sources/v1` manifest format, and the read-only multi-source discovery projection (`haligward-pulse me --local-unsigned --view discovery`) emitting `pulse-view/v2` over explicitly pinned local cards under an admitted read root.

### Scope
- Closed `company-card/v1` schema (company root keeper, `parent: null` root termination, local/remote product inventory entries, `parent_alias` edge matching, optional inventory `card.revision` pin).
- Closed JSON `pulse-sources/v1` manifest contract and mandatory `--sources`, `--sources-revision`, and `--root` selectors.
- Multi-card composition budgets (`1 MiB`/file, `32` additional cards, `16 MiB` total bytes, `10,000` materialized members, `64` reporting hops) and deterministic reporting-error precedence (`relation_conflict` over `input_limit`).
- Complete closed 17-field `pulse-view/v2` discovery output schema, related-summary privacy minimization, explicit `boundaries`, and deterministic sorting.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Version-Control & Remote Card Hosting (Out of Scope)** (e.g., Git hosting or remote artifact store): discovery MUST NEVER fetch remote cards, search sibling directories ambiently, or look up Git revisions; remote inventory entries remain opaque (`remote_unavailable`).
- **External Cryptographic Visibility & Cross-Operator Authorization (Out of Scope)** (`SPEC-019`): discovery uses single-UID local trust only; a complete hierarchy proves NO authentication, appointment authority, or visibility entitlement.
- **External Messaging Transport & Session Host (Out of Scope)** (e.g., Matrix homeserver or Haligward Sanctuary): discovery performs zero account checks, room operations, or session launches.
- **V4/V5 Discovery (Out of Scope):** `product-card/v4` and `product-card/v5` refuse `--view discovery` (`unsupported_schema`); discovery operates on `company-card/v1` and `product-card/v3` snapshots.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-DISC-001` | `decided` | Discovery MUST require ALL explicit selectors: `--card`, `--revision`, `--sources`, `--sources-revision`, `--root`, and `--format json`. Primary, manifest, and every additional source path MUST normalize strictly inside clean absolute `--root` (sibling `..` within `--root` allowed; escaping paths refuse `input_path`), and every actually opened file MUST satisfy `SPEC-008` UID/nonsymlink/mode/regular-file custody checks. |
| `HP-DISC-002` | `decided` | `company-card/v1` MUST be a closed root (`schema`, `company`, `external_members`, `connections`, `bindings`, `profiles_root`, `profiles`, `members`, `products`). Only the designated `company.keeper` (which MUST have `role: keeper`) MAY declare `parent: null` to terminate traversal at the company root; all other company members MUST have a string parent; NO company member MAY declare a `project` (`company_project_forbidden`). |
| `HP-DISC-003` | `decided` | In `company-card/v1`, each local `products[]` entry MUST have normalized `card.path` strictly a component descendant of normalized `host.path` ending in exact leaf `product-card.yaml` (sibling string-prefix matches refuse `input_path`); when optional `card.revision` is present it MUST equal the supplied product card's query pin (`source_digest`); and a supplied local product's actual path MUST equal the company reference (`source_reference_mismatch`). |
| `HP-DISC-004` | `decided` | Remote `products[]` entries (`host.kind: "remote"`) MUST remain opaque (`resolution: "remote_unavailable"`) with relative syntax checks only on `card.path` and `locator` (`<= 512` bytes, no control chars); supplying a remote inventory entry as a local source MUST refuse `remote_source_unsupported`. |
| `HP-DISC-005` | `decided` | `pulse-sources/v1` MUST be UTF-8 JSON (NOT YAML) with exact root keys `schema` and `cards`; every entry path resolves relative to the PRIMARY card's parent directory (never the manifest's directory). At most ONE company card MAY be supplied; when a company is present, every supplied product MUST appear in its `products` inventory (`source_unreferenced`). |
| `HP-DISC-006` | `decided` | Discovery MUST enforce limits (`1 MiB`/file, `<= 32` additional cards, `<= 16 MiB` total card bytes, `<= 10,000` materialized members, `<= 64` reporting hops -> `input_limit`), validate ALL supplied graphs and ALL `pulse` extensions before projection, reject duplicate full MXIDs across the universe (`identity_conflict`), and require unique bare-localpart caller match across the universe (`caller_unknown` / `caller_ambiguous`). |
| `HP-DISC-007` | `decided` | When resolving a product keeper's external parent against a company inventory entry (`parent_alias`), the keeper's external parent MUST remain external even when its alias matches a local member ID, and MUST resolve to the company `superior` ONLY when the keeper and `parent_alias` match verbatim (`relation_conflict` on disagreement). |
| `HP-DISC-008` | `decided` | During reporting-graph validation, any `relation_conflict` discovered within a 64-hop walk MUST take deterministic precedence over `input_limit` from another walk exceeding 64 hops, independent of member iteration order; cycles longer than 64 hops refuse `input_limit`. |
| `HP-DISC-009` | `decided` | Related member summaries (`peers`, `direct_reports`, `descendants`, `superiors`) MUST expose ONLY the 7 closed summary fields (`key`, `role`, `level`, `desired_state`, `resolved_name`, `project`, `parent`) and MUST withhold other members' environments, profile pins/paths, subscriptions, routes, and config/proxy selectors. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Multi-Source Composition & Graph Projection Model
1. **Selector & Root Admission:** Validate all required CLI flags (`usage`), clean absolute `--root`, and strict containment of `--card` and `--sources` inside `--root`. Read and digest-verify primary card and JSON `pulse-sources/v1` manifest.
2. **Additional Card Admission:** Resolve each manifest `cards[]` path relative to the primary card's parent; verify containment in `--root`, uniqueness of card IDs and normalized paths, non-repetition of primary (`source_conflict`), count `<= 32`, total bytes `<= 16 MiB`, UID/nonsymlink custody, exact `revision` SHA-256 (`source_digest`), and declared `id`/`schema` agreement (`source_reference_mismatch`).
3. **Whole-Universe Validation:** Validate every card (`company-card/v1` or `product-card/v3`) and every member's `pulse` extension; enforce at most 1 company, company-inventory reference membership (`source_unreferenced`), local path match (`source_reference_mismatch`), remote-source exclusion (`remote_source_unsupported`), unique full MXIDs (`identity_conflict`), and `<= 10,000` total members (`input_limit`).
4. **Edge Resolution & Reporting Precedence:** Link each supplied product keeper's external `parent_alias` to the company entry's `superior` (`relation_conflict` on mismatch). Walk every member's reporting chain up to 64 hops: collect any `relation_conflict` (cycle/dangling/inconsistent edge) across all walks; if ANY walk finds `relation_conflict`, refuse `relation_conflict`; else if ANY walk exceeded 64 hops, refuse `input_limit`.
5. **Caller Match & Projection:** Match caller localpart uniquely across the entire materialized universe (`caller_unknown` / `caller_ambiguous`). Compute responsibility levels (`company` / `product` / `project` / `member`), `peers` (same level, excluding self), `direct_reports`, `descendants`, `superiors` (nearest-first until root `null` or unresolved boundary), relevant `projects`, `products`, and universe-wide `boundaries`.

### Verdict Semantics
- `Admit` (exit `0`): Complete closed 17-field `pulse-view/v2` JSON document; `hierarchy_status` is `"partial"` iff `len(boundaries) > 0`, else `"complete"`.
- `Refuse` (exit `1` or `2`): Empty stdout, single safe `RULE <name>: $\n` diagnostic on stderr.
- `Close`: Unresolved external edges (`external_unresolved`), intentionally unsupplied local inventory entries (`not_supplied`), and remote inventory entries (`remote_unavailable`) produce explicit `boundaries` entries without opening or fetching unsupplied paths.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
haligward-pulse me --local-unsigned --view discovery \
  --card /admitted/root/product/product-card.yaml --revision sha256:<64HEX> \
  --sources /admitted/root/sources.json --sources-revision sha256:<64HEX> \
  --root /admitted/root --format json
```

### Closed `company-card/v1` Schema
| Object | Exhaustive Required Keys | Optional Keys |
| --- | --- | --- |
| Root | `schema` (`"company-card/v1"`), `company`, `external_members`, `connections`, `bindings`, `profiles_root`, `profiles`, `members`, `products` (may be empty `[]`) | none |
| `company` | `id` (slug), `description`, `privacy`, `keeper` (local member ID with `role: keeper`), `default_binding` | none |
| `products[]` | `id` (unique across company & products), `description`, `host` (`LocalHost` or `RemoteHost`), `card` (`ProductCardRef`), `keeper` (`<entry.id>/<member>`), `superior` (`<company.id>/<member>`), `parent_alias` (exact string) | none |
| `LocalHost` | `kind`: `"local"`, `path`: relative to company card parent | none |
| `RemoteHost` | `kind`: `"remote"`, `operator`: text, `execution_host`: text, `locator`: nonempty text `<= 512` bytes, no control chars | none |
| `ProductCardRef` | `path`: relative to company card parent (for local: strict descendant of `host.path` with leaf `product-card.yaml`) | `revision`: `"sha256:<64HEX>"` |

### Closed `pulse-sources/v1` JSON Manifest Schema
```json
{
  "schema": "pulse-sources/v1",
  "cards": [
    { "id": "example-company", "schema": "company-card/v1", "path": "../company/company-card.yaml", "revision": "sha256:<64HEX>" }
  ]
}
```
- Closed root (`schema`, `cards`); closed entry (`id`, `schema`, `path`, `revision`). Empty `cards: []` is valid.

### Closed Discovery `pulse-view/v2` Output Specifics
- `query`: `{ "view": "discovery", "sources": { "revision": "<sha256:...>", "sha256": "<64hex>", "root": "<clean abs root>" } }`.
- `sources[]`: primary source FIRST, then additional sources sorted lexicographically by `id`, each retaining its own `card_root`.
- `peers`, `direct_reports`, `descendants`: arrays of 7-field `MemberSummary` sorted by qualified `key`; `superiors`: nearest-first order. `MemberSummary`: `{ "key", "role", "level", "desired_state", "resolved_name" (string|null), "project" (string|null), "parent" (qualified string | null | {"source": "<card_id>", "external": "<alias>"}) }`.
- `projects[]`: projects referenced by `self` and returned summaries, sorted by qualified `key`, carrying source-qualified local locations (`source: "<card_id>"`).
- `products[]`: all company inventory entries for company self; self's product + products of returned summaries for product self; sorted by `id`; each has `id`, `description`, `host`, `card`, `keeper`, `superior`, `resolution` (`resolved` | `not_supplied` | `remote_unavailable`).
- `boundaries[]`: every unresolved parent edge and every unsupplied/remote inventory entry in the universe: `{ "from", "relation", "target", "reason" }` where `reason in {"external_unresolved", "not_supplied", "remote_unavailable"}`, sorted bytewise by `(from, relation, target, reason)` (parent objects compare `source` then `external`).

### Discovery Refusal Codes
`usage` (exit 2); exit 1: `input_path`, `input_trust`, `input_limit`, `input_unreadable`, `source_manifest_invalid`, `source_digest`, `source_conflict`, `source_reference_mismatch`, `source_unreferenced`, `remote_source_unsupported`, `unsupported_schema`, `card_invalid`, `environment_invalid`, `identity_conflict`, `relation_conflict`, `caller_context`, `caller_unknown`, `caller_ambiguous`, `output_encoding`, `output_write`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Strict Read-Root Confinement:** Even sibling `..` paths inside `pulse-sources/v1` MUST remain strictly inside clean absolute `--root`; symlinks anywhere inside or above `--root` refuse `input_trust`.
- **Missing vs. Unsupplied Distinction:** A missing file explicitly listed in `pulse-sources/v1` refuses `input_unreadable` (fail closed), NEVER silently degrading into a `not_supplied` boundary; only inventory references intentionally omitted from `pulse-sources/v1` become `not_supplied` boundaries.
- **Summary Minimization:** Other members' environments, profile selections, subscriptions, and config selectors are omitted from `MemberSummary`, while remembering that local OS filesystem permissions still govern raw card readability.
- **Deterministic Order Under Attack:** Ordering `relation_conflict` ahead of `input_limit` independent of Go map iteration guarantees deterministic refusal outputs across runs.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| Company schema, `parent: null` root & card coordinate checks (`HP-DISC-002`–`004`) | `CONF-003` | `internal/pulse/discovery_test.go`, `internal/pulse/testdata/discovery-base-v2.json` | Valid company/product reciprocal graphs, sibling-prefix path escape refusal, remote `remote_source_unsupported` |
| Manifest custody, bounds & root escape (`HP-DISC-001`, `HP-DISC-005`, `HP-DISC-006`) | `CONF-003` | `internal/pulse/discovery_input_test.go`, `internal/pulse/root_trust_test.go` | Escaping manifest/card paths, symlinks, >32 cards, >16 MiB, `source_unreferenced`, `identity_conflict` |
| External keeper alias & reporting precedence (`HP-DISC-007`, `HP-DISC-008`) | `CONF-003` | `internal/pulse/reporting_precedence_test.go`, `internal/pulse/discovery_test.go` | `relation_conflict` always beats `input_limit` across randomized orders; external alias matching local ID stays external |
| Race & vet gate | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse` | 0 data races, 0 file mutations |
