# Haligward Pulse — Unified Compiled Specification

- **Project ID:** `proj_xd5glidyhdre7dpgbkmv47uoum`
- **Board Sequence (`board_seq`):** `445`
- **Published Nodes:** `27` (`49` support edges)

## Table of Contents

- **1. Root Axioms (Foundational Invariants)**
  - [`AXIOM-001` — AXIOM-001: Haligward Pulse — Desired Facts, Stable Seats & Explicit Authority Boundaries](./specs/AXIOM-001.md) (`accepted`)
- **3. Normative Specifications (RFC 2119 / RFC 8174)**
  - [`SPEC-002` — SPEC-002: Product Cards, Stable Seats & Preservation Architecture](./specs/SPEC-002.md) (`accepted`)
  - [`SPEC-003` — SPEC-003: Product-Card v3.1 Source Reader & Explicit Compatibility](./specs/SPEC-003.md) (`accepted`)
  - [`SPEC-004` — SPEC-004: Closed product-card/v4 Format & Admission Premises](./specs/SPEC-004.md) (`accepted`)
  - [`SPEC-005` — SPEC-005: Read-Only Card Validator, Rooted Layout & Deterministic Diagnostics](./specs/SPEC-005.md) (`accepted`)
  - [`SPEC-006` — SPEC-006: Explicit v3-to-v4 Conversion & Atomic Destination Publication](./specs/SPEC-006.md) (`accepted`)
  - [`SPEC-007` — SPEC-007: Read-Only Pilot Change Checker & Exact Byte-for-Byte Rollback Verification](./specs/SPEC-007.md) (`accepted`)
  - [`SPEC-008` — SPEC-008: Explicit Local Unsigned Self Query & Trusted Input Custody](./specs/SPEC-008.md) (`accepted`)
  - [`SPEC-009` — SPEC-009: Legacy Declared Self Environment & Launch-Coordinate Boundary](./specs/SPEC-009.md) (`accepted`)
  - [`SPEC-010` — SPEC-010: Company Inventory (company-card/v1) & Explicit Pinned-Source Discovery](./specs/SPEC-010.md) (`accepted`)
  - [`SPEC-011` — SPEC-011: Caller-Relative One-Card Hierarchy (pulse-view/v3) & External-Parent Boundaries](./specs/SPEC-011.md) (`accepted`)
  - [`SPEC-012` — SPEC-012: Optional Paired Room Metadata & Declaration Preservation](./specs/SPEC-012.md) (`accepted`)
  - [`SPEC-013` — SPEC-013: Declared Directed DM Descriptors & Exact Room Routes (pulse-view/v4)](./specs/SPEC-013.md) (`accepted`)
  - [`SPEC-014` — SPEC-014: Canonical Public-Key Descriptors & Key-Purpose Separation](./specs/SPEC-014.md) (`accepted`)
  - [`SPEC-015` — SPEC-015: Product-Card v5 Human Membership & Declared Governance (pulse-view/v5)](./specs/SPEC-015.md) (`accepted`)
  - [`SPEC-016` — SPEC-016: Product-Card v5 Self & Bounded Target Environment Projections (pulse-view/v6, v7)](./specs/SPEC-016.md) (`accepted`)
  - [`SPEC-017` — SPEC-017: Full DNS & Compact Messaging Naming Contract and Deferred Resolver](./specs/SPEC-017.md) (`accepted`)
  - [`SPEC-018` — SPEC-018: Deferred Product Host, Public Identity-Key Registry & Cross-Operator Custody](./specs/SPEC-018.md) (`accepted`)
  - [`SPEC-019` — SPEC-019: Historical Signed-Caller Successor & Protected Source/Visibility Contract](./specs/SPEC-019.md) (`accepted`)
  - [`SPEC-020` — SPEC-020: Deferred Messaging/Launcher Integration & Per-Member Migration Gates](./specs/SPEC-020.md) (`accepted`)
  - [`SPEC-021` — SPEC-021: Skill Distribution, Reproducible Build Attribution & External Scratch Discipline](./specs/SPEC-021.md) (`accepted`)
- **5. SSOT Registries & Schemas**
  - [`REG-001` — REG-001: Closed Rule Registry, Open Inputs & Implementation/Adoption Boundary Register](./specs/REG-001.md) (`accepted`)
- **7. Executable Conformance Suites**
  - [`CONF-001` — CONF-001: V3/V4 Product-Card Conformance Corpus & Refusal Oracles](./specs/CONF-001.md) (`accepted`)
  - [`CONF-002` — CONF-002: Conversion, Atomic Publication & Pilot Change-Check Conformance Suite](./specs/CONF-002.md) (`accepted`)
  - [`CONF-003` — CONF-003: Pulse Local Query, Environment, Discovery, Hierarchy & Routes Conformance Suite](./specs/CONF-003.md) (`accepted`)
  - [`CONF-004` — CONF-004: Product-Card v5 Public Keys, Governance & Bounded Environment Conformance Suite](./specs/CONF-004.md) (`accepted`)
  - [`CONF-005` — CONF-005: Naming Vectors, Static Capability Admission & Build-Qualification Conformance Suite](./specs/CONF-005.md) (`accepted`)

---

## 1. Root Axioms (Foundational Invariants)

### AXIOM-001: Haligward Pulse — Desired Facts, Stable Seats & Explicit Authority Boundaries

- **Key:** `AXIOM-001` · **Type:** `axiom` · **State:** `accepted` · **Support:** `supported` · **Depth:** `0` · **Revision:** `r3` (`rev_242mwsvvj5zbkknackwp4x4mxq`)
- **Supports:** `SPEC-002`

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

---

## 3. Normative Specifications (RFC 2119 / RFC 8174)

### SPEC-002: Product Cards, Stable Seats & Preservation Architecture

- **Key:** `SPEC-002` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `1` · **Revision:** `r6` (`rev_sgz6l57dugnt6l5u5j3qgumq7m`)
- **Grounded On:** `AXIOM-001`
- **Supports:** `SPEC-003`, `SPEC-017`, `SPEC-018`, `SPEC-020`

## 1. Abstract, Scope & Non-Goals

Haligward Pulse defines a unified declarative architecture for product cards, immutable logical member seats, lossless versioned conversion, and bounded read-only organizational projections. A product card declares the desired team topology, project locations, profile selections, execution bindings, and communication routes of one product.

### Scope
- Core domain model separating Product, Project, Logical Member Seat, Execution Binding, Messaging Connection, Profile Selection, and Structural Topology.
- Preservation invariants across schema upgrades (`product-card/v3` -> `product-card/v4` -> `product-card/v5`), per-member identity cutovers, and rollbacks.
- Responsibility-level hierarchy model (`product` / `project` / `member`) and declared local/remote project placement.
- Separation of conversational agent seats, sessionless service seats, and human principal declarations (`SPEC-015`).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Messaging Transport & Account Provisioning (Out of Scope)** (e.g., Matrix homeserver or A2A messaging bridge): owns account registration, MXID reservation enforcement, room provisioning, federation JOINs, power levels, and message transport. Declaring a member or room in a product card MUST NOT create accounts, join rooms, or prove membership.
- **External Supervised Session Host & Runtime Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns process startup, session continuation, model execution, idle wakes, hook dispatch, and single-active-consumer custody. Product cards and Pulse queries MUST NOT launch or mutate sessions.
- **External Key Custody & Secret Store (Out of Scope)** (e.g., hardware KMS or OS Keychain): owns private keys, signing tokens, and bootstrap credentials. No secret, credential handle, or private key material MAY appear in a product card.
- **External Version-Control & Canonical Writer Custody (Out of Scope)** (e.g., Git hosting or repository custodian): owns canonical branch custody, commit signing, and snapshot distribution.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

### Core Terms
- **Logical Member Seat:** An immutable product-scoped participant identified by qualified key `<product-id>/<member-id>`. Survives story completion, model swaps, runtime changes, and host relocations.
- **Host Project (`host_project`):** The single local project within a product (with `location.path: "."`) that anchors `product-card.yaml` and product-scoped seats (such as the product `keeper`).
- **Execution Binding:** A named declaration mapping a seat to an `operator`, execution `host`, messaging `connection`, and `identity_domain`.
- **Profile Requirement vs. Selection:** `requirement` specifies compatible context and SemVer constraint; `selected` specifies the desired immutable `version`, `source_rev`, and `lock_sha256`. Selection is desired intent, NEVER proof of installation.
- **Responsibility Level:** Derived strictly from mechanical role/responsibility: `product` (`keeper`), `project` (`orchestrator`), `member` (all other roles). Display titles (`role` in v5) MUST NOT affect scope, level, or privilege.

### Rule Inventory
| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ARCH-001` | `decided` | Product cards MUST separate desired facts, profile requirements, and selected locks from observed runtime state; live session IDs, PIDs, active assignments, health status, and credential fields MUST be refused. |
| `HP-ARCH-002` | `decided` | Logical member keys (`product/member`) MUST remain stable across story assignments, runtime/model replacements, and host relocations; `lifecycle: on-demand` MUST represent a stable seat activated for assignments and parked afterward, NEVER an ephemeral per-story identity. |
| `HP-ARCH-003` | `decided` | Schema upgrades MUST be explicit, deterministic, and lossless: readers MUST identify the `schema` discriminator first and MUST NOT silently reinterpret or rewrite one schema version as another. |
| `HP-ARCH-004` | `decided` | Every product MUST designate one canonical `product-card.yaml` writer and revision history; conflicting snapshots MUST refuse rather than merge by timestamp. |
| `HP-ARCH-005` | `decided` | Project `location.kind` MUST distinguish `local` (card-relative path under an admitted root) from `remote` (operator, execution host, opaque project locator, optional remote checkout path); absent remote checkouts MUST NOT be treated as missing local paths. |
| `HP-ARCH-006` | `decided` | Sessionless service members (`role: service` in v4; `responsibility: service` in v5) MUST declare `scope: member`, `runtime.kind: none`, `context_mode: none`, and an explicit `result_route` (`a2a` or `parent-native`); conversational profiles, models, staffing, and agent session launches MUST be forbidden (`service_session_forbidden`). |
| `HP-ARCH-007` | `decided` | Reviewer members and reviewer staffing slots MUST enforce `context_mode: fresh` and `independent_of_producer: true` so review occurs without producer session history. |
| `HP-ARCH-008` | `decided` | Manager-owned `subscriptions.required` and member-owned `subscriptions.self` MUST remain separate ownership declarations preserving order and multiplicity; Spaces MUST NEVER appear in subscription selectors. |
| `HP-ARCH-009` | `open` | Cryptographic caller verification (`SPEC-019`), cross-operator key registry verification (`SPEC-018`), compact zone-wide naming resolution (`SPEC-017`), and live per-member runtime cutover (`SPEC-020`) MUST remain deferred and fail closed until their own contracts and custody inputs are independently admitted. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Entity Ownership & Relationship Graph
```mermaid
flowchart LR
  Product["Product (1 canonical card)"] --> HostProject["host_project (local path '.')"]
  Product --> Projects["Projects (local | remote)"]
  Product --> Connections["Connections (homeserver + server_name)"]
  Product --> Bindings["Bindings (operator, host, connection, identity_domain)"]
  Product --> Profiles["Profiles (requirement + selected lock)"]
  Product --> Members["Members (keeper | orchestrator | worker | service | human)"]
  Members -->|"parent (acyclic, <=64 hops)"| Members
  Members -->|"External parent"| External["External {product, member}"]
```

### Seat Lifecycle & Desired State Model
- `desired_state`: closed enum `{active, parked, retired}`. Desired state is declarative intent only; parked and retired seats remain representable in cards and query projections so historical ownership and rollback records are preserved.
- `lifecycle`: closed enum `{persistent, on-demand}`. Both describe stable seats.
- **Role / Scope / Parent Invariants:**
  - Exactly one local `keeper` per product: `scope: product`, `project: product.host_project`, `parent: External` (referencing an entry declared verbatim in `external_members` whose `product != product.id`).
  - Every `orchestrator`: `scope: project`, reports directly to the product `keeper`.
  - All other roles (`developer`, `tester`, `architect`, `reviewer`, `researcher`, `service`): `scope: member`, report directly to their project's declared manager (`project.orchestrator`, which is either that project's `orchestrator` in `member` mode or the product `keeper` in `keeper` mode with `orchestrator_ref`).
  - `external_members`: closed list of unique `{product, member}` pairs; MUST NOT name the card's own product. Unavailable external ancestors yield an explicit `Close` boundary (`external_unresolved`), NEVER a fabricated root.

### Three-Valued Verdict Semantics
- `Admit`: Complete card graph, closed object shapes, bounds, relations, and selected premises pass validation.
- `Refuse`: Any schema violation, forbidden live/credential field, cycle, dangling local reference, duplicate resolved identity, or missing premise rejects the entire document with zero partial output or mutation.
- `Close`: Declared external ancestors, remote locations, unverified external attestations/reservations (in local snapshot mode), and runtime observations (`unknown`) remain explicit boundaries that MUST NOT be elevated into permission or completeness.

## 4. Wire / CLI / Config / Registry Contract

### Canonical File & Schema Family
| Schema Discriminator | Role | Governing Specification |
| --- | --- | --- |
| `product-card/v3` | Legacy source format (v3.1) | `SPEC-003`, `SPEC-012` |
| `product-card/v4` | Complete closed mixed-identity & service format | `SPEC-004`, `SPEC-005`, `SPEC-006`, `SPEC-007`, `SPEC-012` |
| `product-card/v5` | Closed governance, human membership & v5 environment format | `SPEC-014`, `SPEC-015`, `SPEC-016` |
| `company-card/v1` | Company-level product inventory format | `SPEC-010` |

### Canonical Primary Role Codes
| Role | Mechanical Code | Default Scope |
| --- | --- | --- |
| `keeper` | `keeper` | `product` |
| `orchestrator` | `orch` | `project` |
| `developer` | `dev` | `member` |
| `tester` | `tester` | `member` |
| `architect` | `arch` | `member` |
| `reviewer` | `reviewer` | `member` |
| `researcher` | `researcher` | `member` |
| `service` | `service` | `member` |

### Universal Architectural Bounds
- Maximum raw card size: `1 MiB` (`1048576` bytes).
- Maximum projects: `1,000`; maximum members: `10,000`.
- Maximum container nesting depth: `32` (root mapping = level `1`).
- Maximum traversed superior reporting hops: `64`.
- All filesystem paths in cards MUST be nonempty relative paths without leading `/`, `~`, NUL, or control characters; traversal is bounded by an explicitly admitted root.

### Architectural Refusal Classes
- `live_state_forbidden`, `credential_field_forbidden`, `secret_value_forbidden`: Reject runtime state or credentials inside declarations.
- `scope_role`, `reporting_line`, `reporting_cycle`, `superior_hop_limit`, `host_project_anchor`, `external_self_product`: Enforce structural graph invariants.
- `reviewer_independence`, `staffing_manager_only`, `service_runtime_forbidden`, `service_session_forbidden`: Enforce role/service boundaries.
- `duplicate_member`, `duplicate_project`, `duplicate_external`, `duplicate_resolved_identity`: Enforce uniqueness across seats, projects, and chat accounts.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Declaration != Authority:** Accepting a card schema, converting a card, or querying a projection NEVER authorizes account registration, room JOIN/power changes, profile installation, credential access, or agent session launch.
- **Provenance vs. Byte Integrity:** A handoff carrying `(locator, revision, sha256)` verifies exact bytes only; canonical writer authority and review approval are enforced by the external VCS/custody system (Out of Scope).
- **Operational State Isolation:** Seven-stage per-member migration state (`Prepared` through `Retired`), operational receipts, secret-store handles, and live task leases MUST live exclusively in external native operational systems (Out of Scope), NEVER inside `product-card.yaml`.
- **No Implicit Network or Local Discovery:** Readers MUST NOT fetch remote repositories, probe remote hosts, scan sibling directories, or create dummy local checkouts to make validation succeed.
- **Privacy Preservation:** Product privacy and repository access control belong to the owning product; public-key or card format standardization MUST NOT require making private product repositories public.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Architectural Invariant | Implementing Specs | Conformance Suites | Required Positive & Negative Controls |
| --- | --- | --- | --- |
| Desired vs. observed separation (`HP-ARCH-001`) | `SPEC-004`, `SPEC-015` | `CONF-001`, `CONF-004` | Valid locks/states vs. `live_state_forbidden`, `credential_field_forbidden`, `secret_value_forbidden` |
| Stable seat & mixed-identity preservation (`HP-ARCH-002`, `HP-ARCH-003`) | `SPEC-003`, `SPEC-004`, `SPEC-006`, `SPEC-007` | `CONF-001`, `CONF-002` | Before-cutover, pilot-only, rollback exact maps vs. non-pilot mutation & legacy-source mismatch |
| Local vs. remote project locations (`HP-ARCH-005`) | `SPEC-004`, `SPEC-005` | `CONF-001` | Local sibling + remote project accepted vs. absolute, tilde-home, root-escape, or symlink-escape refusals |
| Service seat isolation (`HP-ARCH-006`) | `SPEC-004`, `SPEC-005`, `SPEC-015` | `CONF-001`, `CONF-004` | Zero-selector `a2a` & `parent-native` services vs. `service_runtime_forbidden`, `service_selector_policy_required`, `service_profile_forbidden`; runtime `service_session_forbidden` remains external launcher gate |
| Reviewer independence & subscription ownership (`HP-ARCH-007`, `HP-ARCH-008`) | `SPEC-004`, `SPEC-006` | `CONF-001`, `CONF-002` | Fresh independent reviewer + preserved repeated `required`/`self` selectors vs. `reviewer_independence` and `conversion_selector_ownership_preservation` |
| Deferred contracts fail closed (`HP-ARCH-009`) | `SPEC-017`–`SPEC-020`, `REG-001` | `CONF-005` (boundary vectors) | Unsupported schema/flags refuse before file access; live integration/migration remains unverified (`prose` maturity) |

---

### SPEC-003: Product-Card v3.1 Source Reader & Explicit Compatibility

- **Key:** `SPEC-003` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `2` · **Revision:** `r5` (`rev_m2usfigmjqdy77aemmppgmzjj4`)
- **Grounded On:** `SPEC-002`
- **Supports:** `CONF-001`, `SPEC-004`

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

---

### SPEC-004: Closed product-card/v4 Format & Admission Premises

- **Key:** `SPEC-004` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `3` · **Revision:** `r5` (`rev_qo7oupeecjrxuxp2ohcq3a57ju`)
- **Grounded On:** `SPEC-003`
- **Supports:** `CONF-001`, `SPEC-005`, `SPEC-012`, `SPEC-014`, `SPEC-015`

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

---

### SPEC-005: Read-Only Card Validator, Rooted Layout & Deterministic Diagnostics

- **Key:** `SPEC-005` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `5` · **Revision:** `r5` (`rev_6uewqwihdwurfkzkblelgxy4ee`)
- **Grounded On:** `CONF-001`, `SPEC-004`
- **Supports:** `SPEC-006`, `SPEC-008`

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

---

### SPEC-006: Explicit v3-to-v4 Conversion & Atomic Destination Publication

- **Key:** `SPEC-006` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `6` · **Revision:** `r5` (`rev_57huhpyapfs6yl56edv2k3up44`)
- **Grounded On:** `SPEC-005`
- **Supports:** `CONF-002`, `SPEC-007`

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for explicit, deterministic, lossless conversion from `product-card/v3` (`SPEC-003`) to `product-card/v4` (`SPEC-004`) via pure transformation (`internal/cardv4.Convert`) and atomic destination publication (`internal/cardpublish` and `cmd/card-v4-convert`).

### Scope
- Pure deterministic conversion from one explicitly supplied `product-card/v3` document and closed `ConversionInputs` premises to canonical JSON (`product-card/v4`, valid YAML subset).
- Strict preservation verification (self-validation, round-trip reparse, and independent `VerifyConversionPreservation` check) before returning any bytes.
- Atomic destination publication through native `os.Root` using exclusive mode-`0600` temporary files, full write verification, file fsync, atomic rename, and parent-directory fsync.
- Exhaustive exit codes (`0`, `1`, `2`, `3`) and deterministic refusal codes for every pre-rename, post-rename, and cleanup fault state.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Messaging Transport & Account Provisioning (Out of Scope)** (e.g., Matrix homeserver or A2A bridge): conversion MUST NOT register accounts, probe accounts, join rooms, or alter subscriptions on any server.
- **External Supervised Session Host & Runtime Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): conversion MUST NOT start, stop, or reconfigure any running agent or service.
- **External Per-Member Cutover & Rollback Execution (Out of Scope)** (`SPEC-007`, `SPEC-020`): conversion preserves EVERY existing chat member as `legacy-exact`; it never executes per-member cutover or live card replacement automatically.
- **External Storage Hardware & Filesystem Durability Guarantees (Out of Scope)**: directory fsync completion reports OS kernel acknowledgment only; hardware cache volatility and uncatchable power loss remain external.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONV-001` | `decided` | `card-v4-convert` MUST require all four explicit flags (`--root`, `--source`, `--inputs`, `--destination`); it MUST NOT discover cards ambiently, overwrite `--source` in place, or read/adopt leftover temporary files. |
| `HP-CONV-002` | `decided` | Pure conversion (`internal/cardv4.Convert`) MUST validate the source under `SPEC-003`, verify `source_sha256` over raw pre-expansion bytes, expand v3 aliases/merges, construct the complete v4 card, validate the v4 output against raw source bytes and reservations, reparse serialized JSON bytes, and pass `VerifyConversionPreservation` BEFORE returning any bytes. |
| `HP-CONV-003` | `decided` | Every existing chat member in the v3 source MUST convert to `identity.scheme: "legacy-exact"` with `mxid` independently re-derived from source binding/prefix/id/server and `source_ref` pinning the raw v3 source bytes; inherited default bindings MUST be materialized explicitly; `identity_prefix` MUST be removed from v4 target bindings while retained in the pinned source. |
| `HP-CONV-004` | `decided` | Non-chat members MUST receive ONLY explicitly supplied `prospective_nonchat_choices` backed by `reviewed_reservation_premises`; conversion MUST NEVER allocate a star or invent a missing premise. Non-portable legacy logical member IDs MUST be preserved verbatim and attested via `logical_source_ref`. |
| `HP-CONV-005` | `decided` | Unsupported v3 extension keys (including `pulse` unless authored under the separate v5 lossless ledger in `SPEC-016`) MUST refuse (`conversion_extension_unsupported`) rather than be silently dropped. Optional `station`, `rooms` (`SPEC-012`), `required`/`self` selector order and multiplicity, `staffing`, `profile` locks, and resolved relative path targets MUST be preserved losslessly. |
| `HP-CONV-006` | `decided` | Serialized output MUST be canonical UTF-8 JSON with sorted mapping keys, 2-space indentation, preserved sequence order, exact string values, and exactly one trailing newline (`\n`). |
| `HP-CONV-007` | `decided` | Atomic publication MUST open the admitted destination directory via native `os.Root`, reject source inode aliasing (`publication_source_alias`), destination symlinks/non-regular types (`publication_destination_type`), and existing temp files (`publication_leftover_temp`), create `.card-v4-convert-<destination-basename>.tmp` (`O_CREATE|O_EXCL`, mode `0600`), write all bytes, fsync file, close, atomically rename over destination, and fsync the pinned destination directory. |
| `HP-CONV-008` | `decided` | If directory fsync fails AFTER atomic rename succeeds, the publisher MUST return `Published=true, Durable=false` and the CLI MUST exit `3` with `RULE publication_complete_durability_unconfirmed: $` so operators inspect rather than blindly retry. |
| `HP-CONV-009` | `decided` | Fault injection hooks in `internal/cardpublish` MUST remain unexported Go test seams; production CLI entrypoints MUST ALWAYS bind native OS operations with zero fault flags, environment switches, or build tags. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Atomic Publication State Machine
```mermaid
stateDiagram-v2
  [*] --> ValidateInputs
  ValidateInputs --> PureConvert: root/source/inputs admitted
  ValidateInputs --> RefusedExit1or2: invalid flags/source/base
  PureConvert --> OpenDestRoot: v4 bytes validated & preserved
  PureConvert --> RefusedExit1or2: conversion/preservation failed
  OpenDestRoot --> CreateExclTemp: no alias, no symlink, no leftover temp
  OpenDestRoot --> RefusedExit1: alias/symlink/leftover_temp
  CreateExclTemp --> WriteAndSyncTemp: 0600 O_EXCL created
  WriteAndSyncTemp --> CleanupTemp: write/sync/close error
  CleanupTemp --> RefusedExit1: unlink ok (or publication_cleanup_failed)
  WriteAndSyncTemp --> AtomicRename: file fsync + close ok
  AtomicRename --> CleanupTemp: rename error (destination untouched)
  AtomicRename --> DirFsync: COMMIT POINT (destination replaced)
  DirFsync --> AdmittedExit0: dir fsync ok ("converted")
  DirFsync --> UnconfirmedExit3: dir fsync error (Published=true, Durable=false)
```

