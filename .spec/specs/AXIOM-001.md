# AXIOM-001: Haligward Pulse — Desired Facts, Stable Seats & Explicit Authority Boundaries

<!-- axiloom-spec-sync: key=AXIOM-001 type=axiom state=accepted rev_no=3 rev_id=rev_242mwsvvj5zbkknackwp4x4mxq -->

> **Key:** `AXIOM-001` · **Type:** `axiom` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r3` (`rev_242mwsvvj5zbkknackwp4x4mxq`)
> **Supports:** [SPEC-002](./SPEC-002.md)

## 1. Abstract, Scope & Non-Goals

Haligward Pulse defines the authoritative declarative contract for desired product team topologies, stable logical member seats, bounded read-only projections, lossless card conversion, and deterministic validation.

### Scope
- Declarative product-card formats (`product-card/v3`, `product-card/v4`, `product-card/v5`) and company inventory format (`company-card/v1`).
- Read-only validation, lossless explicit conversion with atomic destination publication, read-only pilot delta and byte-exact rollback verification, and read-only bounded query projections (`pulse-view/v1` through `pulse-view/v7`).
- Separation of desired declarations, observed runtime facts, cryptographic public descriptors, and operational authority.

### Non-Goals & Out-of-Scope Subsystem Boundaries
All operational side-effect systems referenced by card declarations are strictly **out of scope** for Haligward Pulse and interact only through abstract, explicitly versioned data contracts:
- **External Messaging Transport & Account Registry (Out of Scope)** (e.g., Matrix homeserver or A2A messaging bridge): owns account registration, room creation, alias resolution, membership, power levels, JOINs, and message delivery. A card declaration MUST NOT be treated as proof of account existence, room membership, or transport readiness.
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns process lifecycles, session continuation, model execution, idle wakes, hook dispatch, and single-active-consumer custody. A card or Pulse query MUST NOT launch, restart, or mutate any session.
- **External Key Custody & Secret Store (Out of Scope)** (e.g., hardware KMS or OS Keychain): owns private keys, signing operations, bearer tokens, and bootstrap credentials. Haligward Pulse MUST NOT read, store, export, or transmit private key material or credentials.
- **External Authority, Grant & Namespace Allocator (Out of Scope)** (e.g., cryptographic grant registry or zone CAS allocator): owns cryptographic caller endorsement, owner grant issuance, and atomic namespace reservations.
- **External Version-Control & Source Custody System (Out of Scope)** (e.g., Git hosting or snapshot custodian): owns commit signing, canonical branch custody, and snapshot distribution.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "NOT RECOMMENDED", "MAY", and "OPTIONAL" in this document and all derived specifications are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174) when, and only when, they appear in all capitals.

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ROOT-001` | `decided` | Desired declarations in product and company cards MUST remain strictly separate from live operational observations; cards MUST NOT embed live PIDs, runtime session handles, active task assignments, health status, or secret/credential material. |
| `HP-ROOT-002` | `decided` | Logical seat identity (`product/member`), messaging account identity (`@localpart:server`), execution placement (`operator`/`host`/`connection`), and cryptographic public key material MUST remain distinct concepts; changing execution runtime, model, or host MUST NOT implicitly create a new logical seat. |
| `HP-ROOT-003` | `decided` | Every reader, validator, converter, change checker, and query projection MUST validate the complete supplied input graph and verify exact byte-level SHA-256 pins before emitting any projection or artifact; failures MUST fail closed with empty stdout and a single safe diagnostic naming only an implementation-owned rule identifier and indexed location. |
| `HP-ROOT-004` | `decided` | Side effects MUST require an explicitly invoked operation and independently admitted filesystem custody; read-only queries and validators MUST NOT perform network calls, subprocess execution, account probes, directory creation, credential lookups, or ambient filesystem discovery. |
| `HP-ROOT-005` | `decided` | Version discriminators (`schema`) MUST be explicit and closed per selected reader; no tool MAY silently reinterpret, normalize, trim, coerce, or auto-migrate one schema version as another. |
| `HP-ROOT-006` | `open` | Cryptographic caller verification (`pulse-caller/v1`), atomic zone-wide compact namespace allocation (`project-star-v1`), cross-operator public-key registry verification (`pulse verify`), and live per-member runtime migration MUST fail closed until their respective complete contracts, trust anchors, and custody inputs are independently admitted. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

All Haligward Pulse evaluation pipelines operate under deterministic three-valued verdict semantics:

| Verdict | Semantics | Output Contract | Side Effects |
| --- | --- | --- | --- |
| `Admit` | Every syntactic, structural, relational, digest, and custody invariant of the explicitly selected contract is satisfied. | Exit `0`; emits complete deterministic receipt or closed JSON projection on stdout; stderr empty. | None for read-only tools; atomic complete destination publication only for explicit conversion (`SPEC-006`). |
| `Refuse` | Input violates usage, encoding, schema, bounds, digest, trust-ancestry, relation, or preservation invariants. | Exit `1` (contract/rule/pin refusal) or Exit `2` (usage/encoding/parse/shape error); stdout strictly empty; stderr emits exactly one `RULE <name>: <safe-location>\n` line. (Exit `3` is reserved exclusively for post-rename unconfirmed directory durability in `SPEC-006`.) | Zero mutation of inputs, destination, or external systems (except post-rename exit `3` durability notice). |
| `Close` | An explicitly declared boundary is unknown, restricted, remote, or intentionally unsupplied (e.g., `freshness: unknown`, `observations.*.state: unknown`, `external_unresolved`, `not_supplied`, `remote_unavailable`, `governance.state: undeclared`, `environment.state: incomplete`). | Represented explicitly in closed output fields without failing the query when permitted by the selected contract; MUST NOT be coerced into permission, absence, or completeness. | None. |

