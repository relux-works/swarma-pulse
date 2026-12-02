# CONF-004: Product-Card v5 Public Keys, Governance & Bounded Environment Conformance Suite

<!-- axiloom-spec-sync: key=CONF-004 type=conformance state=accepted rev_no=3 rev_id=rev_lvrcdb52yxghydd4dhgksf256i -->

> **Key:** `CONF-004` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r3` (`rev_lvrcdb52yxghydd4dhgksf256i`)
> **Grounded On:** [SPEC-014](./SPEC-014.md), [SPEC-015](./SPEC-015.md), [SPEC-016](./SPEC-016.md)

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