### Verdict Semantics
- `Admit` (exit `0`): Complete validated bytes durably renamed and directory-fsynced at `--destination`; stdout prints `"converted\n"`, stderr empty.
- `Refuse` (exit `1` contract/publication error; exit `2` usage/parse/read/inputs shape error): stdout empty, stderr `RULE <name>: <safe_location>\n`. Pre-rename failures preserve both source and prior destination and remove the owned temp (or emit `publication_cleanup_failed` if temp removal fails).
- `Close` / Post-Commit Durability Unconfirmed (exit `3`): Complete destination IS published (`Published=true`), crash durability is unconfirmed (`Durable=false`), stderr emits `RULE publication_complete_durability_unconfirmed: $\n`, stdout empty. Blind retry or rollback MUST NOT be assumed safe.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
card-v4-convert --root <ABS_DIR> --source <REL_PATH> --inputs <INPUTS_JSON> --destination <REL_PATH>
```
- `--source` and `--destination` MUST be relative to `--root`; CLI verifies that each parent coordinate matches `source_card_root` and `target_card_root` relative to `admitted_root` (else `conversion_source_base_mismatch` / `conversion_destination_base_mismatch`).

### Closed `ConversionInputs` JSON Schema
All operational keys are exact and **case-sensitive** (case-folded variants, including beside canonical keys, refuse `conversion_inputs_invalid` before conversion). Non-operational top-level fixture observation keys are ignored and cannot supply operational values.
| Key | Required | Type / Semantics |
| --- | --- | --- |
| `source_revision` | REQUIRED | `revision` string (`1`–`200` ASCII `[A-Za-z0-9._:/-]`). |
| `source_sha256` | REQUIRED | `sha256` (`64` lowercase hex) matching raw `--source` bytes BEFORE YAML alias expansion. |
| `host_project` | REQUIRED | Slug of an existing local project in the v3 source that resolves to `target_card_root` (`location.path: "."`). |
| `source_card_root` | REQUIRED | Canonical coordinate path of source card directory under `admitted_root`. |
| `target_card_root` | REQUIRED | Canonical coordinate path of destination card directory under `admitted_root`. |
| `admitted_root` | REQUIRED | Canonical logical/physical root prefix shared by source and target bases. |
| `external_parent_mapping` | REQUIRED (when external parents exist) | Map `<legacy_external_id> -> {"product": "<slug>", "member": "<logical-id>"}`. Missing entry refuses `conversion_external_mapping_required`. |
| `additional_connections` | OPTIONAL | Additional closed `Connection` map declarations. |
| `additional_bindings` | OPTIONAL | Additional closed `Binding` map declarations. |
| `prospective_nonchat_choices` | REQUIRED (for non-chat members) | Map `<member_id> -> {"binding": "<key>", "star": "<slug>"}`. |
| `reviewed_reservation_premises` | REQUIRED (for `domain-star-v1` members) | List of closed `{holder, domain, product, primary_role, star}` objects (all nonempty strings, case-sensitive keys). |
| `project_locations` | OPTIONAL | Confirms equivalent local placement; changed local/remote disposition refuses `conversion_location_disposition_required`. |

### Deterministic Refusal Codes
- **CLI / Inputs (exit `2` or `1`):** `usage`, `conversion_inputs_missing`, `conversion_inputs_unreadable`, `conversion_inputs_invalid`, `conversion_source_base_mismatch`, `conversion_destination_base_mismatch`, `publication_root_unreadable`, `source_unreadable`, `source_digest_mismatch`.
- **Conversion & Preservation (exit `1`):** `conversion_host_project`, `conversion_external_mapping_required`, `conversion_extension_unsupported`, `conversion_location_disposition_required`, `conversion_interrupted`, `conversion_product_preservation`, `conversion_connection_preservation`, `conversion_binding_preservation`, `conversion_external_preservation`, `conversion_project_preservation`, `conversion_member_preservation`, `conversion_identity_preservation`, `conversion_path_preservation`, `conversion_profile_selection_preservation`, `conversion_selector_ownership_preservation`, `conversion_required_selectors_preservation`, `conversion_source_pin_preservation`, `conversion_station_preservation`.
- **Atomic Publication (exit `1`, except exit `3` on unconfirmed durability):** `publication_inputs`, `publication_root_escape_or_unreadable`, `publication_directory_unreadable`, `publication_source_alias`, `publication_destination_unreadable`, `publication_destination_type`, `publication_leftover_temp`, `publication_temp_create`, `publication_write`, `publication_temp_sync`, `publication_close`, `publication_rename`, `publication_cleanup_failed`, `publication_durability_unconfirmed` / `publication_complete_durability_unconfirmed` (exit `3`).

## 5. Honest Threat Model, Security & Access Control Invariants

- **Inode Aliasing & Symlink Defense:** Publication verifies source and destination do not share an inode (`publication_source_alias`), refuses destination symlinks or non-regular files (`publication_destination_type`), and refuses any pre-existing `.card-v4-convert-<basename>.tmp` including a symlink (`publication_leftover_temp`) rather than unlinking or adopting it.
- **Root Containment:** Uses native `os.Root` (`Go >= 1.25.12` / `>= 1.26.5`, CVE-2026-39822) so destination directory escapes and trailing-separator tricks fail closed before creating any file.
- **Exclusive Custody Premise:** The caller admitting `--root` remains responsible for exclusive write custody of that tree during conversion; `os.Root` prevents escape outside the root but does not freeze concurrent same-UID writers inside the directory.
- **Zero External Effects:** Production packages are statically verified to contain zero network, subprocess, registration, or credential-store APIs; filesystem writes occur exclusively inside `internal/cardpublish`.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| Lossless v3->v4 conversion & preservation (`HP-CONV-002`–`006`) | `CONF-001`, `CONF-002` | `internal/cardv4/conversion_test.go`, `conversion_vectors_test.go`, `cmd/card-v4-convert/main_test.go` | Byte-exact JSON match against fixture outputs; interrupted-member & registration-tripwire vectors pass |
| Atomic publication & fault matrix (`HP-CONV-007`–`009`) | `CONF-002` | `internal/cardpublish/publication_test.go`, `boundary_test.go` | Write, short-write, file-fsync, close, rename, dir-fsync (exit 3), cleanup-failure, leftover-temp, aliasing, and trailing-separator tests pass under `-race` |
| Static capability admission (`HP-CONV-009`) | `CONF-002`, `CONF-005` | `internal/cardv4/effects_test.go`, `internal/cardpublish/boundary_test.go`, `internal/cardv4/registration_boundary_test.go` | Zero forbidden imports/fault flags; known-violation controls fail as expected |

---

### SPEC-007: Read-Only Pilot Change Checker & Exact Byte-for-Byte Rollback Verification

- **Key:** `SPEC-007` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `7` · **Revision:** `r5` (`rev_wtmoqlzxmtv2lzmqqnxs44gjzm`)
- **Grounded On:** `SPEC-006`
- **Supports:** `CONF-002`, `SPEC-020`

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for `card-v4-check-change` (CLI) and `internal/cardv4.CheckChange` (pure Go API): a read-only preparation verifier that validates three caller-pinned `product-card/v4` snapshots (`prior`, `candidate`, and `rollback`), enforces that `candidate` modifies ONLY the permitted per-member cutover fields of one named `--pilot` member, and proves that `rollback` is byte-for-byte identical to `prior`.

### Scope
- Closed CLI interface requiring all 10 explicit flags with zero ambient discovery or environment fallback.
- Rooted read-only admission of prior, candidate, rollback, source manifest, and reservation files via native `os.Root` (`<= 1 MiB` per file).
- Strict three-snapshot evaluation order (`$[0]` prior, `$[1]` candidate, `$[2]` rollback), pilot delta enforcement (`VerifyPilotPreservation`), and byte-exact rollback comparison (`rollback_bytes_mismatch`).
- Safe diagnostic formatting and exit codes (`0`, `1`, `2`).

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Per-Member Cutover & Rollback Execution (Out of Scope)** (`SPEC-020`): a passing `change-valid` receipt proves ONLY desired-card validity and byte-exact rollback equivalence; it MUST NOT perform card publication, registration, consumer stop/start, session restart, or live rollback.
- **External Version-Control & Custodian Handoff (Out of Scope)** (e.g., Git host or card custodian): supplies authorized snapshots and expected SHA-256 digests; a matching caller-supplied hash proves byte integrity only, NOT Git commit provenance or canonical approval.
- **External Messaging Transport & Account Registry (Out of Scope)** (e.g., Matrix homeserver or A2A bridge): no account check, room JOIN, or subscription sync occurs.
- **External Supervised Session Host (Out of Scope)** (e.g., Haligward Sanctuary): runtime enforcement of `service_session_forbidden` and single-active-consumer custody remain outside this verifier.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CHG-001` | `decided` | `card-v4-check-change` MUST remain strictly read-only with zero writes, zero network/subprocess APIs, zero fault flags, zero ambient discovery, and zero environment variable fallbacks; ALL ten CLI flags are REQUIRED. |
| `HP-CHG-002` | `decided` | All file arguments except `--root` MUST be relative to `--root` and opened via native `os.Root`; source-manifest entries MUST be relative to and confined within the manifest's directory; each file MUST be regular and `<= 1 MiB`; escapes and non-regular files MUST refuse. |
| `HP-CHG-003` | `decided` | `CheckChange` MUST validate `prior` (`$[0]`), `candidate` (`$[1]`), and `rollback` (`$[2]`) strictly in that order: byte budget, required 64-lowercase-hex SHA-256 format, exact raw digest match (`snapshot_digest_mismatch`), and complete `product-card/v4` validation against supplied raw legacy bytes and reservations. `Options.Version` MUST NOT select v3 interpretation. |
| `HP-CHG-004` | `decided` | After all three snapshots pass full v4 validation, `VerifyPilotPreservation` MUST verify that `--pilot` (`<product>/<member>`) exists in `prior` and `candidate` (`pilot_member_missing`) and that ONLY the pilot member's `identity`, `binding`, and associated desired `a2a` fields differ between `prior` and `candidate`. |
| `HP-CHG-005` | `decided` | Every non-pilot member, every project, product metadata, `profiles`, `external_members`, logical source pins (`logical_source_ref`), `station`, `runtime`, `profile`, `desired_state`, `lifecycle`, `capabilities`, list ordering, and all non-pilot selectors MUST remain equal (`nonpilot_preservation`); old connections/bindings MAY remain while still referenced. |
| `HP-CHG-006` | `decided` | `rollback` bytes MUST equal `prior` bytes **byte-for-byte** (`bytes.Equal(prior, rollback)`). Semantically equivalent YAML/JSON with altered whitespace, key ordering, schema downgrade, or a copy of `candidate` MUST refuse with `rollback_bytes_mismatch`. |
| `HP-CHG-007` | `decided` | An unchanged candidate (`candidate == prior`) MAY pass `change-valid`, and passing MUST NOT be interpreted as proof that a live cutover occurred. |
| `HP-CHG-008` | `decided` | Metadata files (`--source-manifest` and `--reservations`) MUST use the bounded duplicate-free YAML/JSON mapping parser with exact case-sensitive required keys and zero unknown entry keys; non-operational top-level observation fields are ignored. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Deterministic Evaluation Pipeline
1. **CLI Usage & Rooted Read Admission (exit `2`):** Verify all 10 required flags present and non-duplicate; open `--root` with `os.OpenRoot`; read `prior`, `candidate`, `rollback`, `--source-manifest` (and its manifest-rooted `source_pins` files with exact SHA-256 check), and `--reservations` (`<= 1 MiB` each, regular files only).
2. **Snapshot 0 (`prior`, location prefix `$[0]`):** Verify byte budget, lowercase 64-hex `--prior-sha256`, actual digest (`snapshot_digest_mismatch`), and complete v4 validation (`SPEC-004`, `SPEC-005`).
3. **Snapshot 1 (`candidate`, location prefix `$[1]`):** Verify byte budget, lowercase 64-hex `--candidate-sha256`, actual digest (`snapshot_digest_mismatch`), and complete v4 validation.
4. **Snapshot 2 (`rollback`, location prefix `$[2]`):** Verify byte budget, lowercase 64-hex `--rollback-sha256`, actual digest (`snapshot_digest_mismatch`), and complete v4 validation.
5. **Pilot Preservation Comparison (card-relative locations, exit `1`):** Run `VerifyPilotPreservation(prior, candidate, pilot)` verifying exact pilot existence and zero non-pilot or disallowed pilot-field mutation (`pilot_member_missing`, `nonpilot_preservation`).
6. **Exact Rollback Byte Comparison (exit `1`):** Assert `bytes.Equal(priorBytes, rollbackBytes)`; mismatch refuses `RULE rollback_bytes_mismatch: $[2]`.

### Verdict Semantics
- `Admit` (exit `0`): All stages pass; stdout prints exactly `"change-valid\n"`, stderr empty.
- `Refuse` (exit `1` contract/pin/preservation/rollback refusal; exit `2` usage/malformed input/read/metadata shape failure): stdout empty; stderr emits exactly one `RULE <name>: <safe_location>\n` line with zero raw values, file paths, or partial card content.
- `Close`: Not applicable to `change-valid` receipt itself; external runtime readiness and custody remain outside this tool's visibility.

## 4. Wire / CLI / Config / Registry Contract

### Exhaustive Required CLI Flags (All 10 Required)
```text
card-v4-check-change \
  --root <ABS_ADMITTED_ROOT> \
  --prior <REL_PRIOR_PATH> --prior-sha256 <64HEX> \
  --candidate <REL_CANDIDATE_PATH> --candidate-sha256 <64HEX> \
  --rollback <REL_ROLLBACK_PATH> --rollback-sha256 <64HEX> \
  --pilot <PRODUCT/MEMBER> \
  --source-manifest <REL_MANIFEST_PATH> \
  --reservations <REL_RESERVATIONS_PATH>
```

### Refusal Codes & Diagnostic Locations
| Rule Code | Exit | Location Form | Condition |
| --- | --- | --- | --- |
| `usage` | `2` | `$` | Missing, empty, duplicate, or unknown CLI flag. |
| `input_root_unreadable` | `2` | `$` | `--root` cannot be opened via `os.OpenRoot`. |
| `snapshot_unreadable` | `2` | `$[0]` / `$[1]` / `$[2]` | Snapshot escapes `--root`, is non-regular, exceeds `1 MiB`, or cannot be read. |
| `source_manifest_unreadable` / `source_manifest_invalid` / `source_path_escape` / `source_unreadable` / `source_invalid` / `source_digest_mismatch` | `2` / `1` | Manifest-indexed | Invalid/escaping/mismatched `--source-manifest` or source pin file. |
| `reservations_invalid` | `2` | Reservations-indexed | Invalid/unknown/case-variant keys or empty values in `--reservations`. |
| `snapshot_digest_mismatch` | `1` | `$[0]` / `$[1]` / `$[2]` | Supplied `--*-sha256` fails 64-lowercase-hex check or disagrees with actual file bytes. |
| `<v4 rule>` | `1` / `2` | `$[0].<path>` / `$[1].<path>` / `$[2].<path>` | Any `SPEC-004`/`SPEC-005` rule failure inside prior, candidate, or rollback. |
| `pilot_member_missing` | `1` | `$.members` | `--pilot` qualified key not found in `prior` or `candidate`. |
| `nonpilot_preservation` | `1` | Card-relative (e.g. `$.members[2]`) | Any non-pilot member or disallowed field (e.g., `logical_source_ref`, `station`, `profile`, `runtime`, `desired_state`, project, product) differs between `prior` and `candidate`. |
| `rollback_bytes_mismatch` | `1` | `$[2]` | `rollback` bytes are not byte-for-byte equal to `prior` bytes (even if parsed structures are equivalent). |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Exclusive Custodian Tree Premise:** `os.Root` confines reads within `--root` (with CVE-2026-39822 fixed toolchain `Go >= 1.25.12`), but does NOT freeze mutable files against concurrent same-UID replacement; the custodian MUST maintain exclusive write custody of the snapshot tree during verification.
- **No Authority From Digest Match:** Matching `--prior-sha256` / `--candidate-sha256` / `--rollback-sha256` proves byte consistency against caller-supplied pins only, NEVER repository commit authenticity or custodian approval.
- **Byte-Exact Rollback Discipline:** Requiring exact byte equality (not structural equality) guarantees that rollback restores exact digests, comments/formatting, and SHA-256 content pins referenced by downstream consumers (`SPEC-008`–`SPEC-016`) without breaking pinned snapshot hashes.
- **Zero Side Effects:** Production code passes the same static import/API admission scan denying writes, network, subprocesses, and fault hooks, verified by inert known-violation controls.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| Three-snapshot digest & v4 validation (`HP-CHG-003`) | `CONF-002` | `internal/cardv4/change_test.go` (`TestCheckChange*`) | `$[0]`/`$[1]`/`$[2]` exact locations, v3 rejection, digest mismatch refusals |
| Pilot-only delta & non-pilot preservation (`HP-CHG-004`, `HP-CHG-005`) | `CONF-001`, `CONF-002` | `mixed-nonpilot-preservation`, `internal/cardv4/change_test.go` | Valid pilot cutover passes; non-pilot edit or disallowed pilot field refuses `nonpilot_preservation` |
| Byte-exact rollback (`HP-CHG-006`) | `CONF-002` | `internal/cardv4/change_test.go`, `cmd/card-v4-check-change/main_test.go` | Equivalent-whitespace rollback refuses `rollback_bytes_mismatch`; exact prior passes |
| CLI rooted reads, metadata & static admission (`HP-CHG-001`, `HP-CHG-002`, `HP-CHG-008`) | `CONF-002`, `CONF-005` | `cmd/card-v4-check-change/main_test.go` (`TestCLIChange*`), `internal/cardv4/effects_test.go` | Zero file modifications, zero forbidden imports, `-race` + `go vet` green |

---

### SPEC-008: Explicit Local Unsigned Self Query & Trusted Input Custody

- **Key:** `SPEC-008` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `6` · **Revision:** `r5` (`rev_pzgp535pjk6xzandyp43yhqsry`)
- **Grounded On:** `SPEC-005`
- **Supports:** `CONF-003`, `SPEC-009`, `SPEC-011`, `SPEC-019`, `SPEC-021`

## 1. Abstract, Scope & Non-Goals

This specification defines the normative baseline contract for `haligward-pulse me --local-unsigned` (compatibility binary `pulse`): a strictly read-only, single-card, self-only local query that validates one explicitly pinned `product-card/v3` or `product-card/v4` snapshot under strict filesystem and UID trust checks and emits a closed `pulse-view/v1` JSON document.

### Scope
- CLI entrypoint (`cmd/haligward-pulse`, compatibility `cmd/pulse`), explicit mode/flag grammar, and exit code contract (`0`/`1`/`2`).
- Unverified local caller context resolution (`HALIGWARD_PULSE_AGENT` primary, lower-precedence generic fallback `A2A_AGENT`, plus optional deprecated pre-rebrand compatibility aliases between them).
- Single-UID trust boundary and strict nonsymlink, owner-held, non-group/world-writable filesystem ancestry verification.
- Complete closed `pulse-view/v1` JSON output schema, v3 vs. v4 local-snapshot validation semantics, and safe refusal codes.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Cryptographic Caller Attestation & Visibility Policy (Out of Scope)** (`SPEC-019`): `--local-unsigned` does NOT verify signatures, caller certificates, or host-configured signer lists; signed-caller flags MUST refuse (`usage`).
- **External Messaging Transport & Account Registry (Out of Scope)** (e.g., Matrix homeserver or A2A bridge): Pulse MUST NOT look up accounts, verify registration, probe rooms, or deduplicate message events.
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary): Pulse MUST NOT launch sessions, read home directories, inspect runtime PIDs, or grant operational authority.
- **External Secret Store & Key Custody (Out of Scope)** (e.g., OS Keychain or hardware KMS): Pulse MUST NOT access credential stores or signing keys.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-SELF-001` | `decided` | Invocation MUST require explicit subcommand `me`, explicit mode `--local-unsigned`, explicit `--card <ABS_PATH>`, explicit `--revision sha256:<64HEX>`, and explicit `--format json`. Omitting `--local-unsigned` MUST NOT fall back to unsigned mode; unknown, duplicate, or unsupported flags MUST refuse `usage` (exit `2`) before opening any file. |
| `HP-SELF-002` | `decided` | Caller context MUST be taken from the first non-empty value in `HALIGWARD_PULSE_AGENT` -> (optional deprecated compatibility aliases) -> `A2A_AGENT`. It MUST be compared verbatim as a bare localpart against each chat-admitted member's derived localpart; exactly ONE match in the card is REQUIRED (else `caller_context`, `caller_unknown`, or `caller_ambiguous`). Non-chat members MUST NOT match; full MXIDs (`@user:host`) MUST refuse `caller_context`. |
| `HP-SELF-003` | `decided` | Before reading bytes, the reader MUST enforce: `os.Getuid() == os.Geteuid()`; `--card` is an absolute, clean path (`filepath.Clean(p) == p`); every ancestor directory from `/` to the parent is a nonsymlink directory owned by `root` (`0`) or the invoking UID with mode bits `mode & 0o022 == 0` (no group/world write); and the target is a nonsymlink regular file owned by the invoking UID with `mode & 0o022 == 0` and size `<= 1 MiB` (`input_path`, `input_trust`, `input_limit`, `input_unreadable`). Opened fd metadata MUST be re-verified (`fstat`) before bounded read. |
| `HP-SELF-004` | `decided` | Exact raw file bytes MUST match the lowercase 64-hex SHA-256 digest in `--revision sha256:<64HEX>` (`source_digest`), and the COMPLETE card graph MUST pass full validation (`SPEC-003` for v3, `SPEC-004` local-declarations-only for v4) BEFORE any projection is emitted (`card_invalid`). `product-card/v5` and `company-card/v1` MUST refuse (`unsupported_schema`) on the default view. |
| `HP-SELF-005` | `decided` | Every output document MUST explicitly declare `mode: "local-unsigned"`, `caller.cryptographically_verified: false`, `caller.trust: "single-user local trust"`, `known_limit: "caller not cryptographically verified; single-user local trust"`, `source.freshness: "unknown"`, `source.observed_at: null`, and all `observations.*` states as `"unknown"`. |
| `HP-SELF-006` | `decided` | Default self-only projection (`pulse-view/v1`) MUST withhold other members, project managers, parent/result/escalation routes, subscriptions, and profile filesystem paths; `peers`, `direct_reports`, `descendants`, and `superiors` MUST be empty arrays `[]`, and `hierarchy_status` MUST be `"self-only; hierarchy not disclosed"`. |
| `HP-SELF-007` | `decided` | For v4 local snapshots, `source.validation` MUST equal `"local declarations only; source attestations and star reservations unverified"`; for v3 snapshots, `source.validation` MUST be omitted. A v3 member without a declared project (e.g. a v3 keeper) MUST emit `self.project: null`, `self.project_state: "undeclared"`, and `projects: []` without inventing a host project. |
| `HP-SELF-008` | `decided` | The complete JSON output plus trailing newline MUST be buffered in memory before writing to stdout. Refusals exit `1` (query/trust/card/caller) or `2` (usage) with empty stdout and exactly `RULE <name>: $\n` on stderr. A transport write error while flushing stdout emits `RULE output_write: $\n` (exit `1`) as a distinct transport failure. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Public CLI Evaluation Order
1. Parse & validate CLI flags (`usage`, exit `2`).
2. Verify `getuid() == geteuid()` (`input_trust`, exit `1`).
3. Reject missing/empty caller env variable (`caller_context`, exit `1`).
4. Validate `--card` clean absolute path, walk nonsymlink safe ancestry from `/`, open regular owner-held file, re-check `fstat`, bounded read `<= 1 MiB` (`input_path`, `input_trust`, `input_limit`, `input_unreadable`, exit `1`).
5. Compute SHA-256 over exact raw bytes and compare to `--revision` (`source_digest`, exit `1`).
6. Validate remaining caller context syntax (nonempty bare localpart without `@`, `:`, NUL, control chars, or whitespace -> `caller_context`, exit `1`).
7. Decode discriminator (`unsupported_schema` if not `product-card/v3` or `product-card/v4`) and validate entire card (`card_invalid`, exit `1`).
8. Resolve unique chat-admitted member matching caller localpart (`caller_unknown` if 0 matches, `caller_ambiguous` if `>= 2` matches, exit `1`).
9. Project closed `pulse-view/v1` JSON, buffer fully (`output_encoding`), write to stdout (`output_write`).

### Verdict Semantics
- `Admit` (exit `0`): Buffered closed `pulse-view/v1` JSON document + `\n` on stdout, stderr empty.
- `Refuse` (exit `1` or `2`): Empty stdout (except transport `output_write`), single `RULE <rule>: $\n` line on stderr, zero input mutation.
- `Close`: `source.freshness: "unknown"`, `source.observed_at: null`, `observations.*: {"state": "unknown"}`, `self.project_state: "undeclared"` (when v3 member has no project), and `source.validation` limitation on v4 remain explicit unknown/unverified boundaries.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
haligward-pulse me --local-unsigned \
  --card /absolute/clean/product-card.yaml \
  --revision sha256:<64-lowercase-hex> \
  --format json
```
- Unsupported selectors (`--caller-binding`, `--signature`, `--visibility-policy`, `--host-config`, `--trust`, `--clock`, `--member` without `--view environment`, `--sources`/`--root` without `--view discovery`) MUST refuse `usage` (exit `2`).

