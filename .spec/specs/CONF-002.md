# CONF-002: Conversion, Atomic Publication & Pilot Change-Check Conformance Suite

<!-- axiloom-spec-sync: key=CONF-002 type=conformance state=accepted rev_no=3 rev_id=rev_5ey6iniaczxgr46zdw7hnvgldy -->

> **Key:** `CONF-002` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r3` (`rev_5ey6iniaczxgr46zdw7hnvgldy`)
> **Grounded On:** [SPEC-006](./SPEC-006.md), [SPEC-007](./SPEC-007.md)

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