### Epistemic Maturity Model
Every derived specification tracks empirical maturity in `props.maturity`:
1. `prose`: Normative 6-section specification text and closed schemas linted; no executed conformance vectors claimed.
2. `vectors`: Backed by executed positive, intended-negative, and forbidden-effect test suites (`CONF-*`) under `-race` and `go vet`.
3. `dual-impl`: Cross-verified across two independent implementations against the same conformance corpus.
4. `live-verified`: Qualified end-to-end against live operator inputs, custody boundaries, and target platforms.

No specification or fixture pass MAY claim a higher maturity tier than its executed evidence establishes.

## 4. Wire / CLI / Config / Registry Contract

- **Closed Schemas:** All v4, v5, company-v1, manifest, and query-view objects are strictly closed; unknown fields, duplicate keys, null values (except explicitly enumerated nullable output/document slots), YAML tags/aliases/merges (in v4/v5), and extra YAML documents MUST refuse.
- **Explicit Selectors:** All CLI entrypoints (`haligward-pulse`, compatibility `pulse`, `card-v4-validate`, `card-v4-convert`, `card-v4-check-change`) MUST require explicit flags for mode, paths, and exact `sha256:` byte pins where applicable. Missing selectors MUST refuse with exit `2` before opening any input file.
- **Safe Diagnostics:** Diagnostics MUST follow the closed format `RULE <rule_name>: <safe_location>\n` (or `<rule_name>` mapped to FORMAT v3.1 `R1`–`R16` in v3 validation mode). Diagnostics MUST NEVER echo raw input values, input-controlled mapping keys, filesystem paths, secrets, parser exception text, or stack traces.
- **Zero Silent Repair:** No reader MAY auto-strip unsupported fields, truncate overlong identifiers, invent missing host projects, normalize legacy logical keys, or fall back across schema versions or trust modes.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Single-UID Local Trust Limit:** The shipped local unsigned query mode (`--local-unsigned`) relies on an unverified local caller environment variable (`HALIGWARD_PULSE_AGENT`, with lower-precedence fallback `A2A_AGENT` and optional deprecated aliases). Any process running as the same OS UID can impersonate another valid member by setting that variable. Outputs MUST carry `caller.cryptographically_verified: false`, `caller.trust: "single-user local trust"`, and `known_limit: "caller not cryptographically verified; single-user local trust"`.
- **Byte-Integrity vs. Authority:** A verified SHA-256 content pin proves only that the read bytes matched the caller-supplied digest. It MUST NOT be treated as proof of provenance, canonicality, freshness, private-key possession, account registration, or execution authority.
- **Trusted OS Principals & Filesystem Ancestry:** Input readers enforce `getuid() == geteuid()`, regular owner-held files (<= 1 MiB), and nonsymlink ancestor directories owned by root or the invoking UID without group/world write bits. Root and same-UID writers remain trusted principals outside Pulse's threat boundary.
- **Rooted Containment:** Filesystem layout and publication operations MUST use a fixed Go toolchain (`>= 1.25.12` or `>= 1.26.5`) carrying the `os.Root` containment repair for CVE-2026-39822; trailing-separator escapes and symlink hops MUST refuse before destination access.
- **No Pretend Access Control:** Self-only or target-only query projection is a bounded disclosure contract, NOT filesystem isolation; any OS principal permitted to read the raw card file can read it directly.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

All derived specifications (`SPEC-002` through `SPEC-021`) and closed registries (`REG-001`) MUST ground epistemically on `AXIOM-001` (directly or transitively) and bind verifiable contracts to executable conformance suites (`CONF-001` through `CONF-005`) and dual-pinned tooling (`CAT-*`, `TECH-*`, `TOOL-*`, `SVC-*`).

| Axiom Rule | Derived Specifications | Executable Conformance Suites | Verification Gate |
| --- | --- | --- | --- |
| `HP-ROOT-001` | `SPEC-002`, `SPEC-004`, `SPEC-015`, `SPEC-020` | `CONF-001`, `CONF-004` | Secret/live-state negative controls + `go test -race ./...` |
| `HP-ROOT-002` | `SPEC-002`, `SPEC-004`, `SPEC-014`, `SPEC-017`, `SPEC-018` | `CONF-001`, `CONF-004`, `CONF-005` | Legacy/new tuple preservation + public point validation |
| `HP-ROOT-003` | `SPEC-003`, `SPEC-005`, `SPEC-007`, `SPEC-008`, `SPEC-010` | `CONF-001`, `CONF-002`, `CONF-003` | Exact rule/location/exit triple assertions + empty stdout on refusal |
| `HP-ROOT-004` | `SPEC-005`, `SPEC-006`, `SPEC-008`, `SPEC-009`, `SPEC-016`, `SPEC-021` | `CONF-001`, `CONF-002`, `CONF-003`, `CONF-004`, `CONF-005` | Static import/API admission scan + zero-write byte-inventory checks |
| `HP-ROOT-005` | `SPEC-003`, `SPEC-004`, `SPEC-012`, `SPEC-015`, `SPEC-016` | `CONF-001`, `CONF-003`, `CONF-004` | Cross-version schema refusal pairs (v3/v4/v5/company-v1) |
| `HP-ROOT-006` | `SPEC-017`, `SPEC-018`, `SPEC-019`, `SPEC-020`, `REG-001` | `CONF-005` (naming/boundary vectors); live gates remain `open` | Fail-closed refusal on unsupported selectors + open-input register |
