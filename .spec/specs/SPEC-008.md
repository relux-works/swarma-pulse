# SPEC-008: Explicit Local Unsigned Self Query & Trusted Input Custody

<!-- axiloom-spec-sync: key=SPEC-008 type=spec state=accepted rev_no=5 rev_id=rev_pzgp535pjk6xzandyp43yhqsry -->

> **Key:** `SPEC-008` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_pzgp535pjk6xzandyp43yhqsry`)
> **Grounded On:** [SPEC-005](./SPEC-005.md)
> **Supports:** [CONF-003](./CONF-003.md), [SPEC-009](./SPEC-009.md), [SPEC-011](./SPEC-011.md), [SPEC-019](./SPEC-019.md), [SPEC-021](./SPEC-021.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the normative baseline contract for `haligward-pulse me --local-unsigned` (compatibility binary `pulse`): a strictly read-only, single-card, self-only local query that validates one explicitly pinned `product-card/v3` or `product-card/v4` snapshot under strict filesystem and UID trust checks and emits a closed `pulse-view/v1` JSON document.

### Scope
- CLI entrypoint (`cmd/haligward-pulse`, compatibility `cmd/pulse`), explicit mode/flag grammar, and exit code contract (`0`/`1`/`2`).
- Unverified local caller context resolution (`HALIGWARD_PULSE_AGENT` primary, lower-precedence generic fallback `A2A_AGENT`, plus optional deprecated pre-rebrand compatibility aliases between them).
- Single-UID trust boundary and strict nonsymlink, owner-held, non-group/world-writable filesystem ancestry verification.
- Complete closed `pulse-view/v1` JSON output schema, v3 vs. v4 local-snapshot validation semantics, and safe refusal codes.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Cryptographic Caller Attestation & Visibility Policy (Out of Scope)** (`SPEC-019`): `--local-unsigned` does NOT verify signatures, caller certificates, or host-configured signer lists; signed-caller flags MUST refuse (`usage`).
- **External Messaging Transport & Account Registry (Out of Scope)** (e.g., Matrix homeserver or A2A bridge): Pulse MUST NOT look up accounts, verify registration, probe rooms, or deduplicate message events.
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary): Pulse MUST NOT launch sessions, read home directories, inspect runtime PIDs, or grant operational authority.
- **External Secret Store & Key Custody (Out of Scope)** (e.g., OS Keychain or hardware KMS): Pulse MUST NOT access credential stores or signing keys.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-SELF-001` | `decided` | Invocation MUST require explicit subcommand `me`, explicit mode `--local-unsigned`, explicit `--card <ABS_PATH>`, explicit `--revision sha256:<64HEX>`, and explicit `--format json`. Omitting `--local-unsigned` MUST NOT fall back to unsigned mode; unknown, duplicate, or unsupported flags MUST refuse `usage` (exit `2`) before opening any file. |
| `HP-SELF-002` | `decided` | Caller context MUST be taken from the first non-empty value in `HALIGWARD_PULSE_AGENT` -> (optional deprecated compatibility aliases) -> `A2A_AGENT`. It MUST be compared verbatim as a bare localpart against each chat-admitted member's derived localpart; exactly ONE match in the card is REQUIRED (else `caller_context`, `caller_unknown`, or `caller_ambiguous`). Non-chat members MUST NOT match; full MXIDs (`@user:host`) MUST refuse `caller_context`. |
| `HP-SELF-003` | `decided` | Before reading bytes, the reader MUST enforce: `os.Getuid() == os.Geteuid()`; `--card` is an absolute, clean path (`filepath.Clean(p) == p`); every ancestor directory from `/` to the parent is a nonsymlink directory owned by `root` (`0`) or the invoking UID with mode bits `mode & 0o022 == 0` (no group/world write); and the target is a nonsymlink regular file owned by the invoking UID with `mode & 0o022 == 0` and size `<= 1 MiB` (`input_path`, `input_trust`, `input_limit`, `input_unreadable`). Opened fd metadata MUST be re-verified (`fstat`) before bounded read. |
| `HP-SELF-004` | `decided` | Exact raw file bytes MUST match the lowercase 64-hex SHA-256 digest in `--revision sha256:<64HEX>` (`source_digest`), and the COMPLETE card graph MUST pass full validation (`SPEC-003` for v3, `SPEC-004` local-declarations-only for v4) BEFORE any projection is emitted (`card_invalid`). `product-card/v5` and `company-card/v1` MUST refuse (`unsupported_schema`) on the default view. |
| `HP-SELF-005` | `decided` | Every output document MUST explicitly declare `mode: "local-unsigned"`, `caller.cryptographically_verified: false`, `caller.trust: "single-user local trust"`, `known_limit: "caller not cryptographically verified; single-user local trust"`, `source.freshness: "unknown"`, `source.observed_at: null`, and all `observations.*` states as `"unknown"`. |
| `HP-SELF-006` | `decided` | Default self-only projection (`pulse-view/v1`) MUST withhold other members, project managers, parent/result/escalation routes, subscriptions, and profile filesystem paths; `peers`, `direct_reports`, `descendants`, and `superiors` MUST be empty arrays `[]`, and `hierarchy_status` MUST be `"self-only; hierarchy not disclosed"`. |
| `HP-SELF-007` | `decided` | For v4 local snapshots, `source.validation` MUST equal `"local declarations only; source attestations and star reservations unverified"`; for v3 snapshots, `source.validation` MUST be omitted. A v3 member without a declared project (e.g. a v3 keeper) MUST emit `self.project: null`, `self.project_state: "undeclared"`, and `projects: []` without inventing a host project. |
| `HP-SELF-008` | `decided` | The complete JSON output plus trailing newline MUST be buffered in memory before writing to stdout. Refusals exit `1` (query/trust/card/caller) or `2` (usage) with empty stdout and exactly `RULE <name>: $\n` on stderr. A transport write error while flushing stdout emits `RULE output_write: $\n` (exit `1`) as a distinct transport failure. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Public CLI Evaluation Order
1. Parse & validate CLI flags (`usage`, exit `2`).
2. Verify `getuid() == geteuid()` (`input_trust`, exit `1`).
3. Reject missing/empty caller env variable (`caller_context`, exit `1`).
4. Validate `--card` clean absolute path, walk nonsymlink safe ancestry from `/`, open regular owner-held file, re-check `fstat`, bounded read `<= 1 MiB` (`input_path`, `input_trust`, `input_limit`, `input_unreadable`, exit `1`).
5. Compute SHA-256 over exact raw bytes and compare to `--revision` (`source_digest`, exit `1`).
6. Validate remaining caller context syntax (nonempty bare localpart without `@`, `:`, NUL, control chars, or whitespace -> `caller_context`, exit `1`).
7. Decode discriminator (`unsupported_schema` if not `product-card/v3` or `product-card/v4`) and validate entire card (`card_invalid`, exit `1`).
8. Resolve unique chat-admitted member matching caller localpart (`caller_unknown` if 0 matches, `caller_ambiguous` if `>= 2` matches, exit `1`).
9. Project closed `pulse-view/v1` JSON, buffer fully (`output_encoding`), write to stdout (`output_write`).

