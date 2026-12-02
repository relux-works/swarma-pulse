# SPEC-019: Historical Signed-Caller Successor & Protected Source/Visibility Contract

<!-- axiloom-spec-sync: key=SPEC-019 type=spec state=accepted rev_no=5 rev_id=rev_aal7k5ydok4zslqjql2cjkwq24 -->

> **Key:** `SPEC-019` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_aal7k5ydok4zslqjql2cjkwq24`)
> **Grounded On:** [SPEC-008](./SPEC-008.md), [SPEC-018](./SPEC-018.md)
> **Supports:** [REG-001](./REG-001.md)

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
