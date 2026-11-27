# Pulse caller discovery and declared environment — contract candidate 2

Status: proposed interaction contract, 2026-11-02. These interfaces are not
implemented by the shipped CLI. The existing local unsigned self-only query
continues to be the usable baseline. Implementation begins after acceptance of
this contract; a source format, inventory entry or query result never launches
a member or admits access to its resources.

## 1. Required result and delivery order

Owner, 2026-11-02:

> «пульс допилить чтоб еще и окружение возвращал»

> «нужен проект дискавери с выворотом от действующего лица (проекцией, то что обсуждали - на уровне / выше /ниже )»

> «у тя тож будет карточка только не продуктовая по проектам а компанейская по продуктам и кто там в них киперы»

> «а в каждом продукте - реф на карточку релативный»

One contract covers three connected results:

1. A member reads its own declared environment: selected Curator profile and
   pins, runtime/model/effort, a2a identity/connection/config selection, working
   root and network selection.
2. A company card inventories products, their hosts, their relative card
   references and accountable keepers. Its company-level member gets a
   company projection; a product keeper's superior can resolve to that member.
3. An explicitly selected source universe supplies same-level peers, ordered
   superiors, direct reports and descendants relative to the invoking member.

The first implementation slice adds environment projection to one existing v3
card. The second adds the company card and composed discovery. Both use the
same output and environment definitions below. There is no dependency on signed
callers, key provisioning, a daemon, scheduling or a new launcher framework.
Those remain separate interfaces. A launch consumer still performs its own
admission, compatibility, custody and liveness checks.

## 2. Compatibility and explicit query selection

The existing invocation stays unchanged:

```text
pulse me --local-unsigned --card ABS --revision sha256:HASH --format json
```

With no `--view`, it retains `pulse-view/v1`, the existing v3 reader semantics,
the self-only field set, empty relationship arrays and the exact current trust
and refusal behavior. It neither reads company cards nor opens additional
sources. No old flag or input silently gains broader visibility.

Proposed environment invocation:

```text
pulse me --local-unsigned --view environment \
  --card ABS --revision sha256:HASH --format json
```

Proposed discovery invocation:

```text
pulse me --local-unsigned --view discovery \
  --card ABS --revision sha256:HASH \
  --sources ABS --sources-revision sha256:HASH --root ABS --format json
```

`--view` has exactly `environment` and `discovery`. The environment view accepts
one `product-card/v3` or `company-card/v1` and returns self plus environment;
it never opens referenced cards. The discovery view requires all three new
source selectors, even when the source list is empty. Its primary card may be
a product or company card. Every unknown, duplicate, missing, inconsistent or
unsupported selector refuses as usage, before input access. Supplying discovery
selectors with the old or environment view also refuses. There is no member
override, context override, implicit card search or signed-to-unsigned fallback.

Both new views return `pulse-view/v2`; `query.view` identifies the selected
view. Initial product-card support remains v3. A supplied v4 card refuses;
conversion or a future v4 reader is a separately specified change.
The existing validator, converter and desired-change checker are unaffected.

## 3. Caller identity and trust

The caller selector remains the invoking session's existing public `A2A_AGENT`
localpart. For each chat member, resolve its explicit binding or the card's
default, then compare exactly `identity_prefix + member.id`. Do not normalize,
guess an alias, parse a workstation from a new name, accept a full MXID in this
selector, or choose a homeserver implicitly.

The environment view requires exactly one match in its one card. Discovery
requires exactly one match across all supplied member records. A company product
entry references a keeper; it does not duplicate that keeper's member record.
Zero matches refuse `caller_unknown`; multiple matches refuse
`caller_ambiguous`, including equal localparts on different homeservers. Each
resolved full MXID must map to one logical member in the composed graph; a
conflicting second member declaration refuses `identity_conflict`.

Keys remain `card-id/member-id`. Company and product ids share the source
universe's key namespace and must be unique. Full MXIDs retain their complete
homeserver. The selected connection's `server_name`, not its HTTPS endpoint or
execution host, supplies that homeserver.

Every successful result retains:

