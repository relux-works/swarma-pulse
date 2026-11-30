# Haligward Pulse (`haligward-pulse`)

Third-party module notices are collected in [THIRD_PARTY_LICENSES.md](THIRD_PARTY_LICENSES.md)
and accompany binary distributions.

Haligward Pulse defines product cards, stable member identities and the Pulse query for a member's peers, reports and
superiors. Product cards describe desired teams and project locations; they do not launch members or store live state.

The [specification](docs/specs/product-card-identity-pulse-v1.md), [v4 format](docs/format-v4.md) and
[synthetic fixtures](docs/fixtures/v4/full/README.md) define full-domain star identities, preservation and migration.
The Go read-only validator implements static v4 validation and the v3.1 source-reading rules. An explicitly invoked
[converter](docs/converter.md) preserves a supplied v3 card into a separately selected destination with atomic publication.
The optional [desired-change checker](docs/change-check.md) verifies a pinned candidate and exact rollback without writing.
The read-only [Pulse member query](docs/pulse.md) preserves its local unsigned v3/v4 self-only default.
Add `--view environment` for declared profile, runtime and launch coordinates from one v3/v5 product or v1 company card.
V5 also supports an [explicit self or direct-child target](agents/skills/haligward-pulse/references/environment-v5.md)
with `--member EXACT_ID`, keeping the actual caller separate from the selected subject.
Explicit `--view discovery` composes pinned local sources for same-level peers, superiors and reports, with unresolved boundaries.
Use `--view hierarchy` for the same caller-relative relationships from one pinned v3 or v4 product card,
returning `pulse-view/v3` with declared external parents left unresolved.
Use `--view routes` for `pulse-view/v4`: the same hierarchy plus declaration-only
DM descriptors and exact product/project room routes. Optional [room declarations](docs/format-v4.md#optional-room-declarations)
preserve alias/ID pairs without resolving them or claiming membership.
Use `--view governance` for [declared owners, public keys and the meta-keeper](docs/pulse-governance.md)
with `pulse-view/v5`. This selector accepts v3, v4 and [v5 product cards](docs/format-v5.md),
validating the complete declaration before projection. Default, hierarchy, routes and discovery retain their formats and reject v5 cards.
In hierarchy and discovery, a v3 product keeper's declared external parent stays
external even when its alias matches a local member ID. Discovery now accepts
these cards with an external boundary instead of reporting `relation_conflict`;
all other discovery output remains unchanged.
Company cards inventory products and their card-relative host/card references; discovery never fetches remote inventory.
It uses the first non-empty `HALIGWARD_PULSE_AGENT`, `ARCHON_PULSE_AGENT`,
`SWARMA_PULSE_AGENT`, or `A2A_AGENT` as unverified context and reports `caller not cryptographically verified; single-user local trust`.
The legacy `archon-pulse` / `swarma-pulse` names remain in historical records and compatibility variables.
Account migration and service/session launch remain separate operations.
The repository-owned [Pulse usage skill](agents/skills/haligward-pulse/SKILL.md) explains the shipped query views, explicit
inputs, source/trust limits and nearby refusals. Project-local `.codex/skills/haligward-pulse` and
`.claude/skills/haligward-pulse` links reference that source; environment packaging and profile adoption remain separate.
[Open inputs](UNRESOLVED_QUESTIONS.md) describe their remaining prerequisites.
The [host and identity-key registry proposal](docs/specs/product-host-key-registry-v1.md) compares product-scoped Pulse
contexts, operator-owned public keys and shared-product hosting. It is a specification draft; `pulse verify` is not implemented.

Members are stable across stories. The [2026-10-30 naming amendment](docs/specs/identity-names-v2.md) records full DNS
names `role-star.project.product.zone` and compact Matrix localparts `project.role-star`. The shipped v4 tools retain
the earlier `domain-star-v1` compatibility contract; the successor scheme is not implemented. Existing chat identities
retain their exact mapping until an explicit per-member cutover.
Product-specific cards belong in their declared host project; the swarm host project is `swarma-host`.

## Build and run

The canonical CLI entrypoint is `cmd/haligward-pulse`; `cmd/pulse` remains a
compatibility entrypoint with the same behavior. Caller context uses the first
non-empty value in `HALIGWARD_PULSE_AGENT` → `ARCHON_PULSE_AGENT` →
`SWARMA_PULSE_AGENT` → `A2A_AGENT`. All four are unverified local claims under
`single-user local trust`, never cryptographic proof.

Allocate disposable output outside the checkout before using the examples:

```sh
pulse_scratch="$(mktemp -d "${TMPDIR:-/tmp}/pulse-work.XXXXXX")"
mkdir -p "$pulse_scratch/bin"
```

Use Go 1.25.12 or a newer fixed toolchain (the Go 1.26 branch requires 1.26.5 or newer). This includes the rooted-filesystem fix for
[CVE-2026-39822](https://github.com/golang/go/issues/79005); the module directive makes an older local-only compiler
refuse the build. Native validation is tested on macOS arm64 with Go 1.25.12.
YAML decoding uses [go.yaml.in/yaml/v3 v3.0.5](https://pkg.go.dev/go.yaml.in/yaml/v3@v3.0.5).
Public point decoding pins `github.com/decred/dcrd/dcrec/secp256k1/v4 v4.4.1` and
`github.com/oasisprotocol/curve25519-voi v0.0.0-20251114093237-2ab5a27a1729`,
with indirect `golang.org/x/sys v0.47.0`, in go.mod/go.sum.
See the [point-validation contract](docs/format-v5.md#canonical-public-descriptors) and
[third-party notices](THIRD_PARTY_LICENSES.md). No language adapter, child process or network client is used by the validator.

```sh
go build -o "$pulse_scratch/bin/card-v4-validate" ./cmd/card-v4-validate
"$pulse_scratch/bin/card-v4-validate" \
  --source-manifest docs/fixtures/v4/full/manifest.json \
  --reservations docs/fixtures/v4/full/expectations.json \
  docs/fixtures/v4/full/converted-v4.json
"$pulse_scratch/bin/card-v4-validate" --version 3 docs/fixtures/v4/full/source-v3.json
```

The synthetic manifest and reservations are test premises, not real admissions. Actual inputs must be supplied through
their independently admitted custody route. The validator never fetches missing sources or allocates reservations.
An optional layout check needs both `--check-layout --root /admitted/product/root` and
`--card-directory relative/host-project`. The latter is relative to the admitted root, which is opened with Go's
rooted filesystem API. Local projects, task entries and profiles must exist there. Remote projects are not opened;
member clone/git_dir declarations are checked for containment without requiring those checkouts to exist.

Success prints `valid` and exits 0. A rule refusal exits 1; usage, encoding, parse and collection-shape failures exit 2.
Refusal writes one safe rule/indexed-location diagnostic to stderr and no stdout. See [validator boundaries and tests](docs/validator.md).

For an isolated synthetic conversion example:

```sh
mkdir -p "$pulse_scratch/conversion/legacy-card" "$pulse_scratch/conversion/aurora-host"
cp docs/fixtures/v4/full/source-v3.json "$pulse_scratch/conversion/legacy-card/product-card.yaml"
go build -o "$pulse_scratch/bin/card-v4-convert" ./cmd/card-v4-convert
"$pulse_scratch/bin/card-v4-convert" --root "$pulse_scratch/conversion" \
  --source legacy-card/product-card.yaml \
  --inputs docs/fixtures/v4/full/expectations.json \
  --destination aurora-host/product-card.yaml
```

Success prints `converted`; the complete file is published only at the explicit destination. A leftover exclusive temp
refuses, never becomes an input. Exit 3 means the complete destination was published but directory durability could not
be confirmed; inspect the result before any retry. See [converter inputs and publication results](docs/converter.md).

## Tools

| Tool | Exact entry point | Output |
| --- | --- | --- |
| Go build | `go build -o "$pulse_scratch/bin/card-v4-validate" ./cmd/card-v4-validate` | Scratch executable outside the checkout |
| Validator | `"$pulse_scratch/bin/card-v4-validate" [options] card.yaml` | Verdict on stdout, safe refusal on stderr |
| Converter build | `go build -o "$pulse_scratch/bin/card-v4-convert" ./cmd/card-v4-convert` | Scratch executable outside the checkout |
| Converter | `"$pulse_scratch/bin/card-v4-convert" --root ROOT --source SOURCE --inputs INPUTS --destination DESTINATION` | Explicit complete destination; fixed receipt or safe refusal |
| Change-check build | `go build -o "$pulse_scratch/bin/card-v4-check-change" ./cmd/card-v4-check-change` | Scratch executable outside the checkout |
| Change checker | `"$pulse_scratch/bin/card-v4-check-change" --root ROOT --prior PRIOR --prior-sha256 HASH --candidate CANDIDATE --candidate-sha256 HASH --rollback ROLLBACK --rollback-sha256 HASH --pilot PRODUCT/MEMBER --source-manifest MANIFEST --reservations PREMISES` | Fixed receipt or safe refusal; no writes |
| Pulse build | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$pulse_scratch/bin/haligward-pulse" ./cmd/haligward-pulse` | Scratch executable outside the checkout |
| Pulse compatibility build | `GOTOOLCHAIN=local go build -trimpath -mod=readonly -p 2 -o "$pulse_scratch/bin/pulse" ./cmd/pulse` | Compatibility executable with the same CLI behavior |
| Build provenance | `git rev-parse HEAD`; `git status --porcelain`; `go version -m "$pulse_scratch/bin/haligward-pulse"` | For an exact-commit claim, require `-trimpath=true`, clean source before/after build and `vcs.revision` matching the selected head with `vcs.modified=false`; a mismatching or missing stamp leaves attribution unverified |
| Pulse query | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --card ABS --revision sha256:HASH --format json` | Self-only JSON or safe refusal; exact content pin and public `HALIGWARD_PULSE_AGENT` context (legacy fallbacks above) |
| Declared environment | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --view environment --card ABS --revision sha256:HASH --format json` | Self-only v2 (legacy) or v6 (v5) declarations; no native-home lookup or launch |
| Declared v5 target | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --view environment --member EXACT_ID --card ABS --revision sha256:HASH --format json` | v7 target-only declarations, actual caller unchanged; direct manager or explicit self only |
| Caller discovery | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --view discovery --card ABS --revision sha256:HASH --sources ABS --sources-revision sha256:HASH --root ABS --format json` | v2 JSON from explicitly pinned local cards; no remote retrieval |
| Declared routes | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --view routes --card ABS --revision sha256:HASH --format json` | v4 JSON with hierarchy, declared DM descriptors and room routes |
| One-card hierarchy | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --view hierarchy --card ABS --revision sha256:HASH --format json` | v3 JSON with caller-relative relationships from one v3/v4 product card |
| Declared governance | `"$pulse_scratch/bin/haligward-pulse" me --local-unsigned --view governance --card ABS --revision sha256:HASH --format json` | v5 JSON with declared owner public records and meta-keeper reference from one v3/v4/v5 product card; no authority verification |
| Go tests | `go test -p 2 -count=1 ./...` | All selected test lanes; isolated temporary fixtures |
| Race checks | `go test -race -p 2 -count=1 ./...` | Race-enabled results for all packages |
| Go vet | `go vet -p 2 ./...` | Static diagnostics |
| Coverage | `go test -coverprofile="$pulse_scratch/coverage.out" ./...` | `"$pulse_scratch/coverage.out"`; inspect with `go tool cover -func="$pulse_scratch/coverage.out"` |
| Git | `git diff --check`; `git verify-commit HEAD` | Whitespace/signature diagnostics |

For Pulse, `-p 2` caps build parallelism and is output-neutral; checkout-path
independence comes from `-trimpath`. See the [Pulse build guidance](docs/pulse.md#build-and-invoke)
for clean standalone-clone attribution and fixed-settings hash comparisons.

Pulse file-reader tests allocate their owned fixtures with `testing.T.TempDir` and
remove them through Go test cleanup. For a read-only checkout, set Go's `TMPDIR`
to an exclusive writable directory outside the source before running ordinary,
race and vet commands. Fixture directories are 0700 and card files are 0600.
The positive reader fixtures require every ancestor, including the filesystem
root, to be nonsymlink, owned by root or the test UID, and not group/world writable.
A default shared `/tmp` does not satisfy this premise. Arrange a protected scratch
path under your existing custody; do not weaken the reader to admit shared temp
roots. The helper canonicalizes only its allocated fixture path to handle platform
aliases such as macOS `/var`; deliberately unsafe test inputs remain unchanged.
Run the full ordinary/race/vet lanes on both Linux and macOS for qualification.

For the native macOS lane, an existing private `Library/Caches` ancestry can hold
the fixtures without putting them in the checkout:

```sh
pulse_test_tmp="$(mktemp -d "$HOME/Library/Caches/pulse-tests.XXXXXX")"
TMPDIR="$pulse_test_tmp" go test -p 2 -count=1 ./...
TMPDIR="$pulse_test_tmp" go test -race -p 2 -count=1 ./...
TMPDIR="$pulse_test_tmp" go vet -p 2 ./...
```

On other systems select an existing protected scratch parent under your custody.
The input reader still checks every ancestor; creating a private child under a
shared writable parent does not satisfy that contract.

The optional v3 integration lane selects the first non-empty
`HALIGWARD_PULSE_V3_INTEGRATION_INPUT` → `ARCHON_PULSE_V3_INTEGRATION_INPUT` →
`SWARMA_PULSE_V3_INTEGRATION_INPUT` → `CARD_V3_INTEGRATION_INPUT`, taking an
explicit source without copying its values:
`HALIGWARD_PULSE_V3_INTEGRATION_INPUT=/absolute/path/product-card.yaml go test -count=1 ./internal/cardv4 -run TestV3SuppliedCard`.
That lane checks the recorded 9-member, 8-project, 4-profile baseline; it is skipped when no input is selected.

The [specification DAG](docs/specs/knowledge-dag.json) maps these contracts to
accepted Axiloom knowledge revisions. Recovered [historical contracts](docs/specs/history/README.md)
retain their exact provenance and remain distinct from current implementation documentation.
