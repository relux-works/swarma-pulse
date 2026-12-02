# SPEC-002: Product Cards, Stable Seats & Preservation Architecture

<!-- axiloom-spec-sync: key=SPEC-002 type=spec state=accepted rev_no=6 rev_id=rev_sgz6l57dugnt6l5u5j3qgumq7m -->

> **Key:** `SPEC-002` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r6` (`rev_sgz6l57dugnt6l5u5j3qgumq7m`)
> **Grounded On:** [AXIOM-001](./AXIOM-001.md)
> **Supports:** [SPEC-003](./SPEC-003.md), [SPEC-017](./SPEC-017.md), [SPEC-018](./SPEC-018.md), [SPEC-020](./SPEC-020.md)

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
