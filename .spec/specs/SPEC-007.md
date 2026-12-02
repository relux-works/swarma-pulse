# SPEC-007: Read-Only Pilot Change Checker & Exact Byte-for-Byte Rollback Verification

<!-- axiloom-spec-sync: key=SPEC-007 type=spec state=accepted rev_no=5 rev_id=rev_wtmoqlzxmtv2lzmqqnxs44gjzm -->

> **Key:** `SPEC-007` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_wtmoqlzxmtv2lzmqqnxs44gjzm`)
> **Grounded On:** [SPEC-006](./SPEC-006.md)
> **Supports:** [CONF-002](./CONF-002.md), [SPEC-020](./SPEC-020.md)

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
