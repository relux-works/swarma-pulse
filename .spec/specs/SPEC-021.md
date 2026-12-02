# SPEC-021: Skill Distribution, Reproducible Build Attribution & External Scratch Discipline

<!-- axiloom-spec-sync: key=SPEC-021 type=spec state=accepted rev_no=5 rev_id=rev_slzf5xuefh6r7eux6z7gmrvmce -->

> **Key:** `SPEC-021` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_slzf5xuefh6r7eux6z7gmrvmce`)
> **Grounded On:** [SPEC-008](./SPEC-008.md)
> **Supports:** [CONF-005](./CONF-005.md), [REG-001](./REG-001.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative build provenance, toolchain minimum, dependency pinning, third-party license distribution, external scratch/test-custody discipline, and repository-owned agent skill packaging boundary for Haligward Pulse (`haligward-pulse`).

### Scope
- Canonical CLI build commands (`cmd/haligward-pulse`, compatibility `cmd/pulse`, `cmd/card-v4-validate`, `cmd/card-v4-convert`, `cmd/card-v4-check-change`) with `-trimpath`, `-mod=readonly`, and `GOTOOLCHAIN=local`.
- Minimum Go toolchain floor (`Go >= 1.25.12`; `Go >= 1.26.5` on the 1.26 branch) enforcing the `os.Root` CVE-2026-39822 repair.
- Exact-commit executable attribution protocol via `git rev-parse HEAD`, `git status --porcelain`, and `go version -m` (accounting for linked-worktree `golang/go#58218`).
- Isolated external `0700` `TMPDIR` test custody (outside Git, under nonsymlink root/UID-owned non-group/world-writable ancestors) and `go test -race` + `go vet` qualification lanes.
- Repository-owned agent skill distribution (`agents/skills/haligward-pulse/SKILL.md` and `references/*.md`) vs. project-local symlinks and separate external profile adoption.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Agent Profile & Skill Installer (Out of Scope)** (e.g., operator profile manager or session host skill loader): repository-local links (`.codex/skills/haligward-pulse`, `.claude/skills/haligward-pulse`) reference repo documentation ONLY and MUST NOT imply global profile installation, runtime adoption, or execution authorization.
- **External CI/Build Fleet & Remote Test Offload Hosts (Out of Scope)**: offloading heavy `-race` suites to a secondary build workstation is an operator workflow bound locally; this spec defines only the platform-neutral toolchain, scratch ancestry, and verification invariants.
- **Reproducible-Build Bit-for-Bit Equivalence (Out of Scope)**: `go version -m` VCS stamping establishes source-revision attribution ONLY, not bit-for-bit reproducible builds across toolchains or OSes.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-BUILD-001` | `decided` | `go.mod` MUST declare a minimum Go version containing the `os.Root` containment repair for CVE-2026-39822 (`>= 1.25.12`, or `>= 1.26.5` on the 1.26 branch); builds MUST use `GOTOOLCHAIN=local`, `-trimpath`, and `-mod=readonly` so an unpatched local compiler refuses the build and checkout paths are not leaked into binaries. |
| `HP-BUILD-002` | `decided` | Before claiming an executable corresponds to a reviewed Git commit, the builder MUST check `git rev-parse HEAD` and `git status --porcelain` (clean before AND after build) and verify via `go version -m <BIN>` that `-trimpath=true`, `vcs.revision == <HEAD>`, and `vcs.modified=false`. Builders MUST NEVER forge or suppress VCS buildinfo; missing/mismatching stamps (including linked-worktree `golang/go#58218`) leave attribution unverified. |
| `HP-BUILD-003` | `decided` | All third-party runtime dependencies MUST be pinned in `go.mod`/`go.sum` (`go.yaml.in/yaml/v3 v3.0.5`, `github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1`, `github.com/oasisprotocol/curve25519-voi v0.0.0-20251114093237-2ab5a27a1729`, indirect `golang.org/x/sys v0.47.0`), and binary distributions MUST include `THIRD_PARTY_LICENSES.md`. |
| `HP-BUILD-004` | `decided` | Qualification MUST run all three lanes (`go test -p 2 -count=1 ./...`, `go test -race -p 2 -count=1 ./...`, and `go vet -p 2 ./...`) using an exclusive `0700` `TMPDIR` external to the Git checkout whose EVERY ancestor directory (up to `/`) is a nonsymlink directory owned by `root` or the invoking UID with `mode & 0o022 == 0`. Readers MUST NOT be weakened to accept shared world-writable `/tmp`. |
| `HP-BUILD-005` | `decided` | Build outputs, coverage profiles, Go caches (`GOCACHE`, `GOMODCACHE`), and scratch logs MUST remain strictly outside the Git working tree (never committed, and transient build artifacts kept in external scratch directories). |
| `HP-BUILD-006` | `decided` | The canonical CLI binary MUST be built from `./cmd/haligward-pulse`, while `./cmd/pulse` MUST remain a compatibility entrypoint with identical CLI semantics. The optional v3 integration test lane (`TestV3SuppliedCard`) MUST read `HALIGWARD_PULSE_V3_INTEGRATION_INPUT` (falling back to `CARD_V3_INTEGRATION_INPUT` and optional deprecated aliases) without persisting source data, and MUST report `SKIP` (never `PASS`) when unset. |
| `HP-BUILD-007` | `decided` | The repository-owned skill package (`agents/skills/haligward-pulse/SKILL.md` and `references/*.md`) MUST remain documentation-only (zero bundled binaries, zero real cards, zero embedded credentials); installing or linking the skill MUST NOT select a real input or authorize a build, write, or query. |
| `HP-BUILD-008` | `open` | Full dual-platform qualification requires running ordinary, `-race`, and `go vet` lanes on both macOS arm64 and Linux; live consumer skill adoption remains separate from repository availability. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Build & Attribution Verification Workflow
1. **Clean Source Pre-Check:** Run `git rev-parse HEAD` and verify `git status --porcelain` is empty.
2. **External Scratch Allocation:** Allocate external scratch directory (`0700`) under a trusted non-group/world-writable ancestry (e.g., `$HOME/Library/Caches/pulse-work.XXXXXX` on macOS or a private custody path on Linux).
3. **Hermetic Build:** Execute `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/<tool>" ./cmd/<tool>`.
4. **Post-Build Provenance Verification:** Inspect `go version -m "$SCRATCH/bin/<tool>"` confirming `-trimpath=true`, `vcs.revision == HEAD`, `vcs.modified=false`, and re-verify `git status --porcelain` is empty.
5. **Three-Lane Qualification:** Execute ordinary tests, `-race` tests, and `go vet` with `TMPDIR="$PRIVATE_0700_TMP"`, plus `git diff --check` and `git verify-commit HEAD`.

