# SPEC-015: Product-Card v5 Human Membership & Declared Governance (pulse-view/v5)

<!-- axiloom-spec-sync: key=SPEC-015 type=spec state=accepted rev_no=5 rev_id=rev_h2tw5y6ra6ex2fclw7quyrvewu -->

> **Key:** `SPEC-015` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_h2tw5y6ra6ex2fclw7quyrvewu`)
> **Grounded On:** [SPEC-004](./SPEC-004.md), [SPEC-014](./SPEC-014.md)
> **Supports:** [CONF-004](./CONF-004.md), [SPEC-016](./SPEC-016.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the complete closed `product-card/v5` governance MVP format (adding `principals`, `HumanMember`, `HumanPrincipal`, `Contact`, `Governance`, and separating display `role` titles from mechanical `responsibility` codes) and the explicit read-only governance query (`haligward-pulse me --local-unsigned --view governance`) emitting closed 17-field `pulse-view/v5`.

### Scope
- Complete closed `product-card/v5` root and object extensions building on `product-card/v4` (`SPEC-004`) and canonical public keys (`SPEC-014`).
- Separation of `kind` (`agent` | `human`), free display `role` (`title` `<= 255` UTF-8 bytes), and mechanical `responsibility` (closed 8-value Role code).
- Additional v5 resource bounds (`principals <= 10,000`, `contacts <= 128`/principal, `keys <= 128`/principal, `owners <= 10,000`, `title <= 255` UTF-8 bytes).
- Closed 17-field `pulse-view/v5` JSON output for `--view governance` across `product-card/v3`, `product-card/v4`, and `product-card/v5` (with explicit legacy `undeclared` governance), deterministic sorting, and strict v4-to-v5 authoring rules.
- Explicit supersession of the historical tentative `product-card/v5` discriminator allocation in `SPEC-019`.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **External Owner Authentication & Protected Issuer Pinning (Out of Scope)**: A `Governance` section declares public owner contacts and keys only; it NEVER authenticates keys, proves private-key possession, grants operational authority, or refreshes a protected issuer pin.
- **External Human Caller Authentication & Station Registry (Out of Scope)**: Humans are NEVER matched as `haligward-pulse` agent callers; human contacts do not participate in agent name resolution or caller matching.
- **External Supervised Session Host & Agent Launcher (Out of Scope)** (e.g., Haligward Sanctuary): human members have zero runtime/profile/binding fields and MUST NOT synthesize an agent session.
- **Legacy View Isolation:** Default (`v1`), `hierarchy` (`v3`), `routes` (`v4`), and `discovery` (`v2`) views MUST retain their formats and MUST refuse `product-card/v5` (`unsupported_schema`). Existing v3/v4 converter and change-checker (`SPEC-006`, `SPEC-007`) MUST refuse `product-card/v5`.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-GOV-001` | `decided` | `product-card/v5` MUST require closed root field `principals: list HumanPrincipal` (may be empty `[]`) and allow optional `product.governance: Governance`; every `members[]` entry MUST declare `kind` (`"agent"` or `"human"`), free display `role` (`title <= 255` UTF-8 bytes), and mechanical `responsibility` (closed Role enum). All role-dependent rules MUST use `responsibility`, NEVER `role`. |
| `HP-GOV-002` | `decided` | `HumanMember` (`kind: "human"`) MUST use a portable ID, MUST resolve `principal` to a local `HumanPrincipal` (`principal_reference`), MUST NOT declare `responsibility: "service"`, and MUST forbid `logical_source_ref`, `runtime`, `model`, `profile`, `context_mode`, `binding`, `identity`, `lifecycle`, `clone`, `git_dir`, `station`, `staffing`, `a2a`, and `pulse`. `AgentMember` (`kind: "agent"`) MUST forbid `principal`. |
| `HP-GOV-003` | `decided` | `product-card/v5` MUST enforce additional bounds: `principals <= 10,000` (`principals_limit`), `contacts <= 128` per principal, `keys <= 128` per principal, `owners <= 10,000` (`owners_limit`), and `title <= 255` UTF-8 bytes (`text_format`). Principal IDs occupy a namespace independent of member logical IDs (equal strings across namespaces create NO link). |
| `HP-GOV-004` | `decided` | `Governance.owners` MUST be a nonempty list of unique local `HumanPrincipal` IDs (`duplicate_owner`, `principal_reference`); `Governance.meta_keeper` MUST resolve to a local member OR an `External` declared verbatim in `external_members` (`meta_keeper_reference`). Within each `HumanPrincipal`, `contacts[].mxid` MUST be unique exact full MXIDs (`duplicate_contact`). |
| `HP-GOV-005` | `decided` | `--view governance` MUST accept one explicitly pinned `product-card/v3`, `product-card/v4`, or `product-card/v5` product card (refusing `company-card/v1` with `unsupported_schema` and refusing `--sources`/`--sources-revision`/`--root`/`--member` with `usage` exit `2`). The COMPLETE document—including all unselected principals, keys, and `pulse` extensions—MUST validate BEFORE projection. |
| `HP-GOV-006` | `decided` | On `product-card/v3`, `product-card/v4`, or a v5 card without `product.governance`, `pulse-view/v5` MUST emit `governance: {"state": "undeclared", "owners": [], "meta_keeper": null}` (ignoring any permissive v3 extension fields resembling governance). For legacy self normalization, `self.kind` is `"agent"` and the legacy role is copied to both `self.role` and `self.responsibility`. |
| `HP-GOV-007` | `decided` | When `governance.state == "declared"`, `governance.owners` MUST include ONLY principals referenced by `product.governance.owners`, sorted bytewise by `id`, preserving `contacts` order and sorting each owner's `keys` bytewise by `(purpose, key_id)`. `meta_keeper` MUST emit `resolution: "resolved"` with `member` populated for a local member, or `resolution: "external_unresolved"` with `member: null` for an `External` reference. |
| `HP-GOV-008` | `decided` | `--view governance` MUST preserve self-only hierarchy disclosure (`peers`, `direct_reports`, `descendants`, `superiors` all `[]`, `hierarchy_status: "self-only; hierarchy not disclosed"`), MUST NOT export any `pulse` environment declaration, and MUST collapse card-level v5 validation failures to `card_invalid` (exit `1`) with empty stdout. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Product-Card v5 Member & Governance Structure
- **Member discriminated by `kind`:**
  - `kind: "human"` -> `HumanMember` (no execution binding, no runtime, no profile, no chat caller eligibility). A human project manager's optional `projects[].rooms` routing connection uses `bindings[product.default_binding].connection` (never a human execution binding).
  - `kind: "agent"` + `responsibility: "service"` -> Service Agent (identical to v4 service branch; `kind: "agent"` is the compatibility bucket, not an LLM requirement; forbids `pulse`).
  - `kind: "agent"` + `responsibility != "service"` -> Conversational Agent (identical to v4 conversational branch + optional closed `pulse` extension per `SPEC-016`).