### Closed `pulse-view/v1` JSON Output Schema
| Top-Level Key | Exact Type / Value |
| --- | --- |
| `schema` | Literal `"pulse-view/v1"` |
| `mode` | Literal `"local-unsigned"` |
| `product` | String: declared `product.id` |
| `member` | String: qualified `<product.id>/<member.id>` |
| `caller` | Closed `{ "agent": <exact localpart>, "cryptographically_verified": false, "trust": "single-user local trust" }` |
| `known_limit` | Literal `"caller not cryptographically verified; single-user local trust"` |
| `source` | Closed `{ "schema": "product-card/v3"\|"product-card/v4", "revision": "sha256:<64hex>", "sha256": "<64hex>", "card_root": "<clean parent dir>", "freshness": "unknown", "observed_at": null [, "validation": "local declarations only; source attestations and star reservations unverified" (v4 only)] }` |
| `query_observed_at` | String: query UTC clock in RFC3339Nano (distinct from `source.freshness`) |
| `self` | Closed `{ "key": "<product/member>", "role": "<Role>", "scope": "product"\|"project"\|"member", "desired_state": "active"\|"parked"\|"retired", "resolved_name": "<full @localpart:server>", "execution_binding": { "key", "operator", "host", "connection" }, "profile": { "requirement": { "context", "compatible" }, "selected": { "version", "source_rev", "lock_sha256" } } \| null (service only), "project": "<product/project>" \| null, "project_state": "declared"\|"undeclared" }` |
| `peers` | `[]` (always empty) |
| `direct_reports` | `[]` (always empty) |
| `descendants` | `[]` (always empty) |
| `superiors` | `[]` (always empty) |
| `projects` | Zero or one entry (caller's declared project only): `{ "key": "<product/project>", "repo": "<repo>", "desired_state": "<State>", "location": { "kind": "local", "path": "<rel>" } \| { "kind": "remote", "operator", "execution_host", "project_locator" [, "checkout_path"] } }` |
| `hierarchy_status` | Literal `"self-only; hierarchy not disclosed"` |
| `observations` | Closed `{ "runtime": {"state": "unknown"}, "registration": {"state": "unknown"}, "installed_profile": {"state": "unknown"}, "assignment": {"state": "unknown"} }` |

### Deterministic Query Refusal Codes
| Rule Code | Exit | Meaning |
| --- | --- | --- |
| `usage` | `2` | Invalid/missing/duplicate/unsupported CLI flags or subcommand. |
| `input_path` | `1` | `--card` not absolute/clean, contains NUL, or violates path rules. |
| `input_trust` | `1` | `uid != euid`, symlink in ancestry or target, wrong owner (not root/uid for dir; not uid for file), group/world writable (`& 0o022 != 0`), or non-regular file (FIFO, device, directory). |
| `input_limit` | `1` | Input file exceeds `1 MiB`. |
| `input_unreadable` | `1` | File cannot be opened or read. |
| `source_digest` | `1` | Exact raw bytes SHA-256 disagrees with `--revision`. |
| `caller_context` | `1` | Missing, empty, or syntactically invalid caller localpart env var. |
| `unsupported_schema` | `1` | Card schema not admitted by default view (`product-card/v5`, `company-card/v1`, etc.). |
| `card_invalid` | `1` | Whole-card v3/v4 validation failed (safe collapsed query boundary). |
| `caller_unknown` | `1` | No chat-admitted member matches caller localpart. |
| `caller_ambiguous` | `1` | Two or more chat-admitted members (including across distinct homeservers) match caller localpart. |
| `self_project_missing` | `1` | Internal inconsistency if declared project cannot be resolved. |
| `output_encoding` | `1` | JSON marshaling failure. |
| `output_write` | `1` | Stdout flush/transport write error. |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Same-UID Impersonation:** Any process running as the same OS UID can set `HALIGWARD_PULSE_AGENT` (or `A2A_AGENT`) to another valid member's localpart; `--local-unsigned` explicitly discloses this via `known_limit` and `caller.cryptographically_verified: false`.
- **Shared Temp Ancestry Rejection:** A shared world-writable directory such as `/tmp` (`01777`) fails the `mode & 0o022 == 0` ancestor check by design; callers and tests MUST use an owner-held `0700` ancestry without weakening the reader.
- **No Secrecy Over Readable Files:** Changing hidden bytes in the card necessarily changes the mandatory `--revision` SHA-256 fingerprint; self-only projection makes no claim of hiding card contents from an OS principal who has read permission on the card file.
- **No Freshness From File Mtime:** `source.observed_at` MUST remain `null` and `source.freshness` MUST remain `"unknown"`; filesystem mtime is never provenance.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| CLI selectors & env precedence (`HP-SELF-001`, `HP-SELF-002`) | `CONF-003` | `cmd/haligward-pulse/main_test.go`, `internal/pulse/env_test.go`, `internal/pulse/pulse_test.go` | Exact flag refusal (exit `2`), env precedence chain, unknown/ambiguous caller refusal |
| UID & nonsymlink safe ancestry (`HP-SELF-003`) | `CONF-003` | `internal/pulse/root_trust_test.go`, `internal/pulse/pulse_test.go` | Symlink, FIFO, wrong owner, `0o022` writable dir/file, `uid != euid`, `> 1 MiB` refuse `input_trust`/`input_limit` |
| V3 & V4 self-only projection (`HP-SELF-004`–`008`) | `CONF-003` | `internal/pulse/pulse_test.go`, `internal/pulse/v4_test.go`, `internal/pulse/federation_test.go` | Closed `pulse-view/v1` schema, undeclared v3 keeper project, hidden-data invariance (only pin changes), empty stdout on refusal |
| Race & vet gate | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse ./cmd/haligward-pulse` | 0 data races, 0 vet warnings |

---

### SPEC-009: Legacy Declared Self Environment & Launch-Coordinate Boundary

- **Key:** `SPEC-009` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `7` · **Revision:** `r5` (`rev_brcx3eeyxbaufpt55wylpb445y`)
- **Grounded On:** `SPEC-008`
- **Supports:** `CONF-003`, `SPEC-010`, `SPEC-016`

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

---

### SPEC-010: Company Inventory (company-card/v1) & Explicit Pinned-Source Discovery

- **Key:** `SPEC-010` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `8` · **Revision:** `r5` (`rev_nul5acsosbxeoflcgqwwdi6acu`)
- **Grounded On:** `SPEC-009`
- **Supports:** `CONF-003`, `SPEC-011`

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

---

### SPEC-011: Caller-Relative One-Card Hierarchy (pulse-view/v3) & External-Parent Boundaries

- **Key:** `SPEC-011` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `9` · **Revision:** `r5` (`rev_h7aj5juf2xppm6epg5dk6qdovm`)
- **Grounded On:** `SPEC-008`, `SPEC-010`
- **Supports:** `CONF-003`, `SPEC-013`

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

---

### SPEC-012: Optional Paired Room Metadata & Declaration Preservation

- **Key:** `SPEC-012` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `4` · **Revision:** `r5` (`rev_uz4zj7mfq7pfqwcu2yf2detmhm`)
- **Grounded On:** `SPEC-004`
- **Supports:** `CONF-003`, `SPEC-013`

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

---

### SPEC-013: Declared Directed DM Descriptors & Exact Room Routes (pulse-view/v4)

- **Key:** `SPEC-013` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `10` · **Revision:** `r5` (`rev_ky363c7tm2gcyd6gsctnxmfuke`)
- **Grounded On:** `SPEC-011`, `SPEC-012`
- **Supports:** `CONF-003`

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

---

### SPEC-014: Canonical Public-Key Descriptors & Key-Purpose Separation

- **Key:** `SPEC-014` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `4` · **Revision:** `r5` (`rev_i2jhe76rqz3uoyjmpbjwtpixl4`)
- **Grounded On:** `SPEC-004`
- **Supports:** `CONF-004`, `SPEC-015`

## 1. Abstract, Scope & Non-Goals

This specification defines the closed `PublicKey` canonical public-key descriptor format, strict cryptographic point validation rules (`Ed25519`, `P-256`, `BIP-340`), key-purpose separation (`identity` vs. `grant-authority`), `UTCSecond` validity bounds, and the two-pass typed public-value privacy exception used inside `product-card/v5` (`SPEC-015`).

### Scope
- Closed `PublicKey` object fields (`purpose`, `algorithm`, `encoding`, `public_bytes`, `key_id`, `public_sha256`, `declared_state`, `declared_state_at`, optional `not_before`, optional `not_after`).
- Strict canonical unpadded base64url round-trip encoding, curve-specific canonical public-point validation using pinned upstream libraries (zero local field arithmetic), exact `key_id` prefix binding, and `public_sha256` digest verification.
- Exact key-purpose constraints (specifically restricting `BIP-340` to `identity` only) and per-principal `(purpose, key_id)` uniqueness.
- Two-pass typed public-codec privacy scan permitting validated `public_bytes` and `key_id` without relaxing `secret_value_forbidden` anywhere else.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Key Custody, Private Keys & Signing Operations (Out of Scope)** (e.g., hardware KMS, OS Keychain, or SSH/Git key stores): Haligward Pulse validates PUBLIC points only. Canonical point decoding NEVER proves private-key possession, owner identity, chain/revocation freshness, or signing authority.
- **External Authenticated Public-Data Intake & Protected Issuer Pinning (Out of Scope)** (e.g., owner grant registry or out-of-band key verification): a card replacement MUST NEVER refresh a protected issuer pin or implicitly select a first/newest/only-active key.
- **External Blockchain / Relay / Ledger Lookup (Out of Scope)**: no network or chain query occurs; unseen later revocations are strictly `unknown`.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-PUBKEY-001` | `decided` | Every `PublicKey` object MUST be strictly closed with exact case-sensitive `algorithm`, `encoding`, `purpose`, and `key_id` prefix matching the 3-row matrix in Section 4; unknown or cross-matched combinations MUST refuse (`public_key_combination`). |
| `HP-PUBKEY-002` | `decided` | `public_bytes` MUST decode as canonical unpadded base64url (`base64.RawURLEncoding`) AND re-encode byte-for-byte identically (`public_key_encoding`). PEM, DER, `npub`, padding (`=`), whitespace, trailing bytes, or non-canonical trailing bits MUST refuse. |
| `HP-PUBKEY-003` | `decided` | Decoded public bytes MUST pass strict curve-specific canonical point validation using pinned upstream implementations (ZERO custom field arithmetic): `Ed25519` (32 bytes, canonical compressed Edwards point, non-identity, prime-order subgroup / torsion-free), `P-256` (33 bytes, `0x02`/`0x03` compressed SEC1 finite on-curve point with exact compressed round-trip), `BIP-340` (32 bytes, `x < p` field prime with valid even-y secp256k1 lift and exact compressed round-trip). Failures MUST refuse (`public_key_point`). |
| `HP-PUBKEY-004` | `decided` | `key_id` MUST equal exact `<prefix>` + `public_bytes` (`public_key_id`), and `public_sha256` MUST equal the lowercase 64-hex `SHA-256` of the DECODED raw public bytes (`public_key_digest`). |
| `HP-PUBKEY-005` | `decided` | `BIP-340` MUST be permitted ONLY for `purpose: "identity"` and MUST refuse `purpose: "grant-authority"` (`public_key_combination`). Within a single `HumanPrincipal`, `(purpose, key_id)` MUST be unique (`duplicate_public_key`); declaring the same key material under two explicit purposes requires two separate records and purpose MUST NEVER widen implicitly. |
| `HP-PUBKEY-006` | `decided` | `declared_state` MUST be one of `active`, `retired`, or `revoked`. `declared_state_at`, optional `not_before`, and optional `not_after` MUST match exact `UTCSecond` (`YYYY-MM-DDTHH:MM:SSZ`, valid calendar date, zero fractional seconds/offsets). `declared_state_at` MUST NOT exceed the explicit evaluation time (`declared_state_future`), and when both bounds exist `not_before` MUST strictly precede `not_after` (`public_key_validity`). |
| `HP-PUBKEY-007` | `decided` | On a first-pass `secret_value_forbidden` hit inside a `product-card/v5` card, the validator MUST validate the ENTIRE original card, create a validation-only copy masking ONLY `public_bytes` and `key_id` of fully validated `PublicKey` descriptors, and rerun the full privacy scanner; any remaining violation MUST refuse, and the masked copy MUST NEVER be emitted. |
| `HP-PUBKEY-008` | `open` | Cryptographic signature verification, proof-of-possession challenges, revocation feeds, and grant-authority issuance over these public descriptors remain outside this validation contract and MUST fail closed until separately admitted. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Public-Key Lifecycle Representation
- `declared_state` enum: `active`, `retired`, `revoked`.
- All three states are representable as historical/current declarations in a card snapshot; `active` NEVER proves current unrevoked authority, and missing `not_before`/`not_after` bounds NEVER imply unbounded validity.
- An exact unambiguous key reference is the triple `(principal_id, purpose, key_id)`. Multiple keys or an empty `keys: []` list on an owner are valid; consumers MUST NOT infer a default, first, newest, or only-active issuer.

### Two-Pass Privacy Evaluation State Machine
1. Pass 1: Run full privacy scanner on original v5 AST.
   - If no error -> continue normal validation.
   - If any error OTHER than `secret_value_forbidden` -> refuse immediately (never deferred).
   - If `secret_value_forbidden` -> defer ONLY to check whether the hit is strictly a valid v5 `PublicKey.public_bytes` or `PublicKey.key_id`.
2. Full v5 structural + cryptographic point validation on the original card (if ANY rule fails, refuse immediately with zero output).
3. Pass 2: Build an ephemeral validation-only copy replacing ONLY the verified `public_bytes` and `key_id` fields of validated `PublicKey` entries with benign placeholders, and rerun the full privacy scanner.
   - If Pass 2 finds ANY forbidden credential field, secret-shaped value, or live-state field anywhere else -> refuse immediately.
   - Otherwise `Admit` using the original unmodified card for projection.

### Verdict Semantics
- `Admit`: Canonical point, encoding, prefix, SHA-256 digest, purpose, uniqueness, and UTC timestamps are syntactically and mathematically valid.
- `Refuse`: Any malformed encoding, off-curve/small-order/non-canonical point, wrong prefix/digest, disallowed purpose (`BIP-340` + `grant-authority`), duplicate `(purpose, key_id)`, future `declared_state_at`, or inverted validity window rejects the ENTIRE card.
- `Close`: Empty `keys: []`, missing `not_before`/`not_after`, and unverified revocation/possession status remain explicit declarations without implying authority.

## 4. Wire / CLI / Config / Registry Contract

### Closed `PublicKey` Field Table
| Field | Required | Exact Type / Grammar |
| --- | --- | --- |
| `purpose` | REQUIRED | `"identity"` or `"grant-authority"` |
| `algorithm` | REQUIRED | `"Ed25519"`, `"P-256"`, or `"BIP-340"` |
| `encoding` | REQUIRED | `"ed25519-raw"`, `"sec1-compressed"`, or `"secp256k1-x-only"` |
| `public_bytes` | REQUIRED | Canonical unpadded base64url of exact decoded public bytes |
| `key_id` | REQUIRED | Exact `<prefix>` + `public_bytes` |
| `public_sha256` | REQUIRED | Lowercase 64-hex `SHA-256(decoded public_bytes)` |
| `declared_state` | REQUIRED | `"active"`, `"retired"`, or `"revoked"` |
| `declared_state_at` | REQUIRED | `UTCSecond` (`YYYY-MM-DDTHH:MM:SSZ`, `<= evaluation_time`) |
| `not_before` | OPTIONAL | `UTCSecond` |
| `not_after` | OPTIONAL | `UTCSecond` (MUST satisfy `not_before < not_after` when both present) |

### Exhaustive Closed Algorithm / Encoding / Prefix / Purpose Matrix
| `algorithm` | `encoding` | Decoded Byte Length & Mathematical Invariant | `key_id` Prefix | Allowed `purpose` | Pinned Go Implementation |
| --- | --- | --- | --- | --- | --- |
| `Ed25519` | `ed25519-raw` | Exactly `32` bytes; canonical compressed Edwards Y encoding (`CompressedEdwardsY`), decodes to `EdwardsPoint`, non-identity, `IsTorsionFree() == true` (prime-order subgroup) | `ed25519:` | `identity`, `grant-authority` | `github.com/oasisprotocol/curve25519-voi` (`v0.0.0-20251114093237-2ab5a27a1729`) |
| `P-256` | `sec1-compressed` | Exactly `33` bytes; leading byte `0x02` or `0x03`; finite on-curve NIST P-256 point; `MarshalCompressed` round-trips byte-for-byte identically | `p256:` | `identity`, `grant-authority` | Go stdlib `crypto/elliptic.UnmarshalCompressed` / `MarshalCompressed` (Go `>= 1.25.12`) |
| `BIP-340` | `secp256k1-x-only` | Exactly `32` bytes; big-endian `x < p` (secp256k1 field prime); valid even-`y` lift (`0x02 || x` parses via `ParsePubKey` and `SerializeCompressed()` equals `0x02 || x`) | `bip340:` | `identity` ONLY | `github.com/decred/dcrd/dcrec/secp256k1/v4` (`v4.4.1`) |

### Deterministic Refusal Codes
- `public_key_combination`: Unknown/mismatched `(algorithm, encoding, purpose)` (including `BIP-340` with `grant-authority`).
- `public_key_encoding`: Invalid unpadded base64url, non-canonical trailing bits, padding, whitespace, or wrong decoded length.
- `public_key_point`: Off-curve point, non-canonical Ed25519 Y coordinate, identity point, small-order / mixed-order torsion component, `x >= p`, or point with no valid lift.
- `public_key_id`: `key_id != prefix + public_bytes`.
- `public_key_digest`: `public_sha256 != hex_lower(SHA256(decoded_bytes))`.
- `duplicate_public_key`: Duplicate `(purpose, key_id)` within the same `HumanPrincipal`.
- `declared_state_future`: `declared_state_at > evaluation_time`.
- `public_key_validity`: Invalid `UTCSecond` format/date or `not_before >= not_after`.
- `evaluation_time`: Missing or invalid evaluation timestamp supplied to validator.
- *(At the `haligward-pulse` CLI query boundary, all card-level `public_key_*` failures safely collapse to `card_invalid` exit `1` without echoing raw key bytes.)*

## 5. Honest Threat Model, Security & Access Control Invariants

- **Small-Subgroup & Malleability Defense:** Rejecting non-canonical Ed25519 encodings, identity points, and non-torsion-free points prevents signature-malleability and cofactor confusion bugs in downstream cryptographic consumers.
- **Purpose Isolation:** Disallowing `BIP-340` under `grant-authority` and requiring separate explicit records per purpose prevents cross-protocol key confusion across identity roots, grant signers, SSH/Git keys, and transport encryption keys.
- **No Secret-Scanner Bypass:** The two-pass privacy exception applies STRICTLY to `public_bytes` and `key_id` of fully validated v5 `PublicKey` entries; arbitrary base64 tokens or private keys placed in any other field (or in v3/v4 cards) still trigger `secret_value_forbidden`.
- **Zero Value Reflection:** Refusals never print `public_bytes`, `key_id`, or offending secret values.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Fixtures & Tests | Verification Gate |
| --- | --- | --- | --- |
| Canonical Ed25519, P-256, BIP-340 point validation (`HP-PUBKEY-001`–`004`) | `CONF-004` | `docs/fixtures/v5/governance-v5.json`, `internal/cardv4/v5_test.go` | Independent RFC 8032, SEC 2, and BIP-340 valid vectors + nearby mutations (non-canonical Y, torsion point, identity point, `x >= p`, off-curve, padded base64url, wrong prefix/digest) |
| Purpose & duplicate key enforcement (`HP-PUBKEY-005`) | `CONF-004` | `internal/cardv4/v5_test.go`, `internal/pulse/governance_test.go` | `BIP-340` + `grant-authority` refuses `public_key_combination`; duplicate `(purpose, key_id)` refuses `duplicate_public_key` |
| Timestamp bounds & two-pass privacy scanner (`HP-PUBKEY-006`, `HP-PUBKEY-007`) | `CONF-004` | `internal/cardv4/v5_test.go`, `internal/pulse/governance_test.go` | Future `declared_state_at`, inverted `not_before`/`not_after`, and non-key secret values all refuse; valid public keys pass two-pass scan |
| Pinned dependencies & race gate | `CONF-004` | `go test -race -count=1 ./internal/cardv4 ./internal/pulse` + `TECH-003` (`secp256k1/v4`) + `TECH-004` (`curve25519-voi`) | 0 data races, pinned module versions in `go.mod`/`go.sum` |

---

### SPEC-015: Product-Card v5 Human Membership & Declared Governance (pulse-view/v5)

- **Key:** `SPEC-015` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `5` · **Revision:** `r5` (`rev_h2tw5y6ra6ex2fclw7quyrvewu`)
- **Grounded On:** `SPEC-004`, `SPEC-014`
- **Supports:** `CONF-004`, `SPEC-016`

## 1. Abstract, Scope & Non-Goals

This specification defines the complete closed `product-card/v5` governance MVP format (adding `principals`, `HumanMember`, `HumanPrincipal`, `Contact`, `Governance`, and separating display `role` titles from mechanical `responsibility` codes) and the explicit read-only governance query (`haligward-pulse me --local-unsigned --view governance`) emitting closed 17-field `pulse-view/v5`.

### Scope
- Complete closed `product-card/v5` root and object extensions building on `product-card/v4` (`SPEC-004`) and canonical public keys (`SPEC-014`).
- Separation of `kind` (`agent` | `human`), free display `role` (`title` `<= 255` UTF-8 bytes), and mechanical `responsibility` (closed 8-value Role code).
- Additional v5 resource bounds (`principals <= 10,000`, `contacts <= 128`/principal, `keys <= 128`/principal, `owners <= 10,000`, `title <= 255` UTF-8 bytes).
- Closed 17-field `pulse-view/v5` JSON output for `--view governance` across `product-card/v3`, `product-card/v4`, and `product-card/v5` (with explicit legacy `undeclared` governance), deterministic sorting, and strict v4-to-v5 authoring rules.
- Explicit supersession of the historical tentative `product-card/v5` discriminator allocation in `SPEC-019`.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Owner Authentication & Protected Issuer Pinning (Out of Scope)**: A `Governance` section declares public owner contacts and keys only; it NEVER authenticates keys, proves private-key possession, grants operational authority, or refreshes a protected issuer pin.
- **External Human Caller Authentication & Station Registry (Out of Scope)**: Humans are NEVER matched as `haligward-pulse` agent callers; human contacts do not participate in agent name resolution or caller matching.
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary): human members have zero runtime/profile/binding fields and MUST NOT synthesize an agent session.
- **Legacy View Isolation:** Default (`v1`), `hierarchy` (`v3`), `routes` (`v4`), and `discovery` (`v2`) views MUST retain their formats and MUST refuse `product-card/v5` (`unsupported_schema`). Existing v3/v4 converter and change-checker (`SPEC-006`, `SPEC-007`) MUST refuse `product-card/v5`.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-GOV-001` | `decided` | `product-card/v5` MUST require closed root field `principals: list HumanPrincipal` (may be empty `[]`) and allow optional `product.governance: Governance`; every `members[]` entry MUST declare `kind` (`"agent"` or `"human"`), free display `role` (`title <= 255` UTF-8 bytes), and mechanical `responsibility` (closed Role enum). All role-dependent rules MUST use `responsibility`, NEVER `role`. |
| `HP-GOV-002` | `decided` | `HumanMember` (`kind: "human"`) MUST use a portable ID, MUST resolve `principal` to a local `HumanPrincipal` (`principal_reference`), MUST NOT declare `responsibility: "service"`, and MUST forbid `logical_source_ref`, `runtime`, `model`, `profile`, `context_mode`, `binding`, `identity`, `lifecycle`, `clone`, `git_dir`, `station`, `staffing`, `a2a`, and `pulse`. `AgentMember` (`kind: "agent"`) MUST forbid `principal`. |
| `HP-GOV-003` | `decided` | `product-card/v5` MUST enforce additional bounds: `principals <= 10,000` (`principals_limit`), `contacts <= 128` per principal, `keys <= 128` per principal, `owners <= 10,000` (`owners_limit`), and `title <= 255` UTF-8 bytes (`text_format`). Principal IDs occupy a namespace independent of member logical IDs (equal strings across namespaces create NO link). |
| `HP-GOV-004` | `decided` | `Governance.owners` MUST be a nonempty list of unique local `HumanPrincipal` IDs (`duplicate_owner`, `principal_reference`); `Governance.meta_keeper` MUST resolve to a local member OR an `External` declared verbatim in `external_members` (`meta_keeper_reference`). Within each `HumanPrincipal`, `contacts[].mxid` MUST be unique exact full MXIDs (`duplicate_contact`). |
| `HP-GOV-005` | `decided` | `--view governance` MUST accept one explicitly pinned `product-card/v3`, `product-card/v4`, or `product-card/v5` product card (refusing `company-card/v1` with `unsupported_schema` and refusing `--sources`/`--sources-revision`/`--root`/`--member` with `usage` exit `2`). The COMPLETE document—including all unselected principals, keys, and `pulse` extensions—MUST validate BEFORE projection. |
| `HP-GOV-006` | `decided` | On `product-card/v3`, `product-card/v4`, or a v5 card without `product.governance`, `pulse-view/v5` MUST emit `governance: {"state": "undeclared", "owners": [], "meta_keeper": null}` (ignoring any permissive v3 extension fields resembling governance). For legacy self normalization, `self.kind` is `"agent"` and the legacy role is copied to both `self.role` and `self.responsibility`. |
| `HP-GOV-007` | `decided` | When `governance.state == "declared"`, `governance.owners` MUST include ONLY principals referenced by `product.governance.owners`, sorted bytewise by `id`, preserving `contacts` order and sorting each owner's `keys` bytewise by `(purpose, key_id)`. `meta_keeper` MUST emit `resolution: "resolved"` with `member` populated for a local member, or `resolution: "external_unresolved"` with `member: null` for an `External` reference. |
| `HP-GOV-008` | `decided` | `--view governance` MUST preserve self-only hierarchy disclosure (`peers`, `direct_reports`, `descendants`, `superiors` all `[]`, `hierarchy_status: "self-only; hierarchy not disclosed"`), MUST NOT export any `pulse` environment declaration, and MUST collapse card-level v5 validation failures to `card_invalid` (exit `1`) with empty stdout. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Product-Card v5 Member & Governance Structure
- **Member discriminated by `kind`:**
  - `kind: "human"` -> `HumanMember` (no execution binding, no runtime, no profile, no chat caller eligibility). A human project manager's optional `projects[].rooms` routing connection uses `bindings[product.default_binding].connection` (never a human execution binding).
  - `kind: "agent"` + `responsibility: "service"` -> Service Agent (identical to v4 service branch; `kind: "agent"` is the compatibility bucket, not an LLM requirement; forbids `pulse`).
  - `kind: "agent"` + `responsibility != "service"` -> Conversational Agent (identical to v4 conversational branch + optional closed `pulse` extension per `SPEC-016`).
- **Reviewed v4-to-v5 Authoring Rule:** Change `schema` to `"product-card/v5"`, add `principals: []`, omit `product.governance`, set `kind: "agent"` on all members, copy `role` to `responsibility` and initial `role` title, preserve every original field/ID/MXID/path/selector losslessly, and infer ZERO people, owners, contacts, or keys.

### Verdict Semantics
- `Admit` (exit `0`): Complete closed 17-field `pulse-view/v5` JSON document + `\n`.
- `Refuse` (exit `1` or `2`): Usage errors exit `2` before file access; trust/digest/caller/schema/card validation errors exit `1` with `RULE <name>: $\n` and empty stdout.
- `Close`: `governance.state: "undeclared"` (metadata not supplied, NOT authenticated absence of owners), `owner.keys: []` (public material not supplied), `meta_keeper.resolution: "external_unresolved"` (`member: null`), `source.validation` limitation (`v4`/`v5`), `freshness: "unknown"`, and `observations.*: {"state": "unknown"}`.

## 4. Wire / CLI / Config / Registry Contract

### Closed v5 Additional Object Tables (Over `SPEC-004` Shared Objects)
| Object | Exhaustive Required Keys & Types | Optional Keys & Types |
| --- | --- | --- |
| `Card` (`v5`) | All v4 Card keys (`schema: "product-card/v5"`) + `principals: list HumanPrincipal` | none |
| `Product` (`v5`) | All v4 Product keys | `rooms: nonempty list RoomDeclaration`; `governance: Governance` |
| `Common Agent` | `id`, `kind: "agent"`, `role: title`, `responsibility: Role`, `project`, `parent`, `scope`, `binding`, `identity`, `lifecycle`, `desired_state`, `context_mode`, `runtime` | `desired_state_ref`, `capabilities`, `clone`, `git_dir`, `station`, `logical_source_ref` (+ `pulse` on conversational agents ONLY) |
| `HumanMember` | `id: portable id`, `kind: "human"`, `role: title`, `responsibility: non-service Role`, `project`, `parent`, `scope`, `desired_state`, `principal: principal id` | `desired_state_ref: ref`, `capabilities: list Role` |
| `HumanPrincipal` | `id: portable id`, `kind: "human"`, `name: title`, `contacts: list Contact`, `keys: list PublicKey` | none |
| `Contact` | `kind: "matrix"`, `mxid: Full MXID` | none |
| `Governance` | `owners: nonempty unique list principal id`, `meta_keeper: local logical-id OR External` | none |

### CLI Syntax & Closed `pulse-view/v5` Root (17 Exact Keys)
```text
haligward-pulse me --local-unsigned --view governance \
  --card /absolute/clean/product-card.yaml \
  --revision sha256:<64-lowercase-hex> \
  --format json