```json
{
  "mode": "local-unsigned",
  "caller": {
    "agent": "demo_beacon_orch",
    "cryptographically_verified": false,
    "trust": "single-user local trust"
  },
  "known_limit": "caller not cryptographically verified; single-user local trust"
}
```

Discovery is an explicit opt-in to projection of the supplied source universe,
not authentication or a visibility entitlement. The input custodian admits the
cards or sanitized snapshots before invocation. A same-UID process can claim
another local context and can read files its OS permissions allow; no isolation
from that process or cryptographic audience enforcement is claimed. A signed
caller/visibility-policy interface remains a future, distinct contract.

## 4. Declared environment

`self.environment` is a closed `pulse-environment/v1` object. Values are card
declarations only. Do not inspect actual profile homes, a2a credential stores,
Keychain, processes, proxy configuration or session files to fill gaps.

| Field | Source and exact meaning |
| --- | --- |
| `schema` | Constant `pulse-environment/v1`. |
| `state` | `complete` or `incomplete` under the rule below. |
| `profile` | Declared profile key, source locator, requirement `{context, compatible}` and selected `{version, source_rev, lock_sha256}`. Local profile paths retain the card's `profiles_root` base; registry references retain repository/directory. No installed-lock claim. |
| `runtime` | Existing member runtime `{kind, model, effort}`; absent optional effort is JSON null, with no guessed default. |
| `a2a` | Existing public agent localpart, full MXID, binding key, operator, execution host, named connection, `server_name` and optional `config_profile`. Connection and config profile are separate selections. The server name is the Matrix homeserver identity; the consumer resolves the HTTPS endpoint through its admitted named connection. Pulse does not forward a legacy endpoint string or invent environment-variable names or an exported shell command. |
| `working_root` | A source-qualified relative locator or null. Use the explicit extension below; otherwise the existing member `clone`; otherwise its declared project's local path; otherwise null. Emit `origin` as `pulse.working_root`, `member.clone` or `project.path`, so this fixed precedence is visible. Resolve against that card's parent, never the query cwd. |
| `network` | Null if undeclared; otherwise exactly a direct or named proxy selection below. Missing does not mean direct. |
| `missing` | Sorted field paths whose declarations are needed for a complete launch description. |

The only new optional member extension is:

```yaml
pulse:
  schema: pulse-member-environment/v1
  a2a_config_profile: demo-config
  working_root: ../beacon
  network:
    mode: proxy
    ref: proxy-main
```

This is a closed extension, read only by the new views. Its keys are exactly
`schema`, optional `a2a_config_profile`, optional `working_root` and optional
`network`. Required `schema` has the literal value above. `a2a_config_profile`
and proxy `ref` are public symbolic selectors matching
`[a-zA-Z0-9][a-zA-Z0-9._-]{0,127}`. They are not file paths, URLs, commands,
inline environment maps or secrets. `network` is exactly `{mode: direct}` or
`{mode: proxy, ref: SELECTOR}`; neither branch accepts extra keys. A direct
selection must be affirmative. `working_root` follows the relative-path rules
in section 6 as a declared locator: check syntax, not existence, symlinks or
containment of its unaccessed target. Input-read containment applies to source
files actually opened, while the launch consumer separately admits its working
root. An unknown extension version/key, malformed value or wrong branch
refuses `environment_invalid`; the old self-only view retains its existing
legacy-extension behavior.

A source-qualified locator is `{source: CARD_ID, base: card, path: RELATIVE,
origin: ORIGIN}`. Profile source locators likewise carry their explicit card
and profiles-root base. These are desired coordinates; returning one does not
open it or prove that it exists. A launcher may map the symbolic config/proxy
selectors through its own admitted configuration; Pulse does not resolve or
execute them.

Completeness requires a declared profile source/selection, runtime kind/model,
chat binding/connection/config profile, working root and affirmative network
selection. The baseline validators already require most profile/runtime fields.
Only absent optional launch declarations produce `state: incomplete`, null
values and `missing`; malformed supplied declarations refuse. Optional effort
is not missing when the card leaves it unspecified. An incomplete environment
is still a useful successful query, but a consumer must not treat it as a
complete launch request or silently fill its missing values. A complete result
also grants no launch permission.