### Verdict Semantics
- `Admit`: Clean source, matching `go version -m` stamp, zero test/race/vet failures, zero whitespace errors, verified commit signature.
- `Refuse`: Older Go toolchain (refused by `GOTOOLCHAIN=local` + `go.mod`), dirty tree, mismatched/missing `vcs.revision` stamp, shared writable `TMPDIR` (failing ancestry check), or any test/race/vet failure.
- `Close`: Unselected optional `TestV3SuppliedCard` integration lane (`SKIP`), unverified secondary OS platform (`Linux` when tested only on macOS arm64), and unverified downstream operator adoption remain explicitly unbounded/pending.

## 4. Wire / CLI / Config / Registry Contract

### Canonical Build & Verification Command Table
| Artifact / Lane | Exact Command | Output / Gate |
| --- | --- | --- |
| `haligward-pulse` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/haligward-pulse" ./cmd/haligward-pulse` | External scratch binary (`cmd/pulse` compat identical) |
| `card-v4-validate` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/card-v4-validate" ./cmd/card-v4-validate` | External scratch binary |
| `card-v4-convert` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/card-v4-convert" ./cmd/card-v4-convert` | External scratch binary |
| `card-v4-check-change` | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$SCRATCH/bin/card-v4-check-change" ./cmd/card-v4-check-change` | External scratch binary |
| Provenance Check | `git rev-parse HEAD && git status --porcelain && go version -m "$SCRATCH/bin/haligward-pulse"` | Requires `-trimpath=true`, `vcs.revision==HEAD`, `vcs.modified=false` |
| Ordinary Test Lane | `TMPDIR="$PRIVATE_0700_TMP" go test -p 2 -count=1 ./...` | All packages green (`0` fails; unselected external lane `SKIP`) |
| Race Test Lane | `TMPDIR="$PRIVATE_0700_TMP" go test -race -p 2 -count=1 ./...` | `0` data races across all packages |
| Static Vet Lane | `TMPDIR="$PRIVATE_0700_TMP" go vet -p 2 ./...` | `0` diagnostics |
| Coverage Lane | `TMPDIR="$PRIVATE_0700_TMP" go test -coverprofile="$SCRATCH/coverage.out" ./...` | External coverage profile only |
| Git Hygiene | `git diff --check && git verify-commit HEAD` | Clean whitespace + verified SSH commit signature |