```
| Top-Level Key | Exact Type / Value |
| --- | --- |
| `schema` | Literal `"pulse-view/v5"` |
| `mode` | Literal `"local-unsigned"` |
| `product` | String (`product.id`) |
| `member` | String (`<product>/<member>`) |
| `caller` | `{ "agent", "cryptographically_verified": false, "trust": "single-user local trust" }` |
| `known_limit` | Literal `"caller not cryptographically verified; single-user local trust"` |
| `source` | `{ "schema", "revision", "sha256", "card_root", "freshness": "unknown", "observed_at": null [, "validation": "local declarations only; source attestations and star reservations unverified" (v4 & v5 only)] }` |
| `query_observed_at` | UTC RFC3339Nano string |
| `self` | `{ "key", "kind": "agent", "role": <title>, "responsibility": <Role>, "scope", "desired_state", "resolved_name", "execution_binding", "profile" (object\|null for service), "project" (string\|null), "project_state" ("declared"\|"undeclared") }` |
| `peers`, `direct_reports`, `descendants`, `superiors` | All `[]` |
| `projects` | Caller's 0 or 1 declared `Project` summary |
| `hierarchy_status` | Literal `"self-only; hierarchy not disclosed"` |
| `observations` | `{ "runtime", "registration", "installed_profile", "assignment" }` each `{"state": "unknown"}` |
| `governance` | `{ "state": "declared"\|"undeclared", "owners": list OwnerView, "meta_keeper": MetaKeeper \| null }` |

- **`OwnerView`:** `{ "id", "kind": "human", "name", "contacts": list Contact, "keys": list PublicKey }`.
- **`MetaKeeper`:** `{ "reference": { "product", "member" }, "resolution": "resolved"\|"external_unresolved", "member": MemberDeclaration \| null }`.
- **`MemberDeclaration`:** `{ "key", "kind": "human"\|"agent", "role", "responsibility", "scope", "desired_state", "project", "principal" (string \| null for agent) }`.

### V5 Card & Query Refusal Codes
- Card-level (`internal/cardv4`): `principals_limit`, `owners_limit`, `duplicate_principal`, `duplicate_contact`, `duplicate_owner`, `principal_reference`, `meta_keeper_reference`, plus all `SPEC-004` and `SPEC-014` rules.
- Query-level (`internal/pulse`): `usage` (exit 2), `input_path`, `input_trust`, `input_limit`, `input_unreadable`, `source_digest`, `caller_context`, `unsupported_schema`, `card_invalid`, `caller_unknown`, `caller_ambiguous`, `output_encoding`, `output_write` (exit 1).

## 5. Honest Threat Model, Security & Access Control Invariants

- **Title-Privilege Isolation:** Setting a worker's free display `role: "keeper"` MUST NOT grant `keeper` scope, reporting privilege, or governance authority; all authorization checks inspect mechanical `responsibility` ONLY.
- **Human Caller Impersonation Prevention:** Supplying a human principal's contact localpart in `HALIGWARD_PULSE_AGENT` MUST refuse (`caller_unknown` or never match a human record).
- **Unselected Principal/Key Integrity:** An invalid key, future `declared_state_at`, or forbidden secret on an UNSELECTED principal (not listed in `governance.owners`) MUST still fail whole-card validation (`card_invalid`).
- **No Authority From Card Edits:** Replacing `product-card.yaml` NEVER updates an operator's protected issuer pin or authorizes a grant signer.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Fixtures & Tests | Verification Gate |
| --- | --- | --- | --- |
| Complete v5 schema, human/agent/service branches & bounds (`HP-GOV-001`–`004`) | `CONF-004` | `docs/fixtures/v5/governance-v5.json`, `internal/cardv4/v5_test.go` | Agent/human/service controls, title-privilege refusal, human-service refusal, duplicate principal/owner/contact, dangling refs |
| Closed 17-field `pulse-view/v5`, sorting & legacy undeclared (`HP-GOV-005`–`008`) | `CONF-004` | `internal/pulse/governance_test.go` | v3/v4/v5 controls, 2 owners + empty keys, local vs external meta-keeper, old-view v5 refusal, human caller impersonation refusal, unselected invalid key refusal |
| Race & vet gate | `CONF-004` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/cardv4 ./internal/pulse -run "TestV5|TestGovernance"` | 0 data races, 0 file mutations |

---

### SPEC-016: Product-Card v5 Self & Bounded Target Environment Projections (pulse-view/v6, v7)

- **Key:** `SPEC-016` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `8` · **Revision:** `r5` (`rev_cuhu5j7dzwnwmfbzzisiwdst7q`)
- **Grounded On:** `SPEC-009`, `SPEC-015`
- **Supports:** `CONF-004`, `REG-001`

## 1. Abstract, Scope & Non-Goals

This specification defines the normative contract for `haligward-pulse me --local-unsigned --view environment` on `product-card/v5` snapshots (`SPEC-015`): self environment projection (`pulse-view/v6` with `pulse-environment/v1`) and bounded explicit target environment projection via `--member EXACT_ID` (`pulse-view/v7` with `pulse-environment/v2` supporting nullable chat identities for non-chat targets), together with the strict authoring preservation ledger and usable-adoption boundary.

### Scope
- Strict validation of optional closed `pulse` (`pulse-member-environment/v1`) on v5 conversational agents (forbidden on humans and services).
- Closed 17-field `pulse-view/v6` (self mode, `self` object, `pulse-environment/v1`) and closed 17-field `pulse-view/v7` (target mode with `--member EXACT_ID`, `target` object, `pulse-environment/v2` with nullable `a2a.agent` and `a2a.resolved_name`).
- Direct-manager or explicit-self target authorization rule (strictly based on mechanical `responsibility` and exact `target.parent == caller.id`).
- Exact CLI evaluation and refusal ordering (`target_unknown`, `target_ineligible`, `target_forbidden`, `environment_invalid`).
- Explicit v3-to-v5 lossless authoring ledger rules and separation of staging, canonical replacement, and usable adoption.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns launching the target seat using canonical profile/runtime/working-root selections and proving actual profile/model readback; a `pulse-view/v7` receipt NEVER launches or restarts a session.
- **External Messaging Transport & Account Provisioning (Out of Scope)**: non-chat targets emit `resolved_name: null` and `a2a.agent: null` even when a prospective `domain-star-v1` tuple is declared; prospective tuples create zero accounts.
- **External Custodian & Canonical Card Swap (Out of Scope)**: staging, canonical card/pin replacement, rollback byte retention, and usable-adoption readback verification are separate custodian operations; card rollback restores bytes/pins only, NOT running sessions.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-ENVV5-001` | `decided` | On `product-card/v5`, ONLY conversational `kind: "agent"` members (`responsibility != "service"`) MAY declare `pulse` (`pulse-member-environment/v1`); human and service members MUST forbid `pulse`. Both `--view environment` and `--view governance` MUST validate EVERY supplied `pulse` extension (including unselected members) BEFORE projection. |
| `HP-ENVV5-002` | `decided` | `--member VALUE` MUST be accepted ONLY with `--view environment` and ONLY on `product-card/v5` (other views or missing/empty/duplicate `--member` refuse `usage` exit `2` before file access; legacy v3/company cards with `--member` refuse `unsupported_schema` exit `1`). `VALUE` MUST match exact unqualified `member.id` with zero trimming, normalization, slash-splitting, or MXID/title interpretation. |
| `HP-ENVV5-003` | `decided` | Without `--member`, `--view environment` on v5 MUST emit `schema: "pulse-view/v6"`, `query: {"view": "environment"}`, `self` object, `hierarchy_status: "self-only; hierarchy not disclosed"`, and `self.environment.schema: "pulse-environment/v1"`. With `--member VALUE`, it MUST emit `schema: "pulse-view/v7"`, `query: {"view": "environment", "member": VALUE}`, `target` object (NO `self` key), `hierarchy_status: "target-only; hierarchy not disclosed"`, and `target.environment.schema: "pulse-environment/v2"`. |
| `HP-ENVV5-004` | `decided` | `caller` MUST ALWAYS identify the actual invoking local agent context (`cryptographically_verified: false`, `trust: "single-user local trust"`) even when `--member` selects another subject; a matching service caller MUST refuse `environment_invalid`, and humans MUST NEVER match as callers. |
| `HP-ENVV5-005` | `decided` | An eligible agent caller MAY select itself via `--member <own_id>`. Selecting a DIFFERENT target MUST require BOTH: (a) caller `responsibility in {"keeper", "orchestrator"}` (free `role` title grants ZERO privilege), AND (b) `target.parent` is a local string equal to caller's exact `member.id` (direct child ONLY; ancestors, peers, grandchildren, and another manager's children MUST refuse `target_forbidden`). |
| `HP-ENVV5-006` | `decided` | After source validation and caller eligibility, target refusals MUST evaluate in exact order: (1) `target_unknown` (absent from `members[]`), (2) `target_ineligible` (`kind == "human"` or `responsibility == "service"`), (3) `target_forbidden` (not self and not caller's direct child under keeper/orchestrator responsibility), (4) `environment_invalid` (invalid inherited coordinate). |
| `HP-ENVV5-007` | `decided` | In `pulse-environment/v2` (`pulse-view/v7`), a chat target emits its full MXID in `target.resolved_name` and `a2a.resolved_name` and bare localpart in `a2a.agent`; a non-chat target MUST emit `null` for ALL THREE even when a prospective `domain-star-v1` tuple is declared. `missing` is the sorted subset of `["a2a.agent", "a2a.config_profile", "a2a.resolved_name", "network", "working_root"]`; `state` is `"complete"` iff `missing` is empty. |
| `HP-ENVV5-008` | `decided` | `working_root` precedence by presence is `pulse.working_root` -> `member.clone` -> LOCAL `project.location.path` (a `remote` project's `project_locator` or `checkout_path` MUST NEVER supply `working_root`, though explicit `pulse.working_root` or `member.clone` remain card-relative coordinates even on a remote project). |
| `HP-ENVV5-009` | `open` | Usable operator adoption of canonical v5 environment declarations requires a separately reviewed lossless authoring ledger, canonical card/pin swap verification, and actual external manager launch with live profile/model readback (Out of Scope). |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Public CLI Evaluation Order (`--view environment`)
1. Selector validation (`usage`, exit `2`).
2. `getuid() == geteuid()` (`input_trust`, exit `1`).
3. Empty caller-context check (`caller_context`, exit `1`).
4. Safe nonsymlink owner-held file read (`<= 1 MiB`) (`input_path` / `input_trust` / `input_limit` / `input_unreadable`, exit `1`).
5. Raw SHA-256 digest match (`source_digest`, exit `1`).
6. Remaining caller-context syntax check (`caller_context`, exit `1`).
7. Schema dispatch (`product-card/v5` -> strict v5 validation + all `pulse` extensions -> `card_invalid`; legacy v3/company -> `SPEC-009` unless `--member` present -> `unsupported_schema`; `product-card/v4` -> `unsupported_schema`).
8. Caller resolution (`caller_unknown`, `caller_ambiguous`, service caller -> `environment_invalid`).
9. Subject eligibility (`target_unknown` -> `target_ineligible` -> `target_forbidden` -> `environment_invalid`).
10. Closed `pulse-view/v6` or `pulse-view/v7` projection, full buffer (`output_encoding`), stdout write (`output_write`).

### Target Authorization Matrix
| Caller `responsibility` | Target `kind` / `responsibility` | Relation to Caller | Result |
| --- | --- | --- | --- |
| Any eligible conversational agent | Absent from `members` | Any | Refuse `target_unknown` (exit `1`) |
| Any eligible conversational agent | `human` or `service` | Any (even direct child) | Refuse `target_ineligible` (exit `1`) |
| Any eligible conversational agent | Conversational agent | `target.id == caller.id` | `Admit` (`pulse-view/v7`) |
| `keeper` or `orchestrator` | Conversational agent (active/parked/retired) | `target.parent == caller.id` | `Admit` (`pulse-view/v7`) |
| `keeper` or `orchestrator` | Conversational agent | Peer, superior, grandchild, or other manager's report | Refuse `target_forbidden` (exit `1`) |
| Non-manager (`developer`, `tester`, `reviewer`, `architect`, `researcher`) | Conversational agent | `target.id != caller.id` | Refuse `target_forbidden` (exit `1`) |

### Verdict Semantics
- `Admit` (exit `0`): Complete closed 17-field `pulse-view/v6` or `pulse-view/v7` JSON + `\n`.
- `Refuse` (exit `1` or `2`): Empty stdout, single `RULE <rule>: $\n` on stderr.
- `Close`: `environment.state: "incomplete"` (explicit nulls + sorted `missing`), non-chat `resolved_name: null`, `sources[0].validation` limitation (`local declarations only; source attestations and star reservations unverified`), `freshness: "unknown"`, `observations.*: {"state": "unknown"}`.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
# Self mode -> pulse-view/v6 (pulse-environment/v1)
haligward-pulse me --local-unsigned --view environment \
  --card /absolute/clean/product-card.yaml --revision sha256:<64HEX> --format json

# Target mode -> pulse-view/v7 (pulse-environment/v2)
haligward-pulse me --local-unsigned --view environment --member <EXACT_MEMBER_ID> \
  --card /absolute/clean/product-card.yaml --revision sha256:<64HEX> --format json
```