Only self gets its environment. Related-member summaries exclude their profile
sources/locks, config/proxy selectors and working roots.

## 5. Company card and cross-card reporting

The proposed company card is a new discriminant, `company-card/v1`, reusing the
existing v3 connection, binding, profile, member and local identity field
semantics. It is not a v3 product card, is not passed off as one to an old reader,
and introduces no registration or staffing framework.

Its closed root fields are `schema`, `company`, `external_members`,
`connections`, `bindings`, `profiles_root`, `profiles`, `members` and `products`.
`company` has exactly `id`, `description`, `privacy`, `keeper` and
`default_binding`. Id, description, privacy and reference validation reuse the
corresponding v3 product predicates. The keeper references one local company
member with role `keeper`. The member represents company responsibility; its
runtime/profile and identity use the same data shapes as other conversational
members. Company members have no product project reference. Existing optional
member `clone` and the new environment extension can describe a working root.
An empty `products` list is valid. Unknown company-root/product-entry fields
refuse. V3 base fields retain their existing compatibility semantics rather than
being silently converted to v4's stricter subset.

Each product entry has exactly:

```yaml
id: aurora
description: Example product
host: {kind: local, path: ../aurora-host}
card: {path: ../aurora-host/product-card.yaml}
keeper: aurora/product_keeper
superior: example-company/company_keeper
parent_alias: external_company_keeper
```

`card` is a closed object with required `path` and optional `revision`. The
query supplies the exact content pin through its source manifest (or the
primary `--revision` when that product is the primary card). A company revision
that is present must be a well-formed content pin and equal that query pin when
the product is supplied; otherwise refuse `source_digest`. Omitting it does not
weaken query pinning and does not require a company edit when a product changes.
An unsupplied product remains an unresolved inventory entry, without a read.

`id` is a unique product id. `keeper` is a qualified member key whose product
component equals `id`. `superior` references an existing company member.
`parent_alias` is the product keeper's existing external parent identifier. This
explicit mapping is necessary because v3 external-members entries are only
strings: do not infer an account or superior from their spelling. When the
product card is supplied, require that its product id and product.keeper match
the entry, and that the keeper's parent equals `parent_alias`, which is declared
external in that product card. Then replace that external boundary with the
explicit `superior` edge in the composed projection. Do not rewrite the input
card. A disagreement refuses `relation_conflict`, not a company-side override.

`host` is exactly `{kind: local, path: RELATIVE}` or
`{kind: remote, operator: ID, execution_host: ID, locator: PUBLIC_LOCATOR}`.
Remote locators are nonempty public strings without control characters, at
most 512 bytes; they are opaque, never opened, executed or treated as fetch URLs.
`card.path` is always relative to the company card. For a local host it must
identify `product-card.yaml` directly under the normalized host path. For a remote
host retain the literal company-relative inventory locator together with its
remote host context; do not reinterpret it against a remote filesystem or open
it locally. A future remote adapter must specify its coordinate mapping.
Remote entries are reported with an explicit
`remote_unavailable` boundary in this MVP. Supplying one as a local source
refuses `remote_source_unsupported`; live remote retrieval needs another contract.

Company entries do not attest that a host exists, a keeper is registered or a
card is current. A referenced but unsupplied product is still an inventory entry,
with unresolved keeper/source status; it supplies no invented member record.
Neither omission nor remote unavailability triggers an automatic read or fetch.

## 6. Explicit sources and relative coordinates

The primary `--card` and its digest select exact existing bytes in place.
`--sources` selects a separately pinned UTF-8 JSON document:

```json
{
  "schema": "pulse-sources/v1",
  "cards": [
    {
      "id": "example-company",
      "schema": "company-card/v1",
      "path": "../company/company-card.yaml",
      "revision": "sha256:LOWERCASE64HEX"
    }
  ]
}
```

