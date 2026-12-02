# SPEC-006: Explicit v3-to-v4 Conversion & Atomic Destination Publication

<!-- axiloom-spec-sync: key=SPEC-006 type=spec state=accepted rev_no=5 rev_id=rev_57huhpyapfs6yl56edv2k3up44 -->

> **Key:** `SPEC-006` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_57huhpyapfs6yl56edv2k3up44`)
> **Grounded On:** [SPEC-005](./SPEC-005.md)
> **Supports:** [CONF-002](./CONF-002.md), [SPEC-007](./SPEC-007.md)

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