### Verdict Semantics
- `Admit` (exit `0`): Buffered closed `pulse-view/v1` JSON document + `\n` on stdout, stderr empty.
- `Refuse` (exit `1` or `2`): Empty stdout (except transport `output_write`), single `RULE <rule>: $\n` line on stderr, zero input mutation.
- `Close`: `source.freshness: "unknown"`, `source.observed_at: null`, `observations.*: {"state": "unknown"}`, `self.project_state: "undeclared"` (when v3 member has no project), and `source.validation` limitation on v4 remain explicit unknown/unverified boundaries.

## 4. Wire / CLI / Config / Registry Contract

### CLI Syntax
```text
haligward-pulse me --local-unsigned \
  --card /absolute/clean/product-card.yaml \
  --revision sha256:<64-lowercase-hex> \
  --format json
```
- Unsupported selectors (`--caller-binding`, `--signature`, `--visibility-policy`, `--host-config`, `--trust`, `--clock`, `--member` without `--view environment`, `--sources`/`--root` without `--view discovery`) MUST refuse `usage` (exit `2`).

### Closed `pulse-view/v1` JSON Output Schema
| Top-Level Key | Exact Type / Value |
| --- | --- |
| `schema` | Literal `"pulse-view/v1"` |
| `mode` | Literal `"local-unsigned"` |
| `product` | String: declared `product.id` |
| `member` | String: qualified `<product.id>/<member.id>` |
| `caller` | Closed `{ "agent": <exact localpart>, "cryptographically_verified": false, "trust": "single-user local trust" }` |
| `known_limit` | Literal `"caller not cryptographically verified; single-user local trust"` |
| `source` | Closed `{ "schema": "product-card/v3"\|"product-card/v4", "revision": "sha256:<64hex>", "sha256": "<64hex>", "card_root": "<clean parent dir>", "freshness": "unknown", "observed_at": null [, "validation": "local declarations only; source attestations and star reservations unverified" (v4 only)] }` |
| `query_observed_at` | String: query UTC clock in RFC3339Nano (distinct from `source.freshness`) |
| `self` | Closed `{ "key": "<product/member>", "role": "<Role>", "scope": "product"\|"project"\|"member", "desired_state": "active"\|"parked"\|"retired", "resolved_name": "<full @localpart:server>", "execution_binding": { "key", "operator", "host", "connection" }, "profile": { "requirement": { "context", "compatible" }, "selected": { "version", "source_rev", "lock_sha256" } } \| null (service only), "project": "<product/project>" \| null, "project_state": "declared"\|"undeclared" }` |
| `peers` | `[]` (always empty) |
| `direct_reports` | `[]` (always empty) |
| `descendants` | `[]` (always empty) |
| `superiors` | `[]` (always empty) |
| `projects` | Zero or one entry (caller's declared project only): `{ "key": "<product/project>", "repo": "<repo>", "desired_state": "<State>", "location": { "kind": "local", "path": "<rel>" } \| { "kind": "remote", "operator", "execution_host", "project_locator" [, "checkout_path"] } }` |
| `hierarchy_status` | Literal `"self-only; hierarchy not disclosed"` |
| `observations` | Closed `{ "runtime": {"state": "unknown"}, "registration": {"state": "unknown"}, "installed_profile": {"state": "unknown"}, "assignment": {"state": "unknown"} }` |

### Deterministic Query Refusal Codes
| Rule Code | Exit | Meaning |
| --- | --- | --- |
| `usage` | `2` | Invalid/missing/duplicate/unsupported CLI flags or subcommand. |
| `input_path` | `1` | `--card` not absolute/clean, contains NUL, or violates path rules. |
| `input_trust` | `1` | `uid != euid`, symlink in ancestry or target, wrong owner (not root/uid for dir; not uid for file), group/world writable (`& 0o022 != 0`), or non-regular file (FIFO, device, directory). |
| `input_limit` | `1` | Input file exceeds `1 MiB`. |
| `input_unreadable` | `1` | File cannot be opened or read. |
| `source_digest` | `1` | Exact raw bytes SHA-256 disagrees with `--revision`. |
| `caller_context` | `1` | Missing, empty, or syntactically invalid caller localpart env var. |
| `unsupported_schema` | `1` | Card schema not admitted by default view (`product-card/v5`, `company-card/v1`, etc.). |
| `card_invalid` | `1` | Whole-card v3/v4 validation failed (safe collapsed query boundary). |
| `caller_unknown` | `1` | No chat-admitted member matches caller localpart. |
| `caller_ambiguous` | `1` | Two or more chat-admitted members (including across distinct homeservers) match caller localpart. |
| `self_project_missing` | `1` | Internal inconsistency if declared project cannot be resolved. |
| `output_encoding` | `1` | JSON marshaling failure. |
| `output_write` | `1` | Stdout flush/transport write error. |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Same-UID Impersonation:** Any process running as the same OS UID can set `HALIGWARD_PULSE_AGENT` (or `A2A_AGENT`) to another valid member's localpart; `--local-unsigned` explicitly discloses this via `known_limit` and `caller.cryptographically_verified: false`.
- **Shared Temp Ancestry Rejection:** A shared world-writable directory such as `/tmp` (`01777`) fails the `mode & 0o022 == 0` ancestor check by design; callers and tests MUST use an owner-held `0700` ancestry without weakening the reader.
- **No Secrecy Over Readable Files:** Changing hidden bytes in the card necessarily changes the mandatory `--revision` SHA-256 fingerprint; self-only projection makes no claim of hiding card contents from an OS principal who has read permission on the card file.
- **No Freshness From File Mtime:** `source.observed_at` MUST remain `null` and `source.freshness` MUST remain `"unknown"`; filesystem mtime is never provenance.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Tests | Verification Gate |
| --- | --- | --- | --- |
| CLI selectors & env precedence (`HP-SELF-001`, `HP-SELF-002`) | `CONF-003` | `cmd/haligward-pulse/main_test.go`, `internal/pulse/env_test.go`, `internal/pulse/pulse_test.go` | Exact flag refusal (exit `2`), env precedence chain, unknown/ambiguous caller refusal |
| UID & nonsymlink safe ancestry (`HP-SELF-003`) | `CONF-003` | `internal/pulse/root_trust_test.go`, `internal/pulse/pulse_test.go` | Symlink, FIFO, wrong owner, `0o022` writable dir/file, `uid != euid`, `> 1 MiB` refuse `input_trust`/`input_limit` |
| V3 & V4 self-only projection (`HP-SELF-004`–`008`) | `CONF-003` | `internal/pulse/pulse_test.go`, `internal/pulse/v4_test.go`, `internal/pulse/federation_test.go` | Closed `pulse-view/v1` schema, undeclared v3 keeper project, hidden-data invariance (only pin changes), empty stdout on refusal |
| Race & vet gate | `CONF-003` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/pulse ./cmd/haligward-pulse` | 0 data races, 0 vet warnings |