### Closed `pulse-view/v6` & `pulse-view/v7` Root (17 Exact Keys)
`schema` (`"pulse-view/v6"` or `"pulse-view/v7"`), `mode` (`"local-unsigned"`), `query` (`{"view": "environment"}` or `{"view": "environment", "member": "<EXACT_ID>"}`), `caller`, `known_limit`, `sources` (1-item array with `id`, `schema: "product-card/v5"`, `revision`, `sha256`, `card_root`, `freshness: "unknown"`, `observed_at: null`, `validation: "local declarations only; source attestations and star reservations unverified"`), `self` (v6) OR `target` (v7), `peers: []`, `direct_reports: []`, `descendants: []`, `superiors: []`, `projects` (subject's single declared project), `products: []`, `boundaries: []`, `hierarchy_status` (`"self-only; hierarchy not disclosed"` for v6; `"target-only; hierarchy not disclosed"` for v7), `observations`, `query_observed_at`.

### Subject (`self` / `target`) & `pulse-environment/v1` vs. `v2`
- **Subject (13 exact keys):** `key`, `kind` (`"agent"`), `role` (title), `responsibility` (mechanical Role), `scope`, `desired_state`, `resolved_name` (full MXID, or `null` for non-chat v7 target), `execution_binding` (`{key, operator, host, connection}`), `profile` (`{requirement, selected}`), `project` (`<product>/<project>`), `project_state` (`"declared"`), `level` (`product`|`project`|`member`), `environment`.
- **`environment` (8 exact keys):** `schema` (`"pulse-environment/v1"` for v6; `"pulse-environment/v2"` for v7), `state` (`"complete"`|`incomplete`), `profile` (`{key, source, requirement, selected}`), `runtime` (`{kind, model, effort}`), `a2a` (`{agent, resolved_name, binding, operator, host, connection, server_name, config_profile}` — NO `homeserver`), `working_root` (`{source, base: "card", path, origin}` | `null`), `network` (`{mode: "direct"}` | `{mode: "proxy", ref}` | `null`), `missing` (sorted array).
- **V5 parser rules for `pulse` extension (`internal/cardv4`):** `null_value`, `missing_field`, `enum_value`, `object_shape`, `unknown_field`, `environment_selector_format`, `environment_path_format` (collapsed to `card_invalid` at Pulse CLI boundary).

## 5. Honest Threat Model, Security & Access Control Invariants

- **Bounded Disclosure Against Horizontal/Vertical Traversal:** Restricting `--member` to explicit self or direct children of a `keeper`/`orchestrator` prevents workers from inspecting peers' or managers' launch coordinates and prevents managers from traversing grandchildren or foreign-manager reports.
- **No Title Escalation:** Checking mechanical `responsibility` (not `role` display title) stops privilege escalation via free-form titles.
- **No Unrepresented Seat Fabrication:** A seat absent from `members[]` (such as a staffing slot) refuses `target_unknown` rather than synthesizing an environment.
- **Same-UID Trust Limit:** Identical to `SPEC-008`; single-UID local caller claims are unverified, and raw card filesystem permissions still control direct file reads.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Fixtures & Tests | Verification Gate |
| --- | --- | --- | --- |
| V5 `pulse` extension grammar & human/service prohibition (`HP-ENVV5-001`) | `CONF-004` | `docs/fixtures/v5/environment-authored-v5.json`, `internal/cardv4/environment_test.go`, `internal/cardv4/v5_test.go` | Closed extension validation, human/service refusal, unselected invalid extension refusal |
| `pulse-view/v6` self & `pulse-view/v7` bounded target (`HP-ENVV5-002`–`008`) | `CONF-004` | `internal/pulse/environment_v5_test.go`, `environment_effect_test.go`, `environment_preservation_test.go`, `environment_receipt_test.go` | Exact 17-field v6/v7 schemas, non-chat nullable identity (`pulse-environment/v2`), exact refusal ordering (`target_unknown` > `target_ineligible` > `target_forbidden` > `environment_invalid`), remote-project no-fallback |
| Authoring preservation ledger (`HP-ENVV5-009`) | `CONF-004` | `docs/fixtures/v5/environment-source-v3.json`, `docs/fixtures/v5/environment-preservation-ledger.json`, `internal/pulse/environment_preservation_test.go` | Two-way v3->v5 preservation checks pass; live manager launch remains `open` |
| Race & vet gate | `CONF-004` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse -run "TestEnvironmentV5|TestV5Environment|TestPreservation"` | 0 data races, 0 file mutations |

---

### SPEC-017: Full DNS & Compact Messaging Naming Contract and Deferred Resolver

- **Key:** `SPEC-017` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `2` · **Revision:** `r5` (`rev_knafiqb575yft2j7ukvdsxbtwa`)
- **Grounded On:** `SPEC-002`
- **Supports:** `CONF-005`, `SPEC-018`, `SPEC-020`

## 1. Abstract, Scope & Non-Goals

This specification defines the normative compact messaging identity and full DNS-syntax naming scheme (`project-star-v1`), superseding the earlier domain-prefix `domain-star-v1` form for future registrations while preserving `domain-star-v1` and `legacy-exact` unchanged as shipped compatibility contracts (`SPEC-004`).

### Scope
- Forward mapping from canonical tuple `(zone, product, project, role, star)` to full DNS-syntax name (`<role-code>-<star>.<project>.<product>.<zone>`) and compact Matrix ID (`@<project>.<role-code>-<star>:<zone>`).
- Checked reverse mapping from compact MXID back to full name and logical seat using an independently admitted pinned zone/project registry snapshot.
- Three-tier zone-wide uniqueness and collision refusal rules (`(zone, project)`, `(zone, product, primary-role, star)`, and complete MXID).
- Exact ASCII length ceilings (localpart `<= 64`, DNS label `<= 63`, full DNS `<= 253`) and seat-independence from runtime/model/harness.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Implementation Status (`open`):** The owner naming choice is decided, while the `project-star-v1` card discriminator, successor schema tables, and executable resolver are **unimplemented**; shipped `product-card/v4` tools MUST refuse `project-star-v1`.
- **External Atomic Zone Namespace Allocator (Out of Scope)**: Owns compare-and-set reservation writes across a shared zone; local file checks on disconnected workstations are NOT an atomic allocation guarantee.
- **External DNS Infrastructure & Messaging Server (Out of Scope)** (e.g., DNS zones or Matrix homeserver): The full name uses DNS syntax ONLY; this contract creates zero DNS records, claims zero network endpoints, and registers zero chat accounts.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-NAME-001` | `decided` | Logical identity and obligations belong strictly to the logical seat, NEVER to its runtime, model, or harness; identity names and messages MUST NOT embed model or harness prefixes/suffixes, and replacing a seat's runtime/model MUST NOT allocate a new identity. |
| `HP-NAME-002` | `decided` | All inputs `(zone, product, project, role, star)` MUST already be canonical lowercase ASCII with ZERO trimming, case folding, IDNA conversion, percent decoding, abbreviation, truncation, hash suffixing, or random fallback; non-canonical inputs MUST refuse. |
| `HP-NAME-003` | `decided` | Forward mapping MUST compute `role-star = role_code + "-" + star`, `full_name = role-star + "." + project + "." + product + "." + zone`, `localpart = project + "." + role-star`, and `mxid = "@" + localpart + ":" + zone` using the closed 8-role code table (`keeper`, `orch`, `dev`, `tester`, `arch`, `reviewer`, `researcher`, `service`). |
| `HP-NAME-004` | `decided` | All three length bounds MUST hold independently: `len(localpart) <= 64` ASCII bytes, every DNS label (including `role-star`) in `[1, 63]` ASCII bytes, and `len(full_name) <= 253` ASCII bytes (no trailing root dot). Passing one bound MUST NOT waive another. |
| `HP-NAME-005` | `decided` | Because `product` is omitted from the compact localpart, reverse lookup MUST perform a checked lookup against an independently admitted, pinned zone/project registry snapshot resolving `(zone, project)` to a unique `product`, then reconstruct and verify byte-for-byte forward equality; a resolver MUST NEVER guess `product` from MXID bytes alone. |
| `HP-NAME-006` | `decided` | Within a zone, `(zone, project)` MUST be globally unique across products (retaining retired/tombstoned owners), `(zone, product, primary_role, star)` MUST be unique to one immutable logical member, and every complete MXID (active or retired) MUST have one immutable holder. Collisions MUST refuse before any side effect; same-holder idempotent retries pass ONLY when every tuple, pin, and admission field is identical. |
| `HP-NAME-007` | `decided` | Shipped `product-card/v4` tools MUST preserve `domain-star-v1` and `legacy-exact` unchanged and MUST refuse `project-star-v1` until an explicitly accepted successor schema and resolver are landed. Existing messaging accounts MUST NOT be silently remapped or renamed. |
| `HP-NAME-008` | `open` | Live atomic zone-wide CAS allocation, executable `project-star-v1` resolver implementation, and onboarding descriptor verification remain open until their successor schema and external allocator custody are admitted. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Forward & Checked Reverse Resolution Pipeline
1. **Input Grammar Gate:** Validate `product`, `project`, `star` (`^[a-z][a-z0-9]*(?:-[a-z0-9]+)*$`, `1`–`40` ASCII bytes), `zone` (canonical lowercase DNS, `>= 2` labels, each `1`–`63` bytes, no port/trailing dot), and closed `role -> role_code` mapping. Split `role-star` at the FIRST hyphen (`-`) only so internal hyphens in `star` (e.g., `alpha-centauri`) survive intact.
2. **Independent Ceiling Gate:** Check `len(project) + 1 + len(role_code) + 1 + len(star) <= 64`, every DNS label `<= 63`, and `len(full_name) <= 253`.
3. **Admitted Registry Verification (Forward & Reverse):**
   - For full-name input: strip exact admitted `"." + zone` suffix (never guess a public suffix) and require exactly three remaining labels `(role-star, project, product)`.
   - For MXID input: split `@LOCALPART:ZONE`, verify `ZONE` equals the selected connection's verified `server_name`, split `LOCALPART` at its SINGLE `.` into `(project, role-star)`, resolve `(zone, project) -> product` in the pinned registry, verify `(zone, product, primary_role, star)` and complete MXID belong to the logical member, and confirm exact forward round-trip equality.
4. **Visibility & Freshness Gate:** Respect caller visibility policy (a well-formed restricted name MUST NOT disclose hidden existence) and bind historical lookups strictly to their named historical snapshot.

### Verdict Semantics
- `Admit`: Canonical syntax, independent bounds, pinned registry uniqueness/ownership, and round-trip equality hold; returns `(full_name, mxid, tuple, logical_member, registry_pin)` read-only.
- `Refuse`: Non-canonical character, uppercase/Unicode, extra dot, unknown role, length overflow (`65`-byte localpart, `64`-byte label, `254`-byte full name), missing/conflicting `(zone, project)` owner, star/MXID collision, or `project-star-v1` sent to a v4 reader refuses before any side effect.
- `Close`: Syntactically valid MXID absent from an admitted registry MAY be reported as syntax-only without fabricating a product or logical member; historical lookups report historical snapshot scope rather than current validity.

## 4. Wire / CLI / Config / Registry Contract

### Canonical Format Examples (Synthetic Only)
```text
Tuple:     zone=primary.example, product=aurora, project=pulse-core, role=orchestrator, star=betelgeuse
role-star: orch-betelgeuse
full_name: orch-betelgeuse.pulse-core.aurora.primary.example
localpart: pulse-core.orch-betelgeuse   (26 ASCII bytes <= 64)
mxid:      @pulse-core.orch-betelgeuse:primary.example
```

### Three-Tier Uniqueness Registry Keys
| Reservation Key | Holder / Invariant | Tombstone Rule |
| --- | --- | --- |
| `(zone, project)` | Single admitted `(product, project)` owner; enables deterministic reverse product lookup | Retained permanently; a second product MUST NOT adopt a retired project slug in the same zone |
| `(zone, product, primary_role, star)` | Single immutable qualified logical member `<product>/<member>` | Retained permanently; never auto-reused |
| Full `mxid` | Single immutable qualified logical member | Retained permanently across retired bindings |

### Proposed Successor Discriminator
- Card identity branch (deferred, NOT accepted by v4): `{ "scheme": "project-star-v1", "star": "<slug>" }` paired with an independently admitted pinned zone registry snapshot.
- Conflict resolution options (custodian -> owner decision only, NEVER automated): (1) pick a distinct canonical `project` slug (recommended), (2) explicitly rename a conflicting project under reviewed history migration, or (3) select another owner-approved verified zone.

## 5. Honest Threat Model, Security & Access Control Invariants

- **No Lossy Auto-Repair:** Truncating overlong localparts, appending random suffixes, or silently falling back to `domain-star-v1` would create silent identity splits and namespace hijacking; every collision or overflow MUST fail closed before file/Keychain/account/room/hook/launch effects.
- **No Mutable Reinterpretation of History:** A mutable project-owner table MUST NOT retroactively rewrite historical reverse lookups; historical snapshots pin exact registry revisions.
- **No Ambient DNS Trust:** Full names use DNS syntax for human/machine clarity only; DNS records MUST NEVER be treated as an identity authority.
- **Zero Side Effects:** Pure read-only resolution performs zero scans, fetches, reservations, registrations, or private-key operations.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Claim | Conformance Suite | Valid Control | Required Refusal / Boundary |
| --- | --- | --- | --- |
| Forward & reverse mapping (`HP-NAME-003`, `HP-NAME-005`) | `CONF-005` (`docs/fixtures/identity-names-v2.json`, 13 review vectors) | Canonical tuple maps to compact MXID and back via pinned `(zone, project)` owner | Missing/conflicting product owner refuses; domain-prefix localpart not silently treated as compact scheme |
| Independent length bounds (`HP-NAME-004`) | `CONF-005` | 64-byte localpart (`38B project + researcher + alpha-centauri`), 63-byte zone label, 253-byte full DNS | 65-byte localpart, 64-byte label, or 254-byte full DNS refuses with zero effects |
| Zone-wide uniqueness & star retention (`HP-NAME-006`) | `CONF-005` | Same-holder exact retry passes | Second product claiming same `(zone, project)` or second member claiming reserved/retired star refuses |
| V4 compatibility isolation (`HP-NAME-007`) | `CONF-001`, `CONF-005` | Existing `domain-star-v1` & `legacy-exact` vectors unchanged | `project-star-v1` supplied to shipped v4 validator refuses (`enum_value`/`unknown_field`) |
| Execution disposition (`HP-NAME-008`) | `CONF-005` (maturity: `prose` for unimplemented resolver) | Synthetic fixture corpus linted | Executable production resolver tests remain gated until successor schema acceptance |

---

### SPEC-018: Deferred Product Host, Public Identity-Key Registry & Cross-Operator Custody

- **Key:** `SPEC-018` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `3` · **Revision:** `r5` (`rev_ilxyqa5aaqb4sq7mr4uvnzeeki`)
- **Grounded On:** `SPEC-002`, `SPEC-017`
- **Supports:** `SPEC-019`

## 1. Abstract, Scope & Non-Goals

This specification defines the deferred architectural proposal for product structure hosts, per-operator public identity-key registries (`pulse-key-index/v1`, `pulse-operator-keys/v1`), cross-operator public-key trust, key rotation/revocation/freshness floors, and the proposed read-only `pulse verify` command (`pulse-key-verification/v1`).

### Scope
- Dedicated host project vs. single-project product layout conventions (`product-card.yaml` + `identity-keys/index.json` + `operators/<operator-id>.json` + `public/<operator-id>/<key_id>.spki.der`).
- One-product registry with operator-owned namespaces separating write authority across operators without sharing private keys.
- Abstract contract for an External Key-Custody Vault supplying non-extractable P-256 SPKI DER public exports and explicit `(kind, service, purpose, version)` addressing.
- Rotation, revocation, sequence-floor, freshness-bound, and cross-host/cross-operator transfer semantics.
- Proposed read-only `pulse verify` interface (`pulse-key-verification/v1`) and shared-host ownership options.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Implementation Status (`open`):** This is an unimplemented specification proposal (`maturity: prose`). `pulse verify`, `pulse-key-index/v1`, `pulse-operator-keys/v1`, and shared multi-operator trust policy are NOT shipped; shipped `product-card/v4` and `product-card/v5` (`SPEC-015`) readers MUST reject these fields.
- **External Key-Custody & Hardware/OS Signing Vault (Out of Scope)** (e.g., host-local OS Keychain / hardware KMS): owns non-extractable private keys, signing operations, and schema-2 logical record addressing `(kind, service, purpose, version)` with canonical 91-byte P-256 SPKI DER export and SHA-256 strict low-S signatures. Private keys NEVER leave the operator's host/OS principal, and vault deletion does NOT constitute published revocation.
- **External Authority, Owner Grant Registry & Endorsement System (Out of Scope)**: owns operator identity admission, signed owner grant certificates, and cross-operator trust policies. Human-signed Git commits establish delivery provenance ONLY, never operational grants.
- **External Supervised Session Host & Placement Fence (Out of Scope)** (e.g., Haligward Sanctuary): enforces single-active-executor lease epochs; a product card's desired binding cannot prove liveness or prevent duplicate execution.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-KEYREG-001` | `decided` | Logical seat identity/obligations, station placement (operator/host/OS principal/clone/profile), and runtime executor/lease epoch MUST remain strictly separate conceptual layers; private keys belong exclusively to the operator host/OS principal and MUST NEVER be exported or copied across machines or operators. |
| `HP-KEYREG-002` | `decided` | A product MUST maintain ONE canonical structure host (either a dedicated `host_project` repository or the single existing project repository) with per-operator key namespaces (`identity-keys/operators/<operator>.json` and `identity-keys/public/<operator>/<key_id>.spki.der`); operator A MUST NOT be able to authorize edits inside operator B's namespace even with a valid hash. |
| `HP-KEYREG-003` | `decided` | Public P-256 SPKI DER fingerprints (`key_id`) MUST be computed strictly as unpadded base64url of `SHA-256` over canonical 91-byte `SubjectPublicKeyInfo` DER (`id-ecPublicKey`, `prime256v1`, uncompressed on-curve point, zero trailing bytes, canonical DER re-encoding equality). File `sha256` fields carry lowercase hex of the same digest; PEM whitespace or path hashing MUST refuse. |
| `HP-KEYREG-004` | `decided` | Member key references MUST select an explicit `(operator, generation, key_id)` and explicit vault record `(kind: "key", service, purpose, version)` with `version == generation` (NEVER implicit "newest"); at most ONE key entry per logical member MAY have `status: "active"`; `supersedes` MUST form an acyclic chain over earlier accepted entries for the same logical member. |
| `HP-KEYREG-005` | `decided` | Revocation MUST be an operator-authorized document with a strictly higher `sequence` marking the entry `status: "revoked"`; retired keys permit historical explanation only, revoked keys NEVER pass current verification, and future-dated `status_at` MUST refuse. |
| `HP-KEYREG-006` | `decided` | Receiving contexts MUST pin accepted host/operator snapshot digests, operator `sequence` floors, and an explicit finite freshness bound; read-only `pulse verify` MUST NOT advance sequence floors or fetch updates, and replayed/stale/unendorsed foreign keys MUST refuse without trust-on-first-use prompts. |
| `HP-KEYREG-007` | `open` | Exact `pulse verify` exit/error taxonomy, cross-operator bilateral trust disposition, owner grant-registry integration, and successor card version allocation remain open and MUST fail closed until accepted. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Key Entry Lifecycle & Continuity Model
```mermaid
stateDiagram-v2
  [*] --> active: operator enrollment (sequence N, supersedes=null or prev)
  active --> retired: operator rotation (sequence N+1, new active supersedes old)
  active --> revoked: operator compromise notice (sequence N+1, status=revoked)
  retired --> revoked: post-retirement compromise notice (sequence N+2)
```
- **Same-host rotation:** Create new vault generation (`version = v+1`), publish new entry with `supersedes: {operator, key_id}`, retire/revoke old entry (never delete historical entries).
- **Host / OS-user move (same operator):** Private key does NOT move; create a fresh key record under a new `custody_scope` (may start at `version: 1`) linked via operator-endorsed `supersedes`.
- **Cross-operator transfer:** Requires BOTH relinquishing and receiving operator custody dispositions plus an accepted structural placement update; receiving operator cannot edit relinquishing operator's namespace.
- **Recovery after private-key loss:** MUST NOT require the lost private key; recovery belongs exclusively to the independently admitted operator authority.

### Proposed `pulse verify` Evaluation Order
1. Admit caller/context (`--context`) and verify target `--member` is visible under caller policy (restricted targets reveal zero existence/identifier).
2. Admit exact card, index, and operator snapshots against context pins, operator `sequence` floors, and explicit freshness bound.
3. Validate closed document shapes, unique `(operator, custody_scope, kind, service, purpose, version)`, and single-active-key invariant.
4. Resolve visible member and explicit `(operator, generation, key_id)`.
5. Parse supplied `--public-key` canonical 91-byte P-256 SPKI DER; verify digest, `key_id`, `generation`, `operator`, `member`, `status == "active"`, `status_at <= checked_at`, `not_before <= checked_at`, and (`not_after == null` or `checked_at < not_after`).

### Verdict Semantics
- `Admit` (exit `0`): Emits `pulse-key-verification/v1` receipt (`binding_verified: true`) proving ONLY that the supplied public bytes match the active binding in the fresh admitted snapshot (proves NO private-key possession, liveness, or execution authority).
- `Refuse` (exit `1` trust/status/contract; exit `2` usage/encoding): Empty stdout, safe rule + indexed location, zero disclosure of restricted members or raw inputs.
- `Close`: Offline snapshots explicitly cannot observe unseen later revocations; missing remote public bytes remain unavailable without fetching.

## 4. Wire / CLI / Config / Registry Contract

### Proposed Closed Document Schemas (Unimplemented)
| Document | Schema Literal | Exhaustive Required Fields |
| --- | --- | --- |
| Index | `pulse-key-index/v1` | `schema`, `product`, `operators` (nonempty list `{operator, path, sha256}`) |
| Operator Document | `pulse-operator-keys/v1` | `schema`, `product`, `operator`, `sequence` (positive int), `keys` (list `KeyEntry`) |
| `KeyEntry` | — | `member` (`product/member`), `generation` (positive int), `key_id` (43-char unpadded base64url), `custody_scope` (public opaque ref), `vault_record` (`{kind: "key", service, purpose, version}` with `service`/`purpose` matching `[a-z0-9-]{1,40}` and `version == generation`), `public_key` (`{format: "p256-spki-der", path, sha256}`), `status` (`active`\|`retired`\|`revoked`), `status_at` (UTC), `not_before` (UTC), `not_after` (UTC \| `null`), `supersedes` (`{operator, key_id}` \| `null`) |
| Proposed CLI | — | `pulse verify --context <CONTEXT> --member <PRODUCT/MEMBER> --public-key <PUBLIC_FILE> --format json` |
| Proposed Receipt | `pulse-key-verification/v1` | `schema`, `binding_verified`, `member`, `operator`, `generation`, `key_id`, source revisions/digests, `checked_at` |

### Shared Product Host Ownership Options (Owner Decision Required)
| Option | Canonical Writer | Consequence |
| --- | --- | --- |
| Product-owned shared host repository | Named card custodian; both operators' accepted change route | Single structure source; requires agreed shared repo access/review policy |
| Single-operator hosted canonical repo | Host operator writes; peer operator explicitly admits host/custodian & receives pinned snapshots | Minimal new infrastructure; availability tied to host operator |
| Per-operator read-only replicas of one canonical history | Single agreed canonical writer; read-only pinned mirrors | High local availability; zero divergent writers or auto-merge |

## 5. Honest Threat Model, Security & Access Control Invariants

- **No Self-Bootstrapping Foreign Trust:** A key published inside an untrusted registry MUST NEVER bootstrap trust for itself; foreign endorsement requires pre-admitted operator signer and host pins.
- **Repository Admin & Signer Boundary:** JSON namespace paths do NOT enforce write isolation by themselves; the External VCS / Delivery Route (Out of Scope) MUST verify operator authorization against namespace diffs before merging. Compromised repo admins or signing authorities remain inside the residual trust boundary.
- **Offline Revocation Honesty:** An offline verifier can enforce only revocations present in its admitted snapshot up to its pinned sequence floor and freshness horizon; unseen later revocations are honestly unknown.
- **No Secret Leakage:** `custody_scope` and `vault_record` are public logical descriptors only; zero OS usernames, Keychain labels, private paths, or vault blobs appear in the registry.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Claim | Fixture / Gate | Valid Control | Required Refusal |
| --- | --- | --- | --- |
| Canonical P-256 SPKI DER vector (`HP-KEYREG-003`) | `docs/fixtures/identity-keys/fixture-key.json` (`CONF-004`, `CONF-005`) | Inert 91-byte canonical P-256 SPKI DER + computed base64url `key_id` & hex `sha256` | P-384, trailing bytes, PEM hash substitution, or mutated bytes refuse |
| Operator namespace & foreign endorsement (`HP-KEYREG-002`, `HP-KEYREG-006`) | Deferred (`prose` maturity) | Operator A authorizes only A's namespace; receiver pins B's signer | Operator A signing edit to B's namespace or self-endorsed B key refuses |
| Rotation, revocation & freshness floors (`HP-KEYREG-004`, `HP-KEYREG-005`, `HP-KEYREG-006`) | Deferred (`prose` maturity) | Active entry within `[not_before, not_after)` at higher sequence & fresh context | Retired, revoked, expired, not-yet-valid, replayed lower sequence, or stale snapshot refuses |
| Read-only & compatibility (`HP-KEYREG-007`) | `CONF-001`, `CONF-004` | Existing v4 and v5 governance fixtures retain exact verdicts | Unimplemented registry fields supplied to shipped v4/v5 validators refuse `unknown_field` |

---

### SPEC-019: Historical Signed-Caller Successor & Protected Source/Visibility Contract

- **Key:** `SPEC-019` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `7` · **Revision:** `r5` (`rev_aal7k5ydok4zslqjql2cjkwq24`)
- **Grounded On:** `SPEC-008`, `SPEC-018`
- **Supports:** `REG-001`

## 1. Abstract, Scope & Non-Goals

This specification preserves the **historical accepted design** (Candidate 02) for a cryptographically authenticated signed-caller successor (`pulse-caller/v1` + `pulse-visibility/v1`), multi-operator immutable `member_sources`, normalized public key/name registries (`pulse-key-index/v2`, `pulse-operator-keys/v2`, `pulse-name-registry/v1`), and audience-scoped zero-leakage projections (`pulse-view/v2` historical candidate).

### Historical Status & Supersession Notice (MANDATORY)
- **Implementation Status:** **Unimplemented historical design (`maturity: prose`).** No shipped binary implements `pulse-caller/v1`, `pulse-visibility/v1`, `member_sources`, or audience-scoped `pulse-view/v2`.
- **Discriminator Supersession:** This historical design tentatively proposed the `product-card/v5` and `pulse-view/v2` discriminators. Those discriminators have been **superseded** by shipped `product-card/v5` governance/environment (`SPEC-015`, `SPEC-016`) and shipped legacy `pulse-view/v2` environment/discovery (`SPEC-009`, `SPEC-010`). Any future implementation of this signed-caller successor MUST allocate fresh, non-colliding schema discriminators (`product-card/v6+`, `pulse-view/v8+`) and MUST NOT overwrite shipped v4/v5 or v1–v7 contracts.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Host Signer & Trust Configuration (Out of Scope)**: Selects public trusted-signers and invoking-principal execution binding; no CLI argument, card field, or environment variable may override host trust configuration.
- **External Key-Custody Vault & Owner Grant/Attestation Modules (Out of Scope)**: Only the concrete P-256 SPKI consumer profile (`p256-spki-vault/v1`) was specified; Ed25519 message/attestation and SLH-DSA identity key profiles remain `module-contract-unavailable` until their owning modules pin wire revisions.
- **External Package & Snapshot Refresh Custody (Out of Scope)**: Supplies named immutable `supplied-file` packages, publisher sequence floors, known withdrawals, and finite `max_age_seconds` refresh bounds; read-only evaluation never fetches or advances floors.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-SIGNED-001` | `decided` | Historical tentative discriminators (`product-card/v5`, `pulse-view/v2`) in this design MUST NOT overwrite or weaken shipped `SPEC-009`, `SPEC-010`, `SPEC-015`, or `SPEC-016`; any future enactment MUST allocate new version discriminators. |
| `HP-SIGNED-002` | `open` | Cryptographic caller admission MUST require a closed UTF-8 JSON `pulse-caller/v1` envelope verified via a detached OpenSSH SSHSIG signature over exact raw file bytes in namespace `pulse-caller-v1` against host-configured trusted signers; CLI flags, filenames, and env vars MUST NOT select or bypass trust anchors. |
| `HP-SIGNED-003` | `open` | Caller visibility MUST default to self-only when `visibility_sha256` is `null` (refusing any unpinned `--visibility-policy`). When non-null, `--visibility-policy` MUST match exact `visibility_sha256`, declare closed `pulse-visibility/v1` with matching `subject`, and filter the induced graph strictly to visible members with ZERO disclosure of hidden counts, markers, identifiers, or error locations. |
| `HP-SIGNED-004` | `open` | Multi-operator member composition (`member_sources`) MUST replace duplicated root `members` with 1–256 immutable `pulse-member-source/v1` JSON blobs (`embedded-json`, `host-file`, or `supplied-file`) bound via an independently admitted 1-to-1 `(safe publisher slug, preserved Binding.operator text)` bijection; source order MUST NOT act as precedence, duplicate keys refuse, and missing/withdrawn selected sources MUST refuse current structural qualification. |
| `HP-SIGNED-005` | `open` | Receiver contexts MUST enforce per-publisher `sequence` floors and equivocation detection (same sequence with different bytes -> refuse; lower sequence -> rollback refusal; known withdrawal cannot be revived by a stale host pin) and MUST hash exact supplied bytes rather than canonicalized re-serializations. |
| `HP-SIGNED-006` | `open` | Output envelopes MUST explicitly separate `snapshot.interpretation` (`last-received` vs. `historical`), `snapshot.knowledge` (`received-state-only`), explicit `evaluated_at`, and `refresh` (`unavailable` vs. `{state: "admitted", at, max_age_seconds}`), and MUST tag key/identity qualification distinctly as `qualified-at-evaluation` (requires fresh `0 <= evaluated_at - refresh.at <= max_age_seconds` + active valid status) vs. `historical-reference`. |
| `HP-SIGNED-007` | `open` | Projected `Seat.project` and `projects[]` MUST key uniquely by `(product, id)` with `{revision, sha256}` provenance matching `sources[]` so colliding project IDs (e.g. `location: "."`) across two visible products remain distinct without exposing raw host directories. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Staged Evaluation Pipeline (Unimplemented Successor Architecture)
1. **Caller & Host Admission:** Load host-configured trusted signers & caller execution binding -> verify detached SSHSIG (`pulse-caller-v1`) on `pulse-caller/v1` -> check `issued_at <= evaluated_at < expires_at`, `subject == --member`, `execution_binding` match, and optional pinned `pulse-visibility/v1`.
2. **Decode, Bounds & Digests:** Enforce closed encoding & bounds (`1 MiB`/root or JSON subordinate, `4096 B`/public DER, `16 MiB` total selected bytes, `<= 256` member sources/operators, `<= 1,000` projects, `<= 10,000` members, `<= 20,000` historical keys, `<= 10,000` naming entries/table, depth `<= 32`, nodes `<= 1,000,000`). Hash exact supplied bytes; repeated identical blobs count once; conflicting bytes for same digest refuse.
3. **Member Union & Structural Validation:** Resolve all `member_sources` (each `state: "active"` nonempty; `state: "withdrawn"` empty -> refuses current structure), verify 1-to-1 `(operator slug, operator_ref)` bijection, form disjoint union sorted by qualified key, and apply all v4 structural/graph/legacy-proof invariants.
4. **Optional Key & Naming Qualification:** Evaluate closed unions `product.identity_key_registry`, `product.name_registry`, and `member.identity_key` (`unavailable` vs. `selected`). Current `qualified-at-evaluation` requires `last-received` interpretation, finite positive `max_age_seconds`, fresh refresh (`0 <= evaluated_at - refresh.at <= max_age_seconds`), active status, and `not_before <= evaluated_at < not_after`. Missing optional key/name file omits optional `key`/`identity` without falsifying qualification; corrupt/mismatched bytes refuse the whole view.
5. **Audience-Scoped Projection:** Induce graph strictly on visible members; stop superior traversal before any hidden/unavailable node without skipping over it or emitting restricted-edge markers/counts; verify non-interference (adding/removing hidden members leaves all returned semantic fields, counts, order, and caller diagnostics invariant).

### Verdict Semantics
- `Admit`: Structurally valid admitted snapshot projected for the authenticated caller's visibility allowlist, with honest `snapshot` interpretation and per-seat `qualification` tags.
- `Refuse`: Any signature, expiry, binding, pin, equivocation, rollback, withdrawal, closed-shape, union, or corrupt-subordinate error refuses the entire query with zero partial output and zero hidden-member identifiers in diagnostics.
- `Close`: `unavailable` key/name registries (`not-admitted`, `not-published`, `module-contract-unavailable`), `refresh: {state: "unavailable"}`, `historical-reference` tags, and omitted hidden edges remain explicit non-claiming boundaries.

## 4. Wire / CLI / Config / Registry Contract

### Closed Signed-Caller & Visibility Contracts
| Object | Schema Literal | Exact Closed Fields |
| --- | --- | --- |
| Caller Envelope | `pulse-caller/v1` | `schema`, `subject` (`product/member`), `execution_binding`, `card_sources` (list `{product, revision, sha256}`), `visibility_sha256` (`sha256` \| `null`), `issued_at`, `expires_at` (detached SSHSIG in namespace `pulse-caller-v1`) |
| Visibility Policy | `pulse-visibility/v1` | `schema`, `subject` (MUST equal caller `subject`), `visible_members` (list qualified `product/member`; self always visible) |
| JSON Blob Union | — | `{kind: "embedded-json", text, sha256}` OR `{kind: "host-file", path, sha256}` OR `{kind: "supplied-file", package, revision, path, sha256}` (`Public Blob` allows `host-file` or `supplied-file` only) |
| New-Source Revision | — | `git:<40-lower-hex>` OR `sha256:<64-lower-hex>` (applies ONLY to `MemberSourceSelection.revision`, `supplied-file.revision`, and `IndexOperator.revision`; legacy pins retain `SPEC-004` grammar) |
| Member Source | `pulse-member-source/v1` | `schema`, `product`, `operator` (slug), `sequence` (uint `1..2^53-1`), `state` (`active`\|`withdrawn`), `members` |
| Normalized Key Index / Docs | `pulse-key-index/v2`, `pulse-operator-keys/v2` | Single normalized `index -> operator -> public-file` chain (`identity-keys/operators/<OP>.json`, `identity-keys/public/<OP>/<KEY_ID>.spki.der`); `KeyEntry` adds explicit `purpose`, `profile`, `algorithm` |
| Read-Only Name Registry | `pulse-name-registry/v1` | `schema`, `projects` (`{zone, project, product, state}`), `stars` (`{zone, product, primary_role, star, holder, state}`), `accounts` (`{mxid, holder, state}`) |
| Audience View (allocate new version on impl) | *(historical `pulse-view/v2`; future `v8+`)* | `schema`, `subject`, `sources`, `self`, `peers`, `direct_reports`, `descendants`, `superiors`, `projects` (`{product, id, source: {revision, sha256}, location}`), `observations: []`, `scope: "audience-scoped"`, `snapshot: {interpretation, knowledge, evaluated_at, refresh}` |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Non-Interference Boundary:** Adding or removing hidden members MUST NOT alter returned counts, order, or caller error locators; however, Pulse does NOT promise constant-time execution or secrecy of root provenance hashes already pinned in `pulse-caller/v1`, nor filesystem secrecy against same-UID readers of an unsanitized card.
- **Equivocation & Rollback Defense:** Pinning per-publisher `sequence` floors and exact byte digests detects silent rollback and equivocation; a stale host pin MUST NOT revive a known withdrawal.
- **No Confounded Expiry vs. Staleness:** Freshness check (`evaluated_at - refresh.at <= max_age_seconds`) and key validity check (`not_before <= evaluated_at < not_after`) MUST be evaluated independently so an expired key cannot hide behind stale refresh and a stale context cannot masquerade as an expired key.
- **No Imaginary Key Profiles:** Unadmitted algorithms (Ed25519 attestation, SLH-DSA) MUST fail closed (`module-contract-unavailable`) rather than substitute P-256 or fabricate certificates.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Review Correction / Control | Disposition | Expected Behavior (Future Executable Gate) |
| --- | --- | --- |
| Product/root collision (`HP-SIGNED-007`) | `open` (`prose`) | Two visible products both having project `beacon` at `.` stay distinct by `(product, id)`; hidden counterpart emits nothing |
| Non-slug `operator_ref` bijection (`HP-SIGNED-004`) | `open` (`prose`) | Safe publisher slug `operator-a` maps 1-to-1 to preserved `Operator A` without path interpolation; unadmitted/conflicting alias refuses |
| Historical vs. last-received & withdrawn (`HP-SIGNED-006`) | `open` (`prose`) | Fresh `last-received` yields `qualified-at-evaluation`; `historical` or withdrawn intact source yields `historical-reference` only |
| Expiry vs. staleness separation (`HP-SIGNED-006`) | `open` (`prose`) | Exclusive `evaluated_at == not_after` refuses even on fresh context; stale context inside validity interval refuses current qualification |
| Non-interference & discriminator protection (`HP-SIGNED-001`, `HP-SIGNED-003`) | `CONF-003`, `CONF-004` (shipped guard) | Shipped `haligward-pulse` refuses `--caller-binding` / `--visibility-policy` (`usage` exit 2) and retains shipped v5 / v2 contracts |

---

### SPEC-020: Deferred Messaging/Launcher Integration & Per-Member Migration Gates

- **Key:** `SPEC-020` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `8` · **Revision:** `r5` (`rev_i24t67ithfxerxb5uu3ok6qlvu`)
- **Grounded On:** `SPEC-002`, `SPEC-007`, `SPEC-017`
- **Supports:** `REG-001`

## 1. Abstract, Scope & Non-Goals

This specification defines the abstract external integration contract and per-member seven-stage migration state machine governing live transitions of conversational agents and sessionless services from legacy messaging bindings onto a new messaging domain/connection, while preserving logical member seats, prior work history, single-active-consumer custody, and reversible rollback.

### Scope
- Abstract integration interfaces between Haligward Pulse descriptors and two external subsystems (both explicitly **Out of Scope**): the External Messaging Transport / Onboarding Adapter and the External Supervised Session Host / Runtime Launcher.
- Complete 7-stage per-member migration FSM (`Prepared -> Registered -> Provisioned -> Qualified -> Cut over -> Proven -> Retired from active use`) for both conversational members and sessionless services.
- Inventory accounting discipline (`migrated`, `planned/parked`, `foreign-adoption-pending`, `blocked`), shared-room federation transition rules, and failure/rollback custody invariants.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Implementation & Live Qualification Status (`open`):** External messaging adapter integration and live per-member migration are **not enacted or qualified** by Haligward Pulse (`maturity: prose`). No live registration, room change, credential access, or session start is performed by Pulse.
- **External Messaging Transport & Onboarding Adapter (Out of Scope)** (e.g., Matrix homeserver and A2A messaging CLI/bridge): owns named connection isolation, secure bootstrap registration, room provisioning/JOINs, selector installation, inbox durability, and agent-card publication.
- **External Supervised Session Host & Runtime Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns profile installation/locks, single-active-consumer custody, idle wake, resumed inbox dispatch, and runtime enforcement of `service_session_forbidden`.
- **External Secret Store & Bootstrap Credential Provisioner (Out of Scope)** (e.g., OS Keychain or hardware KMS): holds registration tokens and messaging bearer tokens; agents MUST NEVER read raw bootstrap token values or substitute human credentials.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-MIG-001` | `decided` | Migration operational state (`Prepared` through `Retired`), rollout ledgers, and per-member qualification receipts MUST live exclusively in external native operational tracking systems, NEVER inside `product-card.yaml`. |
| `HP-MIG-002` | `decided` | Every inventoried identity MUST be explicitly accounted for as `migrated`, `planned/parked`, `foreign-adoption-pending`, or `blocked` (with named owner and dependency); partial migration MUST NOT be collapsed into a blanket "all migrated" claim, and parked members MUST remain parked without being started. |
| `HP-MIG-003` | `decided` | Registration MUST use ONLY the target's explicitly named connection and admitted secure bootstrap credential reference; human access tokens/passwords MUST NEVER be substituted, and an ambiguous or failed registration MUST halt that member's step without blind retry, journal deletion, speculative fallback naming, or old-account mutation. |
| `HP-MIG-004` | `decided` | Cutover MUST enforce single-active-consumer custody: at the member custodian's safe point, stop ONLY that member's old owned consumer and preserve its checkpoint BEFORE activating the target consumer and applying the reviewed per-member card delta (`SPEC-007`). Both old and new consumers MUST NEVER be active simultaneously, and NO foreign or peer session MAY be stopped. |
| `HP-MIG-005` | `decided` | Conversational member proof (`Proven`) MUST verify end-to-end: addressed peer event -> durable target inbox -> eligible idle wake -> resumed member read -> attributable reply in original topic, PLUS ordinary required owner-MXID message delivery (where required by admitted conversational policy), single active consumer, exact room IDs, and pinned target connection. |
| `HP-MIG-006` | `decided` | Sessionless service migration MUST enforce `service_session_forbidden` on any conversational launcher invocation, MUST retain `subscriptions: {required: [], self: []}` unless overridden by `selector_policy_ref` (NEVER inheriting conversational owner selectors or agent hooks), and MUST prove durable owned-runner handling and attributable result/health readback rather than conversational idle wake. |
| `HP-MIG-007` | `decided` | Post-cutover rollback MUST stop ONLY the new owned consumer first, restore the exact prior binding/card bytes (`SPEC-007`) and checkpoint, re-verify delivery on the old path, and record partial remote effects honestly WITHOUT deleting remote accounts or copying cross-server sync cursors, mailbox receipts, or leases. |
| `HP-MIG-008` | `decided` | Product default binding (`product.default_binding`) MUST NOT switch until every member relying on it has an explicit reviewed binding; room IDs/aliases MUST update independently of account domains (NEVER via global string search-and-replace over YAML or runtime state); shared cross-operator rooms MUST join by federation without assuming foreign membership or power changes. |
| `HP-MIG-009` | `open` | Live execution of all seven migration stages, external messaging onboarding adapter support for new tuples, host bootstrap token provisioning, and external launcher enforcement of `service_session_forbidden` remain open external prerequisites. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Seven-Stage Per-Member Migration FSM (External Operational Ledger)
```mermaid
stateDiagram-v2
  [*] --> Prepared
  Prepared --> Registered: secure bootstrap registration verified (N/A for non-chat service)
  Registered --> Prepared: rejected / ambiguous (old path preserved; no blind retry)
  Registered --> Provisioned: allowlisted rooms joined & selectors read back
  Provisioned --> Qualified: target inbox/runner staged (no dual live session)
  Qualified --> CutOver: safe point; stop old consumer -> start target -> apply card delta
  CutOver --> Proven: conversational wake/reply OR service durable result/health verified
  CutOver --> Prepared: rollback (stop new consumer -> restore exact prior bytes/checkpoint)
  Proven --> RetiredFromActiveUse: old consumer inactive, refs updated, old account preserved
```

### Conversational vs. Sessionless Service Stage Evidence
| Stage | Conversational Member Evidence | Sessionless Service Evidence |
| --- | --- | --- |
| `1. Prepared` | Old identity/binding/card rev, continuation refs, consumer owner, room/selector map, rollback record, single-live telemetry confirmed | Service owner, `service_contract_ref`, old runner/checkpoint, allowlisted project rooms, explicit selector policy (`[]` baseline), rollback record |
| `2. Registered` | Reserved target account created via secure route; full MXID + endpoint verified; distinguish `no-attempt` / `rejected` / `ambiguous` / `partial-storage` / `ready` | Chat service: exact reserved service account via secure route. Parent-native service: explicit `not-applicable` record (no account created) |
| `3. Provisioned` | Join target replacement rooms + federated shared rooms via authorized invites; install & read back `required` (including required owner MXIDs) & `self` selectors; zero Spaces/global rooms | Chat service: join allowlisted rooms ONLY; read back `required: []`, `self: []` (or explicit `selector_policy_ref`); zero owner/global defaults. Parent-native: verify native result interface |
| `4. Qualified` | Stage target membership, sender/address resolution, inbox durability, and launcher/hook/card handoff WITHOUT starting a second live session | Stage target runner config and health/result interface WITHOUT starting a second publisher or creating conversational hooks/profile |
| `5. Cut over` | Stop old consumer -> save checkpoint -> activate target consumer/profile -> apply reviewed per-member card delta (`SPEC-007`) | At durable checkpoint, stop old owned runner -> start new owned runner via service contract -> apply reviewed per-member card delta |
| `6. Proven` | Addressed peer event -> durable inbox -> idle wake -> resumed read -> attributable reply in topic + required owner message + 1 active consumer | Expected event/request handled durably with attributable result/health readback on target route + verified actual empty/policy selectors |
| `7. Retired from active use` | Announce mapping, update callers/cards, confirm zero active old dependency; preserve old account/rooms/state with hooks/consumer inactive (no deletion) | Confirm old runner inactive, new route proven, zero active old dependency, preserved old account/state (no deletion, no conversational hooks) |

### Verdict Semantics
- `Admit`: Every precondition and stage gate passes with verifiable operational readback from the external subsystem.
- `Refuse`: Missing bootstrap token, tuple/MXID/connection mismatch, ambiguous registration, dual active consumer, account-class conflict, implicit owner selector on a service, or `service_session_forbidden` halts migration cleanly while preserving prior working custody.
- `Close`: `planned/parked`, `foreign-adoption-pending`, `blocked`, and non-chat service `not-applicable` stages remain explicit pending/bounded dispositions.

## 4. Wire / CLI / Config / Registry Contract

### Abstract External Integration Interface Contract (Out of Scope)
| Integration Boundary | Required External Contract (Non-Normative Subsystems: Messaging Bridge, Session Host) |
| --- | --- |
| Identity & Onboarding Descriptor | Versioned descriptor carrying `(descriptor_schema, card_revision, card_sha256, qualified_member_key, naming_tuple, full_mxid, named_connection, audience_rooms, admission_refs)`; MUST reject tuple/MXID/connection mismatch before side effects. |
| Named Connection Isolation | Target named connection pins `(homeserver, server_name, credential_store)` independently of runtime profiles; changing one member's connection MUST NOT mutate any other running member. |
| Room Provisioning & Federation | Missing rooms MUST NOT trigger implicit auto-creation; shared federated rooms retain exact room IDs and join by federation without silent alias retargeting. |
| Notification & Wake Handoff | External session host propagates `(connection, full_mxid)` into hooks/bindings; busy delivery MUST NOT interrupt an active human draft. |
| Service Launch Guard | Passing any `role: service` / `responsibility: service` seat to a conversational agent launcher MUST refuse `service_session_forbidden` BEFORE hooks, session writes, or model invocation. |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Zero Credential Leakage:** Registration tokens and human credentials MUST stay inside the External Secret Store (Out of Scope); agents never print, read raw values of, or transfer bootstrap tokens.
- **No Account Takeover on Name Collision:** An already-existing messaging account without locally held admitted custody is an ownership conflict (`Refuse`), NEVER an invitation to reuse or take over.
- **No Cross-Server State Cloning:** Copying sync cursors, mailbox receipts, or session leases across homeservers corrupts ordering and fabricates receipts; pending old mail drains under the old account and new handoffs reference it explicitly.
- **No Unilateral Foreign Mutation:** Cross-operator members migrate solely under their owning operator's explicit acceptance; no membership, power, or deletion action is inferred on a peer operator's side.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Migration Contract | Conformance Evidence | Disposition |
| --- | --- | --- |
| Desired-card pilot delta & byte-exact rollback (`HP-MIG-001`, `HP-MIG-007`) | `CONF-001`, `CONF-002` (`card-v4-check-change`, `SPEC-007`) | Implemented & verified (`vectors`) for desired card snapshots only |
| Service zero-selector & runtime-none static checks (`HP-MIG-006`) | `CONF-001`, `CONF-004` (`services-v4.json`, `reject-service-owner-selector.json`, `reject-service-model.json`) | Implemented & verified (`vectors`) for card validation only |
| Runtime `service_session_forbidden` launcher control (`HP-MIG-006`) | `docs/fixtures/v4/full/operation-cases.json` | `open` — requires External Session Host / Launcher integration test |
| Live 7-stage registration, wake/reply, and rollback (`HP-MIG-003`–`005`, `HP-MIG-009`) | External operational qualification | `open` (`prose`) — requires external messaging adapter, bootstrap token, and custodian runbook |

---

### SPEC-021: Skill Distribution, Reproducible Build Attribution & External Scratch Discipline

- **Key:** `SPEC-021` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Depth:** `7` · **Revision:** `r5` (`rev_slzf5xuefh6r7eux6z7gmrvmce`)
- **Grounded On:** `SPEC-008`
- **Supports:** `CONF-005`, `REG-001`

## 1. Abstract, Scope & Non-Goals

This specification defines the normative build provenance, toolchain minimum, dependency pinning, third-party license distribution, external scratch/test-custody discipline, and repository-owned agent skill packaging boundary for Haligward Pulse (`haligward-pulse`).

### Scope
- Canonical CLI build commands (`cmd/haligward-pulse`, compatibility `cmd/pulse`, `cmd/card-v4-validate`, `cmd/card-v4-convert`, `cmd/card-v4-check-change`) with `-trimpath`, `-mod=readonly`, and `GOTOOLCHAIN=local`.
- Minimum Go toolchain floor (`Go >= 1.25.12`; `Go >= 1.26.5` on the 1.26 branch) enforcing the `os.Root` CVE-2026-39822 repair.
- Exact-commit executable attribution protocol via `git rev-parse HEAD`, `git status --porcelain`, and `go version -m` (accounting for linked-worktree `golang/go#58218`).
- Isolated external `0700` `TMPDIR` test custody (outside Git, under nonsymlink root/UID-owned non-group/world-writable ancestors) and `go test -race` + `go vet` qualification lanes.
- Repository-owned agent skill distribution (`agents/skills/haligward-pulse/SKILL.md` and `references/*.md`) vs. project-local symlinks and separate external profile adoption.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Agent Profile & Skill Installer (Out of Scope)** (e.g., operator profile manager or session host skill loader): repository-local links (`.codex/skills/haligward-pulse`, `.claude/skills/haligward-pulse`) reference repo documentation ONLY and MUST NOT imply global profile installation, runtime adoption, or execution authorization.
- **External CI/Build Fleet & Remote Test Offload Hosts (Out of Scope)**: offloading heavy `-race` suites to a secondary build workstation is an operator workflow bound locally; this spec defines only the platform-neutral toolchain, scratch ancestry, and verification invariants.
- **Reproducible-Build Bit-for-Bit Equivalence (Out of Scope)**: `go version -m` VCS stamping establishes source-revision attribution ONLY, not bit-for-bit reproducible builds across toolchains or OSes.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-BUILD-001` | `decided` | `go.mod` MUST declare a minimum Go version containing the `os.Root` containment repair for CVE-2026-39822 (`>= 1.25.12`, or `>= 1.26.5` on the 1.26 branch); builds MUST use `GOTOOLCHAIN=local`, `-trimpath`, and `-mod=readonly` so an unpatched local compiler refuses the build and checkout paths are not leaked into binaries. |
| `HP-BUILD-002` | `decided` | Before claiming an executable corresponds to a reviewed Git commit, the builder MUST check `git rev-parse HEAD` and `git status --porcelain` (clean before AND after build) and verify via `go version -m <BIN>` that `-trimpath=true`, `vcs.revision == <HEAD>`, and `vcs.modified=false`. Builders MUST NEVER forge or suppress VCS buildinfo; missing/mismatching stamps (including linked-worktree `golang/go#58218`) leave attribution unverified. |
| `HP-BUILD-003` | `decided` | All third-party runtime dependencies MUST be pinned in `go.mod`/`go.sum` (`go.yaml.in/yaml/v3 v3.0.5`, `github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1`, `github.com/oasisprotocol/curve25519-voi v0.0.0-20251114093237-2ab5a27a1729`, indirect `golang.org/x/sys v0.47.0`), and binary distributions MUST include `THIRD_PARTY_LICENSES.md`. |
| `HP-BUILD-004` | `decided` | Qualification MUST run all three lanes (`go test -p 2 -count=1 ./...`, `go test -race -p 2 -count=1 ./...`, and `go vet -p 2 ./...`) using an exclusive `0700` `TMPDIR` external to the Git checkout whose EVERY ancestor directory (up to `/`) is a nonsymlink directory owned by `root` or the invoking UID with `mode & 0o022 == 0`. Readers MUST NOT be weakened to accept shared world-writable `/tmp`. |
| `HP-BUILD-005` | `decided` | Build outputs, coverage profiles, Go caches (`GOCACHE`, `GOMODCACHE`), and scratch logs MUST remain strictly outside the Git working tree (never committed, and transient build artifacts kept in external scratch directories). |
| `HP-BUILD-006` | `decided` | The canonical CLI binary MUST be built from `./cmd/haligward-pulse`, while `./cmd/pulse` MUST remain a compatibility entrypoint with identical CLI semantics. The optional v3 integration test lane (`TestV3SuppliedCard`) MUST read `HALIGWARD_PULSE_V3_INTEGRATION_INPUT` (falling back to `CARD_V3_INTEGRATION_INPUT` and optional deprecated aliases) without persisting source data, and MUST report `SKIP` (never `PASS`) when unset. |
| `HP-BUILD-007` | `decided` | The repository-owned skill package (`agents/skills/haligward-pulse/SKILL.md` and `references/*.md`) MUST remain documentation-only (zero bundled binaries, zero real cards, zero embedded credentials); installing or linking the skill MUST NOT select a real input or authorize a build, write, or query. |
| `HP-BUILD-008` | `open` | Full dual-platform qualification requires running ordinary, `-race`, and `go vet` lanes on both macOS arm64 and Linux; live consumer skill adoption remains separate from repository availability. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Build & Attribution Verification Workflow
1. **Clean Source Pre-Check:** Run `git rev-parse HEAD` and verify `git status --porcelain` is empty.
2. **External Scratch Allocation:** Allocate external scratch directory (`0700`) under a trusted non-group/world-writable ancestry (e.g., `$HOME/Library/Caches/pulse-work.XXXXXX` on macOS or a private custody path on Linux).
3. **Hermetic Build:** Execute `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/<tool>" ./cmd/<tool>`.
4. **Post-Build Provenance Verification:** Inspect `go version -m "$SCRATCH/bin/<tool>"` confirming `-trimpath=true`, `vcs.revision == HEAD`, `vcs.modified=false`, and re-verify `git status --porcelain` is empty.
5. **Three-Lane Qualification:** Execute ordinary tests, `-race` tests, and `go vet` with `TMPDIR="$PRIVATE_0700_TMP"`, plus `git diff --check` and `git verify-commit HEAD`.

### Verdict Semantics
- `Admit`: Clean source, matching `go version -m` stamp, zero test/race/vet failures, zero whitespace errors, verified commit signature.
- `Refuse`: Older Go toolchain (refused by `GOTOOLCHAIN=local` + `go.mod`), dirty tree, mismatched/missing `vcs.revision` stamp, shared writable `TMPDIR` (failing ancestry check), or any test/race/vet failure.
- `Close`: Unselected optional `TestV3SuppliedCard` integration lane (`SKIP`), unverified secondary OS platform (`Linux` when tested only on macOS arm64), and unverified downstream operator adoption remain explicitly unbounded/pending.

## 4. Wire / CLI / Config / Registry Contract

### Canonical Build & Verification Command Table
| Artifact / Lane | Exact Command | Output / Gate |
| --- | --- | --- |
| `haligward-pulse` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/haligward-pulse" ./cmd/haligward-pulse` | External scratch binary (`cmd/pulse` compat identical) |
| `card-v4-validate` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/card-v4-validate" ./cmd/card-v4-validate` | External scratch binary |
| `card-v4-convert` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/card-v4-convert" ./cmd/card-v4-convert` | External scratch binary |
| `card-v4-check-change` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/card-v4-check-change" ./cmd/card-v4-check-change` | External scratch binary |
| Provenance Check | `git rev-parse HEAD && git status --porcelain && go version -m "$SCRATCH/bin/haligward-pulse"` | Requires `-trimpath=true`, `vcs.revision==HEAD`, `vcs.modified=false` |
| Ordinary Test Lane | `TMPDIR="$PRIVATE_0700_TMP" go test -p 2 -count=1 ./...` | All packages green (`0` fails; unselected external lane `SKIP`) |
| Race Test Lane | `TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./...` | `0` data races across all packages |
| Static Vet Lane | `TMPDIR="$PRIVATE_0700_TMP" go vet -p 2 ./...` | `0` diagnostics |
| Coverage Lane | `TMPDIR="$PRIVATE_0700_TMP" go test -coverprofile="$SCRATCH/coverage.out" ./...` | External coverage profile only |
| Git Hygiene | `git diff --check && git verify-commit HEAD` | Clean whitespace + verified SSH commit signature |

### Repository Skill Package Inventory (`agents/skills/haligward-pulse/`)
- `SKILL.md`: Top-level read-only usage guide, explicit input boundaries, trust limits, and nearby refusals.
- `references/build-and-tools.md`, `query-contract.md`, `validator.md`, `converter.md`, `change-check.md`, `governance.md`, `environment-v5.md`, `naming.md`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Unpatched Toolchain Rejection:** Enforcing `go 1.25.12` + `GOTOOLCHAIN=local` prevents silently compiling against older Go stdlib `os.Root` implementations vulnerable to CVE-2026-39822.
- **Linked-Worktree Attribution Pitfall (`golang/go#58218`):** Because some Go builds inside linked worktrees stamp an enclosing `.git` repo instead of the worktree head, exact-commit attribution MUST inspect `go version -m` on the built binary and report any discrepancy rather than inferring attribution from the working directory.
- **No Weakening of Reader Ancestry Checks:** Shared `/tmp` (`01777`) violates the `mode & 0o022 == 0` ancestor check. Test helpers canonicalize ONLY their own allocated `testing.T.TempDir()` path (handling OS aliases such as macOS `/var -> /private/var`) while preserving deliberately unsafe test inputs unchanged.
- **Zero Repo Contamination:** Keeping binaries, coverage files, and caches in external scratch directories prevents accidental secret, artifact, or local-path commits.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Verification | Gate |
| --- | --- | --- | --- |
| Toolchain floor & pinned dependencies (`HP-BUILD-001`, `HP-BUILD-003`) | `CONF-005` | `go.mod`, `go.sum`, `THIRD_PARTY_LICENSES.md`, `internal/cardv4/effects_test.go` | Unadmitted dependencies fail static scan; Go `< 1.25.12` refused by `GOTOOLCHAIN=local` |
| Build provenance & external scratch (`HP-BUILD-002`, `HP-BUILD-004`, `HP-BUILD-005`) | `CONF-005` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./...` + `go version -m` | `-race` and `go vet` green under private `0700` ancestry; zero untracked build files in Git |
| CLI compat & skill integrity (`HP-BUILD-006`, `HP-BUILD-007`) | `CONF-003`, `CONF-005` | `cmd/haligward-pulse/main_test.go`, `internal/cardtest/capture_test.go` | `cmd/haligward-pulse` & `cmd/pulse` identical; skill docs contain zero real cards/credentials |

---

## 5. SSOT Registries & Schemas

### REG-001: Closed Rule Registry, Open Inputs & Implementation/Adoption Boundary Register

- **Key:** `REG-001` · **Type:** `registry` · **State:** `accepted` · **Support:** `supported` · **Depth:** `9` · **Revision:** `r5` (`rev_6a4lrrvn3ki2wdgeewaybnl3oy`)
- **Grounded On:** `SPEC-016`, `SPEC-019`, `SPEC-020`, `SPEC-021`
- **Supports:** `CONF-005`

## 1. Abstract, Scope & Non-Goals

This closed registry (`REG-001`) provides the single source of truth (SSOT) enumerating ALL normative Haligward Pulse schema discriminators, CLI exit codes, deterministic refusal codes across all packages (`internal/cardv4`, `internal/cardpublish`, `internal/pulse`, `cmd/*`), and the maintained register of open external inputs and honest implementation-vs-adoption boundaries.

### Scope
- Closed registry of all shipped and deferred `schema` discriminators across card formats, manifests, extensions, descriptors, and query views.
- Closed registry of CLI exit codes (`0`, `1`, `2`, `3`) and exhaustive deterministic refusal rule identifiers (`RULE <name>: <safe_location>`).
- Authoritative Open-Input & Implementation/Adoption Boundary Register separating what is implemented and vector-verified (`CONF-001`–`CONF-005`) from what remains deferred, historical, or externally gated.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Not an Operational Grant:** Listing an identifier, schema version, or open external dependency in this registry MUST NOT be interpreted as implementing, activating, or authorizing any deferred or external capability.
- **External Subsystems (All Out of Scope):** External Messaging Transport & Account Registry, External Supervised Session Host & Agent Launcher, External Key Custody & Secret Store, External Authority/Grant/Namespace Allocator, and External VCS/Snapshot Custodian remain strictly outside Haligward Pulse.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-REG-001` | `decided` | Every shipped Haligward Pulse tool MUST recognize ONLY the schema discriminators explicitly marked `shipped` for its selected mode in Section 4 and MUST fail closed (`unsupported_schema` or `not-a-product-card/v3-document`) on any unrecognized or `deferred` discriminator. |
| `HP-REG-002` | `decided` | Every refusal emitted by a Haligward Pulse binary MUST use a closed implementation-owned rule identifier from Section 4, accompanied ONLY by a safe indexed location (`$` or JSONPath-style index) and empty stdout (except transport `output_write`). |
| `HP-REG-003` | `decided` | Every open external dependency in Section 4 (`state: open`) MUST remain explicitly fail-closed until its complete wire contract, trust anchor, and operational custody are independently admitted; fixture passes MUST NEVER be reported as live operator adoption or dual-implementation proof. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Implementation vs. Adoption Maturity Separation
Every capability in Haligward Pulse tracks FOUR independent gates that MUST NEVER be collapsed:
1. **Specification Accepted (`prose`):** Clean-room RFC 2119 + 8174 contract accepted on the knowledge DAG.
2. **Code Implemented & Vector-Verified (`vectors`):** Production Go implementation passes all positive, intended-negative, and no-effect controls under `-race` and `go vet` (`CONF-001`–`CONF-005`).
3. **Dual-Implementation Cross-Verified (`dual-impl`):** Independent second stack passes the same conformance corpus (currently `0` specs at `dual-impl`).
4. **Live Operator Adoption Qualified (`live-verified`):** Real custodian inputs, target OS platforms (macOS + Linux), and downstream consumer integrations qualified end-to-end (currently separate from repository qualification).

### Closed Exit Code Semantics
| Exit Code | Verdict | Meaning | Stdout | Stderr |
| --- | --- | --- | --- | --- |
| `0` | `Admit` | Selected operation succeeded cleanly | Exact deterministic receipt (`valid`, `converted`, `change-valid`) or complete JSON + `\n` | Empty |
| `1` | `Refuse` | Contract, schema rule, digest pin, trust ancestry, layout, caller, target, preservation, rollback, or pre-rename publication refusal (or stdout `output_write`) | Empty (except interrupted `output_write`) | `RULE <rule>: <safe_location>\n` |
| `2` | `Refuse` | CLI usage error, unreadable file/root/manifest, UTF-8/YAML parse error, forbidden YAML construct, collection shape, raw byte/nesting/node limit, or wrong v3 discriminator | Empty | `RULE <rule>: <safe_location>\n` |
| `3` | `Close` (Post-Commit) | `card-v4-convert` ONLY (`SPEC-006`): atomic rename succeeded (`Published=true`), destination directory fsync failed (`Durable=false`) | Empty | `RULE publication_complete_durability_unconfirmed: $\n` |

## 4. Wire / CLI / Config / Registry Contract

### Closed Schema Discriminator Registry
| Discriminator | Status | Governing SPEC | Consumers / Notes |
| --- | --- | --- | --- |
| `product-card/v3` | `shipped` | `SPEC-003`, `SPEC-012` | `card-v4-validate --version 3`, `card-v4-convert` source, `haligward-pulse` (`default`, `environment`, `discovery`, `hierarchy`, `routes`, `governance`) |
| `product-card/v4` | `shipped` | `SPEC-004`, `SPEC-005`, `SPEC-006`, `SPEC-007`, `SPEC-012` | `card-v4-validate`, `card-v4-convert` output, `card-v4-check-change`, `haligward-pulse` (`default`, `hierarchy`, `routes`, `governance`) |
| `product-card/v5` | `shipped` | `SPEC-014`, `SPEC-015`, `SPEC-016` | `haligward-pulse` (`governance`, `environment` self & `--member`). Supersedes tentative `SPEC-019` allocation. |
| `company-card/v1` | `shipped` | `SPEC-010`, `SPEC-009` | `haligward-pulse` (`environment`, `discovery`) |
| `pulse-sources/v1` | `shipped` | `SPEC-010` | JSON manifest for `haligward-pulse --view discovery` |
| `pulse-member-environment/v1` | `shipped` | `SPEC-009`, `SPEC-016` | Optional closed member `pulse` extension (v3, company-v1, v5 conversational agents) |
| `pulse-view/v1` | `shipped` | `SPEC-008` | Default self-only query output (v3, v4) |
| `pulse-view/v2` | `shipped` | `SPEC-009`, `SPEC-010` | Legacy self `environment` (v3, company-v1) & multi-card `discovery` output |
| `pulse-view/v3` | `shipped` | `SPEC-011` | One-card `hierarchy` output (v3, v4) |
| `pulse-view/v4` | `shipped` | `SPEC-013` | Declared `routes` output (v3, v4) |
| `pulse-view/v5` | `shipped` | `SPEC-015` | Declared `governance` output (v3, v4, v5) |
| `pulse-view/v6` | `shipped` | `SPEC-016` | V5 self `environment` output (`pulse-environment/v1`) |
| `pulse-view/v7` | `shipped` | `SPEC-016` | V5 explicit `--member` target `environment` output (`pulse-environment/v2`) |
| `pulse-environment/v1` | `shipped` | `SPEC-009`, `SPEC-016` | Self environment payload (non-null chat `a2a.agent`/`resolved_name`) |
| `pulse-environment/v2` | `shipped` | `SPEC-016` | Target environment payload (nullable `a2a.agent`/`resolved_name` for non-chat targets) |
| `a2a-agent-dm/v1` | `shipped` | `SPEC-013` | Directed declaration-only DM route descriptor |
| `project-star-v1` | `deferred` (`open`) | `SPEC-017` | Compact naming scheme; unimplemented, refused by shipped v4/v5 |
| `pulse-key-index/v1`, `pulse-operator-keys/v1`, `pulse-key-verification/v1` | `deferred` (`open`) | `SPEC-018` | Proposed host key registry & `pulse verify`; unimplemented |
| `pulse-caller/v1`, `pulse-visibility/v1`, `pulse-member-source/v1`, `pulse-key-index/v2`, `pulse-operator-keys/v2`, `pulse-name-registry/v1` | `historical` (`open`) | `SPEC-019` | Historical signed-caller successor design; unimplemented (allocate fresh card/view versions on future enactment) |

### Exhaustive Closed Deterministic Refusal Code Registry
- **Parser, Encoding & Bounds (`internal/cardv4`, exit `2`):** `raw_byte_limit`, `utf8_invalid`, `yaml_parse`, `multiple_documents`, `non_string_key`, `duplicate_key`, `explicit_tag`, `yaml_alias`, `yaml_merge`, `nesting_limit`, `node_limit`, `object_shape`, `null_value`, `not-a-product-card/v3-document`.
- **FORMAT v3.1 Mapped Rules (`internal/cardv4`, exit `1`):** `R1`, `R2`, `R3`, `R4`, `R5`, `R6`, `R7`, `R8`, `R9`, `R10`, `R11`, `R12`, `R13`, `R14`, `R15`, `R16`, `room_declaration`.
- **V4 / V5 Schema, Privacy, Relations & Public Keys (`internal/cardv4`, exit `1`):** `unknown_field`, `missing_field`, `required_nonempty`, `enum_value`, `text_format`, `relative_path`, `projects_limit`, `members_limit`, `principals_limit`, `owners_limit`, `superior_hop_limit`, `credential_field_forbidden`, `secret_value_forbidden`, `live_state_forbidden`, `host_prefixed_id`, `retired_workspace`, `company_project_forbidden`, `duplicate_member`, `duplicate_project`, `duplicate_external`, `duplicate_principal`, `duplicate_contact`, `duplicate_owner`, `duplicate_public_key`, `duplicate_resolved_identity`, `external_self_product`, `host_project_anchor`, `binding_reference`, `connection_reference`, `profile_reference`, `project_reference`, `principal_reference`, `meta_keeper_reference`, `binding_connection_mismatch`, `binding_domain_mismatch`, `profile_source`, `profile_version_incompatible`, `scope_role`, `reporting_line`, `reporting_cycle`, `reviewer_independence`, `staffing_manager_only`, `a2a_contract`, `route_contract`, `topology_contract`, `room_declaration`, `service_profile_forbidden`, `service_staffing_forbidden`, `service_independent_of_producer_forbidden`, `service_chat_admission_forbidden`, `service_runtime_forbidden`, `service_selector_policy_required`, `service_native_result_forbidden`, `parent_native_a2a_forbidden`, `parent_native_selector_policy_forbidden`, `native_result_required`, `nonchat_legacy_forbidden`, `logical_source_required`, `legacy_source_missing`, `legacy_source_invalid`, `legacy_source_key_missing`, `legacy_source_key_mismatch`, `legacy_source_connection_mismatch`, `legacy_source_mismatch`, `source_digest_mismatch`, `star_reservation_required`, `star_reservation_conflict`, `localpart_overflow`, `public_key_combination`, `public_key_encoding`, `public_key_point`, `public_key_id`, `public_key_digest`, `public_key_validity`, `declared_state_future`, `evaluation_time`, `environment_selector_format`, `environment_path_format`.
- **Layout, Conversion & Pilot Change (`internal/cardv4`, exit `1`):** `path_root_escape`, `path_symlink_escape`, `path_symlink_cycle`, `path_symlink_unreadable`, `layout_missing`, `layout_type`, `layout_unreadable`, `conversion_product_preservation`, `conversion_connection_preservation`, `conversion_binding_preservation`, `conversion_external_preservation`, `conversion_project_preservation`, `conversion_member_preservation`, `conversion_identity_preservation`, `conversion_path_preservation`, `conversion_profile_selection_preservation`, `conversion_selector_ownership_preservation`, `conversion_required_selectors_preservation`, `conversion_source_pin_preservation`, `conversion_station_preservation`, `conversion_extension_unsupported`, `conversion_external_mapping_required`, `conversion_host_project`, `conversion_location_disposition_required`, `conversion_interrupted`, `forbidden_registration_attempt`, `snapshot_digest_mismatch`, `pilot_member_missing`, `nonpilot_preservation`, `rollback_bytes_mismatch`.
- **Atomic Publication (`internal/cardpublish`, exit `1` / exit `3`):** `publication_inputs`, `publication_root_escape_or_unreadable`, `publication_directory_unreadable`, `publication_source_alias`, `publication_destination_unreadable`, `publication_destination_type`, `publication_leftover_temp`, `publication_temp_create`, `publication_write`, `publication_temp_sync`, `publication_close`, `publication_rename`, `publication_cleanup_failed`, `publication_durability_unconfirmed` / `publication_complete_durability_unconfirmed` (exit `3`).
- **Pulse Query (`internal/pulse`, exit `1` / exit `2`):** `usage` (exit 2), `input_path`, `input_trust`, `input_limit`, `input_unreadable`, `source_manifest_invalid`, `source_digest`, `source_conflict`, `source_reference_mismatch`, `source_unreferenced`, `remote_source_unsupported`, `unsupported_schema`, `card_invalid`, `environment_invalid`, `identity_conflict`, `relation_conflict`, `caller_context`, `caller_unknown`, `caller_ambiguous`, `self_project_missing`, `target_unknown`, `target_ineligible`, `target_forbidden`, `output_encoding`, `output_write`.
- **CLI Wrapper (`cmd/*`, exit `2` / `1`):** `usage`, `input_unreadable`, `input_root_unreadable`, `snapshot_unreadable`, `layout_root_required`, `layout_root_unreadable`, `publication_root_unreadable`, `source_manifest_unreadable`, `source_manifest_invalid`, `source_path_escape`, `source_unreadable`, `source_invalid`, `source_digest_mismatch`, `reservations_invalid`, `conversion_inputs_missing`, `conversion_inputs_unreadable`, `conversion_inputs_invalid`, `conversion_source_base_mismatch`, `conversion_destination_base_mismatch`, `internal_error`.
- **External Launcher Contract (Out of Scope):** `service_session_forbidden`.

### Open Inputs & Honest Implementation/Adoption Boundary Register
| Open Input | Governing SPEC | Current Status | Fail-Closed Treatment |
| --- | --- | --- | --- |
| Cryptographic caller auth (`pulse-caller/v1`) & visibility allowlist | `SPEC-019` | Unimplemented (`prose`) | Shipped CLI uses `--local-unsigned` with explicit `single-user local trust` warning and refuses signed flags (`usage`) |
| Compact zone naming resolver & atomic CAS zone allocator (`project-star-v1`) | `SPEC-017` | Owner naming chosen; resolver/allocator unimplemented (`prose`) | Shipped v4/v5 retain `domain-star-v1`/`legacy-exact` and refuse `project-star-v1` |
| Shared product host, cross-operator key registry & `pulse verify` | `SPEC-018` | Proposal (`prose`); bilateral trust & grant verifier unimplemented | Shipped v4/v5 refuse registry fields; no verifier enacted |
| External key-custody vault enrollment mapping (schema-2 P-256) | `SPEC-018`, `SPEC-019` | Public contract fixture only; real member-to-record unassigned | Zero key provisioning or private store access |
| Governance authenticated intake & protected issuer pinning | `SPEC-014`, `SPEC-015` | Public point parsing shipped (`vectors`); intake/pinning separate | Card replacement never refreshes protected issuer pins or implies signing authority |
| Human caller authentication & station registry | `SPEC-015` | Out of scope of governance MVP | Humans never match as Pulse callers |
| V5 canonical environment live adoption & external manager launch readback | `SPEC-016` | Reader shipped (`vectors`); live launch/readback separate | Staging, canonical card swap, and live profile/model readback remain distinct gates |
| External messaging onboarding adapter & bootstrap registration token | `SPEC-020` | External subsystem (`open`) | Retain working legacy paths until secure bootstrap & adapter qualification complete |
| Complete per-operator inventory & 7-stage live migration | `SPEC-020` | Not qualified (`prose`) | Track every identity explicitly (`migrated` / `planned/parked` / `foreign-adoption-pending` / `blocked`) |
| Dual-platform Linux `-race`/`os.Root` qualification & downstream skill adoption | `SPEC-005`, `SPEC-021` | Verified natively on macOS arm64; Linux & consumer adoption separate | Report tested platform explicitly; never claim unqualified Linux/live status |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Closed Registry Anti-Drift:** Any new schema version, exit code, or refusal rule added to Go code MUST be registered here and paired with a positive/negative oracle in `CONF-001`–`CONF-005` before acceptance.
- **No Premature Maturity Claims:** Zero specifications may be marked `dual-impl` or `live-verified` while only a single Go implementation on macOS arm64 has executed synthetic fixtures.
- **Public-By-Default Registry Hygiene:** All entries in `REG-001` use neutral identifiers and abstract out-of-scope boundaries with zero legacy brand strings, private domains, personal names, or credentials.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Registry Section | Linked Executable Suites | Verification Command |
| --- | --- | --- |
| V3/V4 schema & refusal codes | `CONF-001` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/cardv4 ./cmd/card-v4-validate` |
| Conversion, atomic publication & change-check codes | `CONF-002` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/cardpublish ./cmd/card-v4-convert ./cmd/card-v4-check-change` |
| Pulse query, discovery, hierarchy & routes codes | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse ./cmd/haligward-pulse` |
| V5 public keys, governance & bounded environment codes | `CONF-004` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/cardv4 ./internal/pulse -run "TestV5|TestGovernance|TestEnvironmentV5"` |
| Naming vectors, static import admission & build discipline | `CONF-005` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./... && go vet -p 2 ./...` |

---

## 7. Executable Conformance Suites

### CONF-001: V3/V4 Product-Card Conformance Corpus & Refusal Oracles

- **Key:** `CONF-001` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Depth:** `4` · **Revision:** `r5` (`rev_ehsghf2eeamif7zokswa4syqhy`)
- **Grounded On:** `SPEC-003`, `SPEC-004`
- **Supports:** `SPEC-005`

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

---

### CONF-002: Conversion, Atomic Publication & Pilot Change-Check Conformance Suite

- **Key:** `CONF-002` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Depth:** `8` · **Revision:** `r3` (`rev_5ey6iniaczxgr46zdw7hnvgldy`)
- **Grounded On:** `SPEC-006`, `SPEC-007`

## 1. Abstract, Scope & Non-Goals

This executable conformance vector suite (`CONF-002`) verifies lossless `product-card/v3` to `product-card/v4` conversion (`SPEC-006`), `os.Root`-confined atomic destination publication (`internal/cardpublish`), and read-only three-snapshot pilot change and byte-exact rollback verification (`SPEC-007`).

### Conformance Metadata
- **Vector Paths (`vector_path`):** `docs/fixtures/v4/full/expectations.json`, `internal/cardv4/conversion_test.go`, `internal/cardv4/conversion_vectors_test.go`, `internal/cardv4/change_test.go`, `internal/cardpublish/publication_test.go`, `internal/cardpublish/boundary_test.go`, `cmd/card-v4-convert/main_test.go`, `cmd/card-v4-check-change/main_test.go`
- **Primary Runner Tool (`runner_tool`):** `TOOL-005` (`go test -race -count=1 ./internal/cardv4 ./internal/cardpublish ./cmd/card-v4-convert ./cmd/card-v4-check-change`), `TOOL-003` (`card-v4-convert`), and `TOOL-004` (`card-v4-check-change`)

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Live Rollback & Account Cutover (Out of Scope)** (`SPEC-020`): Passing `CONF-002` proves desired-card conversion, atomic local file publication, and byte-exact rollback comparison ONLY; it does NOT execute live registration, session cutover, or external rollback.
- **External Storage Hardware Crash Testing (Out of Scope)**: Fault-injected directory-fsync failures (`exit 3`) verify software reporting (`Published=true, Durable=false`) via unexported test seams; hardware power-loss durability remains external.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONF2-001` | `decided` | Conversion conformance MUST assert canonical byte-exact JSON output (sorted keys, 2-space indent, single trailing newline), preserved `station`/selector multiplicity/logical keys/rooms, and refusal of case-variant `ConversionInputs` keys and unsupported v3 extensions. |
| `HP-CONF2-002` | `decided` | Atomic publication conformance MUST exercise every fault point via unexported test seams (write, short-write, file-fsync, close, rename, directory-fsync exiting `3`, cleanup failure, leftover temp, source inode alias, destination symlink, trailing-separator escape) with paired valid neighbors and exact post-fault filesystem state assertions. |
| `HP-CONF2-003` | `decided` | Pilot change-check conformance MUST assert `$[0]`/`$[1]`/`$[2]` snapshot locations, valid pilot-only delta acceptance, non-pilot mutation refusal (`nonpilot_preservation`), equivalent-whitespace rollback refusal (`rollback_bytes_mismatch`), and zero file modification. |
| `HP-CONF2-004` | `decided` | Production `cmd/card-v4-convert`, `cmd/card-v4-check-change`, and `internal/cardpublish` MUST pass static source/API admission denying network, process, registration, and public fault-activation hooks, verified by inert known-violation controls. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

- `Admit`: All conversion, publication, boundary, and change-check subtests pass under both `go test -count=1` and `go test -race -count=1` with zero data races and zero unexpected file mutations.
- `Refuse`: Any mismatched rule, exit code (`0`/`1`/`2`/`3`), non-empty refusal stdout, leaked input value, or unexpected filesystem mutation fails the suite.
- `Close`: External live cutover/rollback execution and Linux platform qualification remain outside this repository test suite.

## 4. Wire / CLI / Config / Registry Contract

```text
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 \
  ./internal/cardv4 -run "TestConvert|TestConversion|TestCheckChange"
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 \
  ./internal/cardpublish ./cmd/card-v4-convert ./cmd/card-v4-check-change
```

### Executable Suite Matrix
| Test File | Governing SPEC | Covered Oracles & Refusal Codes |
| --- | --- | --- |
| `internal/cardv4/conversion_test.go`, `conversion_vectors_test.go` | `SPEC-006` | `conversion_interrupted`, `forbidden_registration_attempt`, `conversion_extension_unsupported`, `conversion_station_preservation`, `conversion_selector_ownership_preservation`, canonical JSON byte equality |
| `internal/cardpublish/publication_test.go`, `boundary_test.go` | `SPEC-006` | `publication_leftover_temp`, `publication_source_alias`, `publication_destination_type`, `publication_write`, `publication_temp_sync`, `publication_close`, `publication_rename`, `publication_cleanup_failed`, `publication_durability_unconfirmed`, `publication_root_escape_or_unreadable` |
| `cmd/card-v4-convert/main_test.go` | `SPEC-006` | End-to-end CLI `converted` receipt (exit `0`), exit `3` `publication_complete_durability_unconfirmed`, `conversion_inputs_invalid`, `conversion_source_base_mismatch`, `conversion_destination_base_mismatch` |
| `internal/cardv4/change_test.go`, `cmd/card-v4-check-change/main_test.go` | `SPEC-007` | `change-valid` receipt (exit `0`), `$[0]`/`$[1]`/`$[2]` `snapshot_digest_mismatch`, `pilot_member_missing`, `nonpilot_preservation`, `rollback_bytes_mismatch`, `reservations_invalid`, `source_manifest_invalid` |

## 5. Honest Threat Model, Security & Access Control Invariants

- Fault injection hooks live exclusively behind unexported internal test seams; `internal/cardpublish/boundary_test.go` verifies zero exported fault flags, env vars, or build tags in production code.
- All fixture files are copied into isolated `testing.T.TempDir()` trees under private `0700` `TMPDIR`; repository fixture files remain untouched.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Gate | Tooling | Expected Verdict |
| --- | --- | --- |
| Ordinary + `-race` + `go vet` | `TOOL-005`, `TOOL-003`, `TOOL-004` | PASS (`0` fails, `0` races, `0` vet warnings) |
| Static capability & inventory check | `internal/cardpublish/boundary_test.go`, `internal/cardv4/effects_test.go` | PASS (inert denied plants caught; production sources clean) |

---

### CONF-003: Pulse Local Query, Environment, Discovery, Hierarchy & Routes Conformance Suite

- **Key:** `CONF-003` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Depth:** `11` · **Revision:** `r3` (`rev_74okc5xi4hoiyzlmejssn5fofu`)
- **Grounded On:** `SPEC-008`, `SPEC-009`, `SPEC-010`, `SPEC-011`, `SPEC-012`, `SPEC-013`

## 1. Abstract, Scope & Non-Goals

This executable conformance vector suite (`CONF-003`) verifies all shipped v1–v4 read-only `haligward-pulse` (compatibility `pulse`) query projections: local unsigned self query (`SPEC-008`), legacy declared self environment (`SPEC-009`), company inventory and multi-source discovery (`SPEC-010`), one-card hierarchy (`SPEC-011`), paired room metadata projection (`SPEC-012`), and declared DM and room routes (`SPEC-013`).

### Conformance Metadata
- **Vector Paths (`vector_path`):** `internal/pulse/testdata/discovery-base-v2.json`, `internal/pulse/testdata/legacy-v3-environment.json`, `internal/pulse/testdata/legacy-company-environment.json`, `internal/pulse/testdata/before-routes-v3-self.json`, `internal/pulse/testdata/before-routes-v4-self.json`, `internal/pulse/testdata/before-routes-v3-hierarchy.json`, `internal/pulse/testdata/before-routes-v4-hierarchy.json`, `internal/pulse/pulse_test.go`, `internal/pulse/env_test.go`, `internal/pulse/environment_test.go`, `internal/pulse/discovery_test.go`, `internal/pulse/discovery_input_test.go`, `internal/pulse/hierarchy_test.go`, `internal/pulse/routes_test.go`, `internal/pulse/root_trust_test.go`, `internal/pulse/reporting_precedence_test.go`, `internal/pulse/federation_test.go`, `internal/pulse/v4_test.go`, `cmd/haligward-pulse/main_test.go`
- **Primary Runner Tool (`runner_tool`):** `TOOL-005` (`go test -race -count=1 ./internal/pulse ./cmd/haligward-pulse`) and `TOOL-001` (`haligward-pulse`)

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Cryptographic Caller Attestation & Messaging Delivery (Out of Scope)** (`SPEC-019`, `SPEC-020`): `CONF-003` verifies single-UID local-unsigned query behavior and refusal of unsupported signed-caller flags; it does NOT qualify cryptographic caller verification, shared-display clients, or Matrix room JOINs.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONF3-001` | `decided` | Trust-boundary tests MUST verify `uid != euid`, nonsymlink ancestry, root/UID directory ownership, `mode & 0o022 == 0` write restrictions, regular-file checks (refusing symlinks/FIFOs/dirs), `1 MiB` byte limit, and exact `sha256:` content pinning (`input_trust`, `input_path`, `input_limit`, `source_digest`). |
| `HP-CONF3-002` | `decided` | Caller-context tests MUST verify `HALIGWARD_PULSE_AGENT` -> compat aliases -> `A2A_AGENT` precedence, exact bare-localpart matching, cross-homeserver `caller_ambiguous` refusal, `caller_unknown`, and refusal of unsupported signed/policy selectors (`usage` exit `2`). |
| `HP-CONF3-003` | `decided` | Discovery and hierarchy tests MUST verify `company-card/v1` + `pulse-sources/v1` composition, read-root confinement, 32-card/16-MiB/10,000-member/64-hop budgets, `relation_conflict` precedence over `input_limit`, external keeper alias preservation, and 7-field summary minimization. |
| `HP-CONF3-004` | `decided` | Routes tests MUST verify closed 19-field `pulse-view/v4`, exact `a2a-agent-dm/v1` symmetric `pair_key` invariance, reason precedence (`non_chat` > `caller_class_unsupported` > `target_class_unsupported`), outgoing MXID `identity_conflict`, paired `RoomDeclaration` replacement, bytewise null-first sorting, and exact 8-field deduplication. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

- `Admit`: Every golden snapshot comparison (`pulse-view/v1`..`v4`), negative refusal (`RULE <name>: $\n` + empty stdout + exact exit code `1`/`2`), and zero-mutation assertion passes under `-race`.
- `Refuse`: Any schema drift, leaked field (`homeserver`, hidden peer env), wrong precedence, or race condition fails the suite.
- `Close`: Requires an owner-held `0700` `TMPDIR` whose ancestors satisfy `mode & 0o022 == 0` (shared `/tmp` deliberately fails ancestry checks).

## 4. Wire / CLI / Config / Registry Contract

```text
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./internal/pulse ./cmd/haligward-pulse
TMPDIR="$PRIVATE_0700_TMP" go vet -p 2 ./internal/pulse ./cmd/haligward-pulse
```

### Executable Suite Matrix
| Test Suite | Governing SPEC | Key Assertions |
| --- | --- | --- |
| `cmd/haligward-pulse/main_test.go`, `internal/pulse/env_test.go`, `pulse_test.go`, `v4_test.go` | `SPEC-008` | `pulse-view/v1` v3/v4 self-only, env fallback precedence, CLI exit `0`/`1`/`2`, hidden-data invariance |
| `internal/pulse/root_trust_test.go` | `SPEC-008`, `SPEC-010` | Ancestor symlink/owner/mode/UID trust refusals (`input_trust`) |
| `internal/pulse/environment_test.go` | `SPEC-009` | `pulse-view/v2` + `pulse-environment/v1` complete/incomplete states, `working_root` precedence, `environment_invalid` |
| `internal/pulse/discovery_test.go`, `discovery_input_test.go`, `reporting_precedence_test.go` | `SPEC-010` | `company-card/v1`, `pulse-sources/v1`, boundaries, `remote_source_unsupported`, `relation_conflict` > `input_limit` |
| `internal/pulse/hierarchy_test.go`, `federation_test.go` | `SPEC-011` | `pulse-view/v3` level-based peers, external keeper alias preservation, cross-homeserver `caller_ambiguous` |
| `internal/pulse/routes_test.go` | `SPEC-012`, `SPEC-013` | `pulse-view/v4` `dm_routes` `pair_key` symmetry, `identity_conflict`, paired `room_routes` sorting/dedup |

## 5. Honest Threat Model, Security & Access Control Invariants

- All fixtures allocate isolated `0700` dirs and `0600` files via `testing.T.TempDir()` under caller-provided private `TMPDIR`, ensuring trust checks are exercised honestly without weakening production code.
- Output write failures (`failingOutput{}`) verify distinct `RULE output_write: $\n` handling.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Gate | Tooling | Expected Verdict |
| --- | --- | --- |
| Full `internal/pulse` & `cmd/haligward-pulse` `-race` suite | `TOOL-005`, `TOOL-001` | PASS (`0` fails, `0` races, `0` vet warnings) |
| Golden JSON baseline checks (`internal/pulse/testdata/*.json`) | `TOOL-005` | Byte-for-byte / exact closed-object schema equality |

---

### CONF-004: Product-Card v5 Public Keys, Governance & Bounded Environment Conformance Suite

- **Key:** `CONF-004` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Depth:** `9` · **Revision:** `r3` (`rev_lvrcdb52yxghydd4dhgksf256i`)
- **Grounded On:** `SPEC-014`, `SPEC-015`, `SPEC-016`

## 1. Abstract, Scope & Non-Goals

This executable conformance vector suite (`CONF-004`) verifies `product-card/v5` canonical public-key validation (`SPEC-014`), human membership and declared governance projections (`SPEC-015`, `pulse-view/v5`), and v5 self and bounded explicit-target environment projections (`SPEC-016`, `pulse-view/v6` and `pulse-view/v7`) together with the two-way v3-to-v5 authoring preservation ledger.

### Conformance Metadata
- **Vector Paths (`vector_path`):** `docs/fixtures/v5/governance-v5.json`, `docs/fixtures/v5/environment-authored-v5.json`, `docs/fixtures/v5/environment-source-v3.json`, `docs/fixtures/v5/environment-preservation-ledger.json`, `docs/fixtures/identity-keys/fixture-key.json`, `internal/cardv4/v5_test.go`, `internal/cardv4/environment_test.go`, `internal/pulse/governance_test.go`, `internal/pulse/environment_v5_test.go`, `internal/pulse/environment_effect_test.go`, `internal/pulse/environment_preservation_test.go`, `internal/pulse/environment_receipt_test.go`
- **Primary Runner Tool (`runner_tool`):** `TOOL-005` (`go test -race -count=1 ./internal/cardv4 ./internal/pulse`), `TOOL-001` (`haligward-pulse`), `TOOL-002` (`card-v4-validate`)

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Owner Signing, Protected Issuer Pinning & Live Manager Launch (Out of Scope)**: Passing `CONF-004` proves canonical point decoding (`Ed25519`, `P-256`, `BIP-340`), closed schema validation, bounded target authorization, and lossless ledger preservation ONLY; it does NOT verify private-key possession, revocation feeds, or live external session launch readback.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONF4-001` | `decided` | Public-key conformance MUST pair independent RFC 8032 (`Ed25519`), SEC 2 (`P-256`), and `BIP-340` valid public points with nearby mutations (non-canonical Y, identity point, small-order torsion, `x >= p`, off-curve, padded base64url, wrong prefix/digest, `BIP-340` + `grant-authority`, future `declared_state_at`, inverted validity bounds) asserting exact `public_key_*` / `declared_state_future` / `duplicate_public_key` refusals. |
| `HP-CONF4-002` | `decided` | Governance conformance MUST assert closed 17-field `pulse-view/v5`, legacy v3/v4 `undeclared` behavior, old-view (`v1`–`v4`) refusal of v5, title-privilege isolation, human caller impersonation refusal, unselected invalid key refusal, and two-pass privacy scanning (`secret_value_forbidden` preserved outside validated `public_bytes`/`key_id`). |
| `HP-CONF4-003` | `decided` | V5 environment conformance MUST assert closed 17-field `pulse-view/v6` (`pulse-environment/v1`) and `pulse-view/v7` (`pulse-environment/v2` nullable non-chat identities), exact target refusal ordering (`target_unknown` > `target_ineligible` > `target_forbidden` > `environment_invalid`), human/service `pulse` prohibition, remote-project no-fallback, and zero-effect invariance. |
| `HP-CONF4-004` | `decided` | Authoring preservation conformance MUST verify the two-way lossless ledger (`environment-source-v3.json` <-> `environment-authored-v5.json` via `environment-preservation-ledger.json`) and receipt binding checks without mutating fixture files. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

- `Admit`: All v5 parser, public-key, governance, self/target environment, effect, receipt, and preservation tests pass under `-race` with 0 failures and 0 data races.
- `Refuse`: Any accepted invalid curve point, privilege escalation via `role` title, horizontal/grandchild `--member` leak, or missed secret value fails the suite.
- `Close`: Real operator key intake, protected issuer pinning, and external live manager launch readback remain open outside `CONF-004`.

## 4. Wire / CLI / Config / Registry Contract

```text
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./internal/cardv4 -run "TestV5|TestEnvironment"
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./internal/pulse -run "TestGovernance|TestEnvironmentV5|TestV5|TestPreservation|TestReceipt"
```

### Executable Suite Matrix
| Test File / Fixture | Governing SPEC | Covered Oracles |
| --- | --- | --- |
| `internal/cardv4/v5_test.go`, `docs/fixtures/v5/governance-v5.json`, `docs/fixtures/identity-keys/fixture-key.json` | `SPEC-014`, `SPEC-015` | `public_key_combination`, `public_key_encoding`, `public_key_point`, `public_key_id`, `public_key_digest`, `public_key_validity`, `declared_state_future`, `duplicate_public_key`, `duplicate_principal`, `duplicate_owner`, `duplicate_contact`, `principal_reference`, `meta_keeper_reference`, two-pass `secret_value_forbidden` |
| `internal/cardv4/environment_test.go` | `SPEC-016` | Closed `pulse-member-environment/v1` parser rules (`environment_selector_format`, `environment_path_format`, `null_value`, `unknown_field`, human/service prohibition) |
| `internal/pulse/governance_test.go` | `SPEC-015` | Closed 17-field `pulse-view/v5`, sorting, local & external `meta_keeper`, legacy `undeclared`, old-view v5 refusal |
| `internal/pulse/environment_v5_test.go`, `environment_effect_test.go`, `environment_preservation_test.go`, `environment_receipt_test.go` | `SPEC-016` | `pulse-view/v6` & `v7`, `target_unknown` > `target_ineligible` > `target_forbidden` > `environment_invalid`, non-chat nulls, authoring preservation ledger & receipts |

## 5. Honest Threat Model, Security & Access Control Invariants

- Exercises real pinned cryptographic libraries (`TECH-003` `secp256k1/v4`, `TECH-004` `curve25519-voi`, Go `crypto/elliptic` P-256) against independent RFC 8032 / SEC 2 / BIP-340 test vectors rather than mocked parsers.
- Verifies that the two-pass privacy exception cannot be abused to smuggle bearer tokens or secrets into non-key fields.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Gate | Tooling | Expected Verdict |
| --- | --- | --- |
| Full v5 public-key, governance & environment `-race` suite | `TOOL-005`, `TOOL-001`, `TOOL-002`, `TECH-003`, `TECH-004` | PASS (`0` fails, `0` races, `0` vet warnings) |

---

### CONF-005: Naming Vectors, Static Capability Admission & Build-Qualification Conformance Suite

- **Key:** `CONF-005` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Depth:** `10` · **Revision:** `r3` (`rev_fxcdyuo2jjy3qcwz5agodheq5u`)
- **Grounded On:** `REG-001`, `SPEC-017`, `SPEC-021`

## 1. Abstract, Scope & Non-Goals

This conformance vector suite (`CONF-005`) covers repository-wide static capability/no-effect admission checks, output-capture controls, build-attribution and external-scratch qualification (`SPEC-021`), closed registry cross-checks (`REG-001`), and the 13 synthetic review vectors for the deferred compact naming contract (`SPEC-017`, `docs/fixtures/identity-names-v2.json`).

### Conformance Metadata
- **Vector Paths (`vector_path`):** `docs/fixtures/identity-names-v2.json`, `internal/cardv4/effects_test.go`, `internal/cardv4/contracts_test.go`, `internal/cardv4/registration_boundary_test.go`, `internal/cardtest/capture_test.go`
- **Primary Runner Tool (`runner_tool`):** `TOOL-005` (`go test -race -count=1 ./... && go vet -p 2 ./...`) and `TECH-001` (Go `>= 1.25.12` toolchain)

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Deferred Compact Naming Resolver Execution (Out of Scope)** (`SPEC-017`): The 13 vectors in `docs/fixtures/identity-names-v2.json` are synthetic specification review vectors only (`project-star-v1` is unimplemented and MUST still refuse in shipped v4/v5 tools).
- **OS-Level Syscall Tracing / Sandboxing (Out of Scope)**: Static import/API admission scans (`effects_test.go`, `registration_boundary_test.go`) verify Go source AST imports and known-violation plants; they do NOT constitute a kernel sandbox or machine-code verifier.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONF5-001` | `decided` | Static capability admission tests MUST scan all production Go files in `internal/cardv4`, `internal/cardpublish`, `internal/pulse`, and `cmd/*` to deny `os/exec`, `net`, `net/http`, `unsafe`, `plugin`, unadmitted third-party modules, and unauthorized write/registration APIs, paired with failing known-violation plant controls. |
| `HP-CONF5-002` | `decided` | Full repository qualification MUST execute ordinary (`go test -p 2 -count=1 ./...`), race (`go test -race -p 2 -count=1 ./...`), and static vet (`go vet -p 2 ./...`) lanes under a private `0700` external `TMPDIR`, plus `git diff --check` and `git verify-commit HEAD`. |
| `HP-CONF5-003` | `decided` | Build provenance qualification MUST verify `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2` succeeds on Go `>= 1.25.12` (refusing older compilers) and `go version -m` reports `-trimpath=true`, `vcs.revision == HEAD`, and `vcs.modified=false` on a clean checkout. |
| `HP-CONF5-004` | `decided` | The 13 review vectors in `docs/fixtures/identity-names-v2.json` MUST remain preserved as normative specification fixtures covering forward/reverse lookup, 64/65-byte localpart bounds, 63/64-byte DNS label bounds, 253/254-byte full DNS bounds, and zone-wide `(zone, project)` collision refusal, while remaining explicitly labeled non-executable until `project-star-v1` is implemented. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

- `Admit`: Static AST scans, capture helpers, registration boundary controls, full `-race` + `go vet` lanes, and clean-tree `go version -m` attribution all pass with zero defects.
- `Refuse`: Any forbidden production import, unadmitted dependency, failed known-violation plant control, data race, vet diagnostic, dirty build stamp, or shared writable `TMPDIR` fails qualification.
- `Close`: Unselected external v3 integration lane (`HALIGWARD_PULSE_V3_INTEGRATION_INPUT` unset -> `SKIP`), unimplemented `project-star-v1` resolver vectors, and Linux dual-platform qualification remain explicitly marked non-claimed.

## 4. Wire / CLI / Config / Registry Contract

```text
TMPDIR="$PRIVATE_0700_TMP" go test -p 2 -count=1 ./...
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./...
TMPDIR="$PRIVATE_0700_TMP" go vet -p 2 ./...
git diff --check && git verify-commit HEAD
```

### Executable & Review Matrix
| Artifact / Test | Governing SPEC | Covered Controls |
| --- | --- | --- |
| `internal/cardv4/effects_test.go`, `contracts_test.go` | `SPEC-005`, `SPEC-021`, `REG-001` | Production AST import/API admission scan + planted forbidden-import failing control |
| `internal/cardv4/registration_boundary_test.go` | `SPEC-006`, `SPEC-020` | Zero registration attempts during conversion + inert registration-tripwire control |
| `internal/cardtest/capture_test.go` | `SPEC-021` | Captured stdout/stderr & byte-inventory helper controls (planted value leak & extra-file detection) |
| `docs/fixtures/identity-names-v2.json` | `SPEC-017` | 13 synthetic review vectors (64/65B localpart, 63/64B label, 253/254B DNS, reverse lookup, collision refusal) |

## 5. Honest Threat Model, Security & Access Control Invariants

- Known-violation controls ensure the static scanner and capture helpers actually fail when an invalid import, value leak, or stray file is introduced rather than silently green-passing.
- Keeping test scratch outside the repository under an owner-held `0700` ancestry preserves full fidelity of `internal/pulse`'s strict filesystem trust checks during CI and workstation offload runs.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Gate | Tooling | Expected Verdict |
| --- | --- | --- |
| Repo-wide ordinary, `-race`, `go vet`, static import scan | `TOOL-005`, `TOOL-006`, `TECH-001` | PASS (`0` fails, `0` races, `0` vet warnings, `0` forbidden imports) |

---

