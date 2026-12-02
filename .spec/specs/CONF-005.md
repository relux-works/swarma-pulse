# CONF-005: Naming Vectors, Static Capability Admission & Build-Qualification Conformance Suite

<!-- axiloom-spec-sync: key=CONF-005 type=conformance state=accepted rev_no=3 rev_id=rev_fxcdyuo2jjy3qcwz5agodheq5u -->

> **Key:** `CONF-005` · **Type:** `conformance` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r3` (`rev_fxcdyuo2jjy3qcwz5agodheq5u`)
> **Grounded On:** [REG-001](./REG-001.md), [SPEC-017](./SPEC-017.md), [SPEC-021](./SPEC-021.md)

## 1. Abstract, Scope & Non-Goals

This conformance vector suite (`CONF-005`) covers repository-wide static capability/no-effect admission checks, output-capture controls, build-attribution and external-scratch qualification (`SPEC-021`), closed registry cross-checks (`REG-001`), and the 13 synthetic review vectors for the deferred compact naming contract (`SPEC-017`, `docs/fixtures/identity-names-v2.json`).

### Conformance Metadata
- **Vector Paths (`vector_path`):** `docs/fixtures/identity-names-v2.json`, `internal/cardv4/effects_test.go`, `internal/cardv4/contracts_test.go`, `internal/cardv4/registration_boundary_test.go`, `internal/cardtest/capture_test.go`
- **Primary Runner Tool (`runner_tool`):** `TOOL-005` (`go test -race -count=1 ./... && go vet -p 2 ./...`) and `TECH-001` (Go `>= 1.25.12` toolchain)

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Deferred Compact Naming Resolver Execution (Out of Scope)** (`SPEC-017`): The 13 vectors in `docs/fixtures/identity-names-v2.json` are synthetic specification review vectors only (`project-star-v1` is unimplemented and MUST still refuse in shipped v4/v5 tools).
- **OS-Level Syscall Tracing / Sandboxing (Out of Scope)**: Static import/API admission scans (`effects_test.go`, `registration_boundary_test.go`) verify Go source AST imports and known-violation plants; they do NOT constitute a kernel sandbox or machine-code verifier.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-CONF5-001` | `decided` | Static capability admission tests MUST scan all production Go files in `internal/cardv4`, `internal/cardpublish`, `internal/pulse`, and `cmd/*` to deny `os/exec`, `net`, `net/http`, `unsafe`, `plugin`, unadmitted third-party modules, and unauthorized write/registration APIs, paired with failing known-violation plant controls. |
| `HP-CONF5-002` | `decided` | Full repository qualification MUST execute ordinary (`go test -p 2 -count=1 ./...`), race (`go test -race -p 2 -count=1 ./...`), and static vet (`go vet -p 2 ./...`) lanes under a private `0700` external `TMPDIR`, plus `git diff --check` and `git verify-commit HEAD`. |
| `HP-CONF5-003` | `decided` | Build provenance qualification MUST verify `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2` succeeds on Go `>= 1.25.12` (refusing older compilers) and `go version -m` reports `-trimpath=true`, `vcs.revision == HEAD`, and `vcs.modified=false` on a clean checkout. |
| `HP-CONF5-004` | `decided` | The 13 review vectors in `docs/fixtures/identity-names-v2.json` MUST remain preserved as normative specification fixtures covering forward/reverse lookup, 64/65-byte localpart bounds, 63/64-byte DNS label bounds, 253/254-byte full DNS bounds, and zone-wide `(zone, project)` collision refusal, while remaining explicitly labeled non-executable until `project-star-v1` is implemented. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

- `Admit`: Static AST scans, capture helpers, registration boundary controls, full `-race` + `go vet` lanes, and clean-tree `go version -m` attribution all pass with zero defects.
- `Refuse`: Any forbidden production import, unadmitted dependency, failed known-violation plant control, data race, vet diagnostic, dirty build stamp, or shared writable `TMPDIR` fails qualification.
- `Close`: Unselected external v3 integration lane (`HALIGWARD_PULSE_V3_INTEGRATION_INPUT` unset -> `SKIP`), unimplemented `project-star-v1` resolver vectors, and Linux dual-platform qualification remain explicitly marked non-claimed.

## 4. Wire / CLI / Config / Registry Contract

```text
TMPDIR="$PRIVATE_0700_TMP" go test -p 2 -count=1 ./...
TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./...
TMPDIR="$PRIVATE_0700_TMP" go vet -p 2 ./...
git diff --check && git verify-commit HEAD
```

### Executable & Review Matrix
| Artifact / Test | Governing SPEC | Covered Controls |
| --- | --- | --- |
| `internal/cardv4/effects_test.go`, `contracts_test.go` | `SPEC-005`, `SPEC-021`, `REG-001` | Production AST import/API admission scan + planted forbidden-import failing control |
| `internal/cardv4/registration_boundary_test.go` | `SPEC-006`, `SPEC-020` | Zero registration attempts during conversion + inert registration-tripwire control |
| `internal/cardtest/capture_test.go` | `SPEC-021` | Captured stdout/stderr & byte-inventory helper controls (planted value leak & extra-file detection) |
| `docs/fixtures/identity-names-v2.json` | `SPEC-017` | 13 synthetic review vectors (64/65B localpart, 63/64B label, 253/254B DNS, reverse lookup, collision refusal) |

## 5. Honest Threat Model, Security & Access Control Invariants

- Known-violation controls ensure the static scanner and capture helpers actually fail when an invalid import, value leak, or stray file is introduced rather than silently green-passing.
- Keeping test scratch outside the repository under an owner-held `0700` ancestry preserves full fidelity of `internal/pulse`'s strict filesystem trust checks during CI and workstation offload runs.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Gate | Tooling | Expected Verdict |
| --- | --- | --- |
| Repo-wide ordinary, `-race`, `go vet`, static import scan | `TOOL-005`, `TOOL-006`, `TECH-001` | PASS (`0` fails, `0` races, `0` vet warnings, `0` forbidden imports) |
