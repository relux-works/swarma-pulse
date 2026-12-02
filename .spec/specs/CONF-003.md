# CONF-003: Pulse Local Query, Environment, Discovery, Hierarchy & Routes Conformance Suite

<!-- axiloom-spec-sync: key=CONF-003 type=conformance state=accepted rev_no=3 rev_id=rev_74okc5xi4hoiyzlmejssn5fofu -->

> **Key:** `CONF-003` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r3` (`rev_74okc5xi4hoiyzlmejssn5fofu`)
> **Grounded On:** [SPEC-008](./SPEC-008.md), [SPEC-009](./SPEC-009.md), [SPEC-010](./SPEC-010.md), [SPEC-011](./SPEC-011.md), [SPEC-012](./SPEC-012.md), [SPEC-013](./SPEC-013.md)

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