The document has exactly `schema` and `cards`; each entry has exactly the four
shown fields. Each entry's path is relative to the primary card's parent. The
list contains additional cards only. Duplicate ids, duplicate normalized paths,
the primary card repeated, unsupported schemas and conflicting snapshots refuse
`source_conflict` or `source_manifest_invalid`. At most one company card is
allowed. All supplied product cards must be referenced by that company when a
company card is present; otherwise refuse `source_unreferenced`. A product-only
universe with an empty source list supports local product discovery without
inventing a company root.

`--root` is an explicit absolute clean admitted read-root selector, never a card
field and never inferred from `$HOME` or cwd. Primary card, manifest and every
supplied additional card must lie inside it. All relative card paths are
nonempty, contain no NUL/control characters, and have no leading slash, tilde,
URI scheme or platform drive prefix. For local input references, sibling `..`
components are permitted only when normalization stays inside `--root`. Remote
inventory references receive only relative-path syntax checks and no local
filesystem resolution. Multiple spellings of one file do not
create multiple sources. No symlink component is accepted, even if its target
would remain inside the root. Input ownership, ancestor write-mode, regular-file,
UID/eUID and bounded-read checks remain the shipped query's checks.

Company references use the company card as their base; a product's project,
clone and profile references keep the product card as theirs. Do not rebase
them against the primary query card or relocate a real card to change its
meaning. Cross-check a supplied local product card's actual normalized path against its
company entry and its bytes against the query's content pin before composing.
For an additional card the pin is in the `--sources` manifest; for the primary
product card it is the explicit `--revision`, without a duplicate manifest entry.
Compare a company entry's optional revision with that query pin only when present.
A path mismatch refuses `source_reference_mismatch`; a byte/query-pin mismatch or
a present company revision that disagrees refuses `source_digest`. No newest-file, Git branch,
mtime, profile cache or search-path rule selects a different source.

Read only enumerated supplied sources. An unavailable path explicitly supplied
for reading refuses the whole query. A reference deliberately not supplied is
instead an unresolved boundary. This distinction prevents masking a failed read
as an intentionally partial inventory. Supplied invalid or inconsistent sources
refuse even when unrelated to self; no self-only subset of an invalid graph is
returned. No URL, repository clone, remote task system or native runtime home is
opened as a consequence of discovery.

Limits: 1 MiB per card or manifest; 32 additional cards; 16 MiB total supplied
card bytes; existing per-card project/member/nesting limits; 10,000 materialized
members across the universe; 64 reporting hops. A breached limit refuses
`input_limit` before projection. The primary is counted in the aggregate limits.

## 7. Projection and output

Validate every supplied card and its complete local graph before composition.
Build qualified keys, apply only the explicit cross-card external-parent
mapping, then reject duplicate identity assignments, dangling supplied local
references, conflicting parents and reporting cycles. Unknown external ancestors
end traversal at a boundary, not at an invented root.

Responsibility levels are `company`, `product`, `project` and `member`:
company-card members are company-level; product keepers are product-level;
product orchestrators are project-level; other product roles are member-level.
A keeper managing a project remains product-level; no extra orchestrator is
invented. Same-level peers are all other materialized members at the same
responsibility level within the explicitly supplied universe, not equal graph
depth and not necessarily the same parent.

The closed `pulse-view/v2` root contains exactly:

`schema`, `mode`, `query`, `caller`, `known_limit`, `sources`, `self`, `peers`,
`direct_reports`, `descendants`, `superiors`, `projects`, `products`,
`boundaries`, `hierarchy_status`, `observations`, `query_observed_at`.

For the environment view, `query` has exactly `{view}`. For discovery it has
exactly `{view, sources}`, where `sources` is the manifest receipt
`{revision, sha256, root}`. The root-level `sources` list contains the primary
first and additional
sources sorted by id, with id/schema/content revision/sha256/actual card_root,
`freshness: unknown` and `observed_at: null`. No authenticity or current-card
claim is derived from a matching digest. The environment view has a one-item
sources array at the root and no manifest receipt.