### Repository Skill Package Inventory (`agents/skills/haligward-pulse/`)
- `SKILL.md`: Top-level read-only usage guide, explicit input boundaries, trust limits, and nearby refusals.
- `references/build-and-tools.md`, `query-contract.md`, `validator.md`, `converter.md`, `change-check.md`, `governance.md`, `environment-v5.md`, `naming.md`.

## 5. Honest Threat Model, Security & Access Control Invariants

- **Unpatched Toolchain Rejection:** Enforcing `go 1.25.12` + `GOTOOLCHAIN=local` prevents silently compiling against older Go stdlib `os.Root` implementations vulnerable to CVE-2026-39822.
- **Linked-Worktree Attribution Pitfall (`golang/go#58218`):** Because some Go builds inside linked worktrees stamp an enclosing `.git` repo instead of the worktree head, exact-commit attribution MUST inspect `go version -m` on the built binary and report any discrepancy rather than inferring attribution from the working directory.
- **No Weakening of Reader Ancestry Checks:** Shared `/tmp` (`01777`) violates the `mode & 0o022 == 0` ancestor check. Test helpers canonicalize ONLY their own allocated `testing.T.TempDir()` path (handling OS aliases such as macOS `/var -> /private/var`) while preserving deliberately unsafe test inputs unchanged.
- **Zero Repo Contamination:** Keeping binaries, coverage files, and caches in external scratch directories prevents accidental secret, artifact, or local-path commits.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Verification | Gate |
| --- | --- | --- | --- |
| Toolchain floor & pinned dependencies (`HP-BUILD-001`, `HP-BUILD-003`) | `CONF-005` | `go.mod`, `go.sum`, `THIRD_PARTY_LICENSES.md`, `internal/cardv4/effects_test.go` | Unadmitted dependencies fail static scan; Go `< 1.25.12` refused by `GOTOOLCHAIN=local` |
| Build provenance & external scratch (`HP-BUILD-002`, `HP-BUILD-004`, `HP-BUILD-005`) | `CONF-005` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./...` + `go version -m` | `-race` and `go vet` green under private `0700` ancestry; zero untracked build files in Git |
| CLI compat & skill integrity (`HP-BUILD-006`, `HP-BUILD-007`) | `CONF-003`, `CONF-005` | `cmd/haligward-pulse/main_test.go`, `internal/cardtest/capture_test.go` | `cmd/haligward-pulse` & `cmd/pulse` identical; skill docs contain zero real cards/credentials |
