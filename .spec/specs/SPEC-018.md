# SPEC-018: Deferred Product Host, Public Identity-Key Registry & Cross-Operator Custody

<!-- axiloom-spec-sync: key=SPEC-018 type=spec state=accepted rev_no=5 rev_id=rev_ilxyqa5aaqb4sq7mr4uvnzeeki -->

> **Key:** `SPEC-018` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_ilxyqa5aaqb4sq7mr4uvnzeeki`)
> **Grounded On:** [SPEC-002](./SPEC-002.md), [SPEC-017](./SPEC-017.md)
> **Supports:** [SPEC-019](./SPEC-019.md)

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
