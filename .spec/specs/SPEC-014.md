# SPEC-014: Canonical Public-Key Descriptors & Key-Purpose Separation

<!-- axiloom-spec-sync: key=SPEC-014 type=spec state=accepted rev_no=5 rev_id=rev_i2jhe76rqz3uoyjmpbjwtpixl4 -->

> **Key:** `SPEC-014` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_i2jhe76rqz3uoyjmpbjwtpixl4`)
> **Grounded On:** [SPEC-004](./SPEC-004.md)
> **Supports:** [CONF-004](./CONF-004.md), [SPEC-015](./SPEC-015.md)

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