- **Reviewed v4-to-v5 Authoring Rule:** Change `schema` to `"product-card/v5"`, add `principals: []`, omit `product.governance`, set `kind: "agent"` on all members, copy `role` to `responsibility` and initial `role` title, preserve every original field/ID/MXID/path/selector losslessly, and infer ZERO people, owners, contacts, or keys.

### Verdict Semantics
- `Admit` (exit `0`): Complete closed 17-field `pulse-view/v5` JSON document + `\n`.
- `Refuse` (exit `1` or `2`): Usage errors exit `2` before file access; trust/digest/caller/schema/card validation errors exit `1` with `RULE <name>: $\n` and empty stdout.
- `Close`: `governance.state: "undeclared"` (metadata not supplied, NOT authenticated absence of owners), `owner.keys: []` (public material not supplied), `meta_keeper.resolution: "external_unresolved"` (`member: null`), `source.validation` limitation (`v4`/`v5`), `freshness: "unknown"`, and `observations.*: {"state": "unknown"}`.

## 4. Wire / CLI / Config / Registry Contract

### Closed v5 Additional Object Tables (Over `SPEC-004` Shared Objects)
| Object | Exhaustive Required Keys & Types | Optional Keys & Types |
| --- | --- | --- |
| `Card` (`v5`) | All v4 Card keys (`schema: "product-card/v5"`) + `principals: list HumanPrincipal` | none |
| `Product` (`v5`) | All v4 Product keys | `rooms: nonempty list RoomDeclaration`; `governance: Governance` |
| `Common Agent` | `id`, `kind: "agent"`, `role: title`, `responsibility: Role`, `project`, `parent`, `scope`, `binding`, `identity`, `lifecycle`, `desired_state`, `context_mode`, `runtime` | `desired_state_ref`, `capabilities`, `clone`, `git_dir`, `station`, `logical_source_ref` (+ `pulse` on conversational agents ONLY) |
| `HumanMember` | `id: portable id`, `kind: "human"`, `role: title`, `responsibility: non-service Role`, `project`, `parent`, `scope`, `desired_state`, `principal: principal id` | `desired_state_ref: ref`, `capabilities: list Role` |
| `HumanPrincipal` | `id: portable id`, `kind: "human"`, `name: title`, `contacts: list Contact`, `keys: list PublicKey` | none |
| `Contact` | `kind: "matrix"`, `mxid: Full MXID` | none |
| `Governance` | `owners: nonempty unique list principal id`, `meta_keeper: local logical-id OR External` | none |

