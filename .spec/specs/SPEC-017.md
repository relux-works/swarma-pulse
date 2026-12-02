# SPEC-017: Full DNS & Compact Messaging Naming Contract and Deferred Resolver

<!-- axiloom-spec-sync: key=SPEC-017 type=spec state=accepted rev_no=5 rev_id=rev_knafiqb575yft2j7ukvdsxbtwa -->

> **Key:** `SPEC-017` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_knafiqb575yft2j7ukvdsxbtwa`)
> **Grounded On:** [SPEC-002](./SPEC-002.md)
> **Supports:** [CONF-005](./CONF-005.md), [SPEC-018](./SPEC-018.md), [SPEC-020](./SPEC-020.md)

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