`self` retains logical key, role, scope, desired state, resolved full name,
declared binding/profile/project information from the baseline, and adds
`level` and `environment`. On a company card its project is null/undeclared;
do not invent a host project for it. `scope` is `company` there and preserves
the baseline `product`/`project`/`member` meaning on product cards.

A related-member summary has exactly `key`, `role`, `level`, `desired_state`,
`resolved_name` (or null for non-chat participation), `project` (or null) and
`parent`: a qualified materialized key, null at a declared root, or the closed
unresolved reference `{source: CARD_ID, external: ALIAS}`. It has no
environment, profile details, private routes, subscriptions, credentials,
process/session information or assignment payloads.

- `peers`: same level, self excluded.
- `direct_reports`: members whose resolved immediate parent is self.
- `descendants`: all reachable reports, including direct reports, once each.
- `superiors`: nearest parent first, stopping at a root or boundary. No skipping
  an unresolved ancestor to reveal a higher one.
- `projects`: only projects belonging to self or returned related summaries;
  preserve their source-qualified local/remote location and desired state.
- `products`: for company self, all declared product entries; for a product
  caller, entries for self's product and products of returned summaries.
  Each returns id, description, host/card locator, declared keeper key,
  superior key and `resolution: resolved|not_supplied|remote_unavailable`.
  Resolved means consistent supplied declarations, never live presence.

Except for nearest-first superiors, lists sort by qualified key or product id.
Each list includes parked/retired declarations with their desired state. Relation
membership is a graph fact; sharing a homeserver or model does not create an edge.

`boundaries` entries contain exactly `from`, `relation`, `target` and `reason`.
Reasons are `not_supplied`, `external_unresolved` and `remote_unavailable`.
Only references already declared by supplied cards may appear. Do not enumerate
an omitted card's members or include filesystem errors/private source content.
For discovery, emit a boundary for each unresolved parent edge of a materialized
member and each unsupplied/remote company product entry in the source universe.
Sort boundaries by source-qualified `from`, relation, target and reason; a
target is either the same unresolved-reference object or a declared product id.
`hierarchy_status` is `complete` only when that boundary list is empty; otherwise
`partial`. A valid product-only query may be partial because its external parent
is unresolved. An environment query always uses `self-only; hierarchy not
disclosed` and empty relationship/project-discovery/product/boundary lists,
apart from the baseline self project entry. Completeness is relative to supplied
declarations; it never proves that the organization has no other members.

`observations` retains unknown runtime, registration, installed-profile and
assignment states. `query_observed_at` is query time only. Environment and
relationship declarations do not become live observations.

## 8. Refusals and side effects

Retain `RULE name: $` plus newline, empty stdout for pre-output refusals,
exit 2 for usage and exit 1 for input/graph/query refusals. Existing usage,
caller, digest, schema, graph and filesystem diagnostics remain valid.
The new rule names and boundaries are defined in sections 3–7. Emit no raw
input scalar, path, token, YAML excerpt or related-member data in a diagnostic.
A final stdout write failure remains a transport failure and can interrupt
output; it does not retroactively become an empty-output refusal.

The query writes no source, source manifest, profile, cache, account, runtime
state or registration. It performs no subprocess, network request, key lookup,
fetch, install, room action or launch. Buffer and validate the entire successful
JSON document before writing it. Closing a source/read failure must not cause a
retry against another path or a fallback to the older view.

## 9. Acceptance examples and counterexamples

These are contract expectations, not claims of executed new-feature tests.
Implementation tests use isolated synthetic inputs and Go tooling. Every refusal
checks the intended rule/exit, empty stdout and unchanged input bytes/metadata;
nearby valid controls use the same fixture family. No real member context is
overridden to make a real-use test pass.