### CLI Syntax & Closed `pulse-view/v5` Root (17 Exact Keys)
```text
haligward-pulse me --local-unsigned --view governance \
  --card /absolute/clean/product-card.yaml \
  --revision sha256:<64-lowercase-hex> \
  --format json
```
| Top-Level Key | Exact Type / Value |
| --- | --- |
| `schema` | Literal `"pulse-view/v5"` |
| `mode` | Literal `"local-unsigned"` |
| `product` | String (`product.id`) |
| `member` | String (`<product>/<member>`) |
| `caller` | `{ "agent", "cryptographically_verified": false, "trust": "single-user local trust" }` |
| `known_limit` | Literal `"caller not cryptographically verified; single-user local trust"` |
| `source` | `{ "schema", "revision", "sha256", "card_root", "freshness": "unknown", "observed_at": null [, "validation": "local declarations only; source attestations and star reservations unverified" (v4 & v5 only)] }` |
| `query_observed_at` | UTC RFC3339Nano string |
| `self` | `{ "key", "kind": "agent", "role": <title>, "responsibility": <Role>, "scope", "desired_state", "resolved_name", "execution_binding", "profile" (object\|null for service), "project" (string\|null), "project_state" ("declared"\|"undeclared") }` |
| `peers`, `direct_reports`, `descendants`, `superiors` | All `[]` |
| `projects` | Caller's 0 or 1 declared `Project` summary |
| `hierarchy_status` | Literal `"self-only; hierarchy not disclosed"` |
| `observations` | `{ "runtime", "registration", "installed_profile", "assignment" }` each `{"state": "unknown"}` |
| `governance` | `{ "state": "declared"\|"undeclared", "owners": list OwnerView, "meta_keeper": MetaKeeper \| null }` |

- **`OwnerView`:** `{ "id", "kind": "human", "name", "contacts": list Contact, "keys": list PublicKey }`.
- **`MetaKeeper`:** `{ "reference": { "product", "member" }, "resolution": "resolved"\|"external_unresolved", "member": MemberDeclaration \| null }`.
- **`MemberDeclaration`:** `{ "key", "kind": "human"\|"agent", "role", "responsibility", "scope", "desired_state", "project", "principal" (string \| null for agent) }`.

### V5 Card & Query Refusal Codes
- Card-level (`internal/cardv4`): `principals_limit`, `owners_limit`, `duplicate_principal`, `duplicate_contact`, `duplicate_owner`, `principal_reference`, `meta_keeper_reference`, plus all `SPEC-004` and `SPEC-014` rules.
- Query-level (`internal/pulse`): `usage` (exit 2), `input_path`, `input_trust`, `input_limit`, `input_unreadable`, `source_digest`, `caller_context`, `unsupported_schema`, `card_invalid`, `caller_unknown`, `caller_ambiguous`, `output_encoding`, `output_write` (exit 1).

## 5. Honest Threat Model, Security & Access Control Invariants

- **Title-Privilege Isolation:** Setting a worker's free display `role: "keeper"` MUST NOT grant `keeper` scope, reporting privilege, or governance authority; all authorization checks inspect mechanical `responsibility` ONLY.
- **Human Caller Impersonation Prevention:** Supplying a human principal's contact localpart in `HALIGWARD_PULSE_AGENT` MUST refuse (`caller_unknown` or never match a human record).
- **Unselected Principal/Key Integrity:** An invalid key, future `declared_state_at`, or forbidden secret on an UNSELECTED principal (not listed in `governance.owners`) MUST still fail whole-card validation (`card_invalid`).
- **No Authority From Card Edits:** Replacing `product-card.yaml` NEVER updates an operator's protected issuer pin or authorizes a grant signer.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Requirement | Conformance Suite | Executable Fixtures & Tests | Verification Gate |
| --- | --- | --- | --- |
| Complete v5 schema, human/agent/service branches & bounds (`HP-GOV-001`–`004`) | `CONF-004` | `docs/fixtures/v5/governance-v5.json`, `internal/cardv4/v5_test.go` | Agent/human/service controls, title-privilege refusal, human-service refusal, duplicate principal/owner/contact, dangling refs |
| Closed 17-field `pulse-view/v5`, sorting & legacy undeclared (`HP-GOV-005`–`008`) | `CONF-004` | `internal/pulse/governance_test.go` | v3/v4/v5 controls, 2 owners + empty keys, local vs external meta-keeper, old-view v5 refusal, human caller impersonation refusal, unselected invalid key refusal |
| Race & vet gate | `CONF-004` | `TMPDIR="$PRIVATE_0700_TMP" go test -race -count=1 ./internal/cardv4 ./internal/pulse -run "TestV5|TestGovernance"` | 0 data races, 0 file mutations |