| Case | Required result |
| --- | --- |
| Existing invocation, unchanged v3 fixture | Same v1 schema/self-only semantics; no extra source reads or environment extension validation. |
| Environment view, complete declarations | v2/environment; exact profile pins/runtime/full MXID/working-root base/network/config selection. |
| No optional effort | null effort; no invented default and no incomplete status solely for effort. |
| Config/network/root undeclared | Success with exact nulls/missing list and incomplete status; no native-home scan or implicit direct network. |
| Direct vs proxy positive controls | Each accepted only with its exact branch; proxy ref retained as symbolic data. |
| Proxy URL/token/command or unknown extension key/version | environment_invalid, no leaked supplied value. |
| Project root differs from cwd and primary company directory | Each locator retains its owning card base and documented working-root origin. |
| Missing mode; wrong format; duplicate view; incomplete source selector set | Usage2; do not access inputs or silently enable discovery. |
| Well-formed wrong primary/manifest/additional-card digest | source_digest1; no partial view. |
| Current unique localpart vs unknown vs same localpart on two domains | Success / caller_unknown / caller_ambiguous; preserve complete resolved MXID. |
| One full MXID declared for different logical members | identity_conflict; never deduplicate away conflicting appointments. |
| Company member with two supplied products | Company products and verified keepers returned; keepers' immediate superior is the declared company member. |
| Keeper, orchestrator, worker on same graph | Correct distinct same-level peers, nearest-first superiors and direct/transitive report lists. |
| Combined keeper/project-manager vs worker under it | Keeper remains product-level; worker remains member-level; peer levels do not depend on hop count. |
| Product keeper external alias agrees vs disagrees with company mapping | Resolve explicit edge / relation_conflict; never rewrite the product card. |
| Omitted referenced product vs explicitly supplied missing file | Partial/not_supplied / input refusal, respectively. |
| Remote inventory entry | Declared locator plus remote_unavailable; zero network/local remote-path reads. |
| Remote entry supplied as a local card | remote_source_unsupported; no copied-card coordinate reinterpretation. |
| Company relative sibling ref inside read root | Accepted if exact path/product id and query-pinned bytes agree; company revision is optional. |
| No company revision; product changed with an updated manifest pin | Valid with unchanged company card and exact matching product bytes. |
| Present company revision equals manifest pin vs disagrees | Valid positive control / source_digest1, empty stdout and unchanged inputs. |
| Absolute/tilde/URI card ref; escape; symlink; duplicate normalized source | Intended path/source refusal before opening a disallowed destination. |
| Invalid supplied non-self graph; duplicate id; second company | Whole-query refusal; cannot hide it by projecting only self. |
| Cycle across company/product mappings; excessive reporting hops | Intended graph/limit refusal with no partial data. |
| Unknown external ancestor | Explicit boundary and partial status; no invented root or skipped ancestor. |
| Parked/retired member | Desired state retained; no process absence/running claim inferred. |
| Another member has private environment/subscription fields | Related summary omits them; self-only environment fields do not spread to peers. |
| Limit exactly met vs next source/member/byte/hop | Valid boundary control vs input_limit. |
| Same valid query repeated | Stable semantic projection/source pins/order; only query timestamp may differ. |

After independent exact-candidate review and signed delivery, the input custodian
selects a real card and actual existing caller. Dogfood environment first with
the positive request and nearby missing-mode/digest refusals. Then admit a
company plus product source set and verify company/member reciprocal projections,
partial inventory and a refused mismatching source. Preserve real inputs and
session state. Source implementation, published release, installed skill bytes,
actual caller use and downstream launcher adoption remain separate evidence.

## 10. Consumer docking and remaining limits

The query hands a typed data descriptor to the existing caller; it does not
construct a Curator command, choose a new model, export another member's a2a
identity or choose actual proxy credentials. A consuming launcher must reject an
incomplete environment, resolve symbolic selections through its admitted
configuration, verify compatible profile pins, and preserve its own security,
one-live-session, identity, provider and custody requirements before any effect.

Before building a consumer against this new descriptor, both sides record the
accepted version and how each profile/config/network selector is mapped. A
changed field or mapping returns to the affected sides before dependent work.
Integrated review binds the exact product candidate; this contract does not
replace any source owner's review or current operational hold.

This MVP does not resolve remote cards, authenticate the caller, infer observed
runtime state, mutate a company/product card, grant cross-product access or
launch anything. A later implementation of one of those behaviors requires its
own explicit interface and acceptance evidence.
