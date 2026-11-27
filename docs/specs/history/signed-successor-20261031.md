# Product-host successor input contract

Candidate 02 — complete design for review, 2026-10-30. Proposed schema allocations only;
none is admitted by the shipped tools. This document includes the field contract, paired
examples and requirement mapping as one review unit. It implements nothing.

## 1. Decision proposed and preserved baseline

Select **one canonical `product-card.yaml` in the declared product host**, containing an explicit,
immutable set of operator-owned member documents. The current operator's document may be embedded.
Future contributions may be supplied as pinned files. There is no second canonical card, automatic
merge, directory discovery, matching-parts certificate or prerequisite registry service.

Propose `product-card/v5` and the subordinate formats below. Preserve the implemented v4 reader,
converter, change checker, fixtures, caller-v1 grammar and all existing legacy logical keys/source
pins. The stable product id is preserved, including existing `swarm/...` qualified member keys;
`swarma` display wording and `swarma-host` placement do not relabel it. This is a preservation choice,
not an assertion that the old card was inspected. A later stable-product-id change is **unavailable
under this contract**: it needs an explicit separately accepted continuity/migration contract. Do not
fabricate an old-to-new mapping, rename accounts or repin rewritten historical sources.

A seat is a descriptive stable member, not a Chain identity cell, running process or model. Project,
role, star and Matrix account changes retain the seat only through their admitted transition; runtime
replacement alone changes no member/key. Counts remain advisory. Structure and public index describe
admitted facts; they issue no grants. Current scoped verbal trust and later existing grant integration
are already answered directions, not questions reopened here. Foreign-owner acceptance, physical
custody, host no-remote hold and every protected-operation boundary remain effective.

## 2. Encoding, bounds and immutable bytes

The root is UTF-8 YAML or JSON, exactly one mapping/document. Retain v4 rejection of duplicate keys,
unknown fields at every defined object, aliases, anchors, merge keys, explicit tags, non-JSON scalars,
non-finite numbers and credential/live-state content in structural records. Defined key-publication
status/validity fields below are not process observations; do not apply a blanket v4 status-key ban
to those new subordinate records. JSON subordinate documents are UTF-8, one
object, no BOM, duplicate keys, trailing document or unknown fields. Hash **exact supplied bytes**,
never a reserialized object. No general canonical-JSON/signature protocol is invented. All new structural objects reject null;
only the explicitly named key-document fields below and unchanged caller-v1 nullable digest allow it. Embedded JSON
is a JSON/YAML string whose decoded UTF-8 bytes are the subordinate document; its digest hashes
those bytes, not the outer escaping. The decoded value must itself meet the closed JSON contract.

Explicit proposed limits: root 1MiB; each JSON subordinate 1MiB; each public file 4096 bytes; all
selected bytes including root 16MiB; at most256 member sources,256 operators,1000 projects,10000
materialized members,20000 historical key entries,10000 naming entries of each table,32 nested
mapping/array levels and1000000 parsed nodes across the selected input set. A repeated reference to
one identical blob counts once by digest and bytes; different bytes with one digest claim refuse.
Existing v4 limits still apply to the derived structure. Refuse before expansion/output on any limit.
These are reviewable engineering limits, not inherited platform quotas or new spend defaults.

Primitive vocabulary: `slug` is canonical lowercase ASCII `[a-z][a-z0-9]*(?:-[a-z0-9]+)*`,1–40 bytes;
`digest` is64 lowercase hex; `key_id` is43 unpadded base64url characters decoding to32 bytes;
`uint` is an integer1..9007199254740991. `stamp` is exactly whole-second UTC
`YYYY-MM-DDTHH:MM:SSZ`, a real calendar instant. `qualified` is preserved product id plus `/` plus
member id; member-id/legacy nonportable-key rules are exactly v4, not new normalization. No trim,
case fold, percent decode or fallback suffix. Retain v4 field grammar unless replaced below.

A new `file-path` is canonical slash-separated relative components, no empty component, `.`/`..`,
backslash, drive/absolute/home prefix, NUL or control character. Project location paths retain v4's
separate grammar permitting `.` and admitted `..`. Never apply file-path grammar to project paths.
Rooted reads must reject symlink/containment escapes and changed bytes, not silently widen authority.

## 3. Closed root and source objects

All fields listed as required are mandatory; everything else is forbidden unless explicitly optional.

| Object | Required fields | Optional fields / exact changes |
| --- | --- | --- |
| v5 root | `schema`, `product`, `external_members`, `connections`, `bindings`, `profiles_root`, `profiles`, `projects`, `member_sources` | No others. `schema` exactly `product-card/v5`. **member_sources replaces root members**; there is no duplicate materialized member list in the file. |
| Product | All v4 Product fields plus `identity_key_registry`, `name_registry` | Optional `display_name`: nonempty descriptive text, no authority/rename. Original id/keeper/host/topology semantics retained. |
| Member source selection | `id`, `operator`, `operator_ref`, `revision`, `document` | id/operator slug; operator_ref preserves exact v4 Binding.operator text; revision as below; document is a JSON Blob. One selected source per admitted publisher mapping,1–256 sources, no sharding or precedence. |
| Member document | `schema`, `product`, `operator`, `sequence`, `state`, `members` | schema=`pulse-member-source/v1`; product exact root stable id; operator exact selection; sequence uint; state=`active` or `withdrawn`; members array of Member objects below. |
| Member | All applicable v4 Member fields plus `identity_key` | All v4 conversational/service branches/options remain; identity additionally admits the compact branch in section6. No source/observation/assignment/lease extensions. |

The **new-source revision type**, used only by MemberSourceSelection.revision,
Blob(kind=supplied-file).revision and IndexOperator.revision, is either `git:` plus40 lowercase hex, or `sha256:` plus64 lowercase hex. It is a pin,
not a branch/tag/URL/latest selector. This grammar does **not** apply to preserved
Member.identity.source_ref.revision, Member.logical_source_ref.revision, their LegacySource
manifest entries, or pulse-caller/v1.card_sources[].revision and view root provenance. Those retain
their existing exact grammar and admitted bytes, including fixture-v3-001 and
fixture-compat-id-001. Never rewrite historical pins to add git:/sha256: prefixes. Git pins require admitted source provenance binding that commit
to these bytes. For MemberSourceSelection.revision and IndexOperator.revision, a sha256 revision
equals the selected document digest. Blob(kind=supplied-file).revision instead identifies the
independently admitted package snapshot; its per-file sha256 separately pins the selected bytes.
The receiving context must bind that exact package revision/root and supplied file set independently;
this is not a claim that a package digest equals each file digest or a new archive/manifest service. Receiving context independently
admits publisher, exact pin and actual authority; a digest, JSON claim or Git author's name alone is
not admission. A host revision itself is pinned externally, not embedded into itself.

JSON Blob is exactly one of:

| kind | Exact fields | Resolution |
| --- | --- | --- |
| `embedded-json` | `kind`, `text`, `sha256` | text string decoded to exact JSON bytes; digest equality required. No filesystem access. |
| `host-file` | `kind`, `path`, `sha256` | file-path relative to canonical host snapshot directory, confined by separately admitted root. |
| `supplied-file` | `kind`, `package`, `revision`, `path`, `sha256` | package slug selects independently admitted supplied snapshot; path under that package's admitted root. Exact revision must match admission. No fetching. |

Public Blob permits host-file or supplied-file only, same closed fields; its bytes are raw DER rather
than JSON. Packages are caller-supplied named snapshots/files, not archives to extract, network
locators, a registry service or additional canonical product cards. Package ids are unique within the
receiving context and cannot be reinterpreted by a document. Missing package/file yields unavailable;
a supplied wrong revision/hash yields integrity refusal. No ambient path search, credential discovery
or implicit parent/package fallback. JSON object order has no semantics; all digests remain byte pins.

Publisher namespace and preserved operator reference are distinct. New `operator` fields in member
source selections/documents, key-index entries/documents, selected key/predecessor/view references
and public-file namespaces are safe slug **publisher namespaces**. Existing Binding.operator remains
exact v4 nonempty text; it need not be a slug. Selection.operator_ref is that exact preserved text.
The receiver independently admits a one-to-one `(publisher namespace, operator_ref)` mapping;
selected source declarations must agree byte-for-byte. Neither direction is inferred by case folding,
trimming, transliteration, replacing spaces or choosing a host name. Unadmitted, conflicting or
many-to-one aliases refuse. There is one source per namespace and per exact operator_ref. The
fictional simple mapping fixture→fixture remains valid. An admitted namespace operator-a may map
to preserved text Operator A without changing any binding, source pin or identity. Arbitrary operator
text is never interpolated into a path. Index/key/custody admission joins through this same mapping;
retained historical operator namespaces without current members still require independently admitted
historical mapping. No new operator registry/service, grants or authority are created by this declaration.

A root's source order is not precedence. Resolve all selected sources, check closed shapes, then
materialize the disjoint union of their members, sorted by qualified key for deterministic downstream
processing. Every member's binding must resolve and its exact operator must equal selection.operator_ref;
selection.operator must be the independently admitted publisher namespace for those bytes.
Every member comes from exactly one selected source; duplicate logical keys refuse even when equal.
An operator cannot publish a second operator's member, binding change or key. Root authority covers
product/projects/profile catalog/source selection; member ownership does not allow unilateral changes
to those root facts. Receiver admission must cover the publisher's exact member set and relationship/
placement scope. Self-appointment of parent/role/authority or a cross-namespace edit fails admission,
including correctly hashed edits. The format is not a substitute for the existing authorization route.

Keep all v4 structural rules after union: exactly one product keeper with declared external parent,
local orchestrators reporting to that keeper, other roles reporting to their project manager, fixed
responsibility scopes, graph acyclicity and superior-hop bound. Merely parsing an external-shaped
parent does not admit arbitrary foreign parent graphs. Multi-operator members may coexist **inside
this same product/graph** when admitted. External products remain declared opaque boundaries with
separately authorized snapshots; no foreign membership is imported by a source reference.

An active member source is nonempty. A withdrawn source has an empty members array; it can be
recognized as a withdrawal receipt but cannot satisfy a current selected structure. Missing/withdrawn
selected source refuses whole structural qualification; never return a smaller apparently complete
card. A next admitted host revision must explicitly resolve retained/retired seats rather than silently
reuse withdrawn facts. Removal is not automatic retirement. At a preserved old snapshot, label the
answer historical/last-received and never claim current authorization.

Receiver context pins known publisher sequence floors and exact current accepted source pins plus
known withdrawals/supersession. Same sequence with different bytes is equivocation/refusal; lower
sequence is rollback/refusal for current use. Different publishers' sequences have no global ordering.
A reader does not advance floors, create a ledger or sign a receipt. Independently admitted refresh
changes context. A stale host pin cannot revive a known withdrawal. First-contact/offline input proves
only the admitted last-received snapshot, never unseen-current state. No per-part certificate or
requirement for two matching source signatures is introduced.

## 4. Structural root, paths and preservation

Canonical card directory, source/package roots and admitted filesystem root are separate caller
inputs. Host project is local path `.`; project locations resolve relative to card directory. Siblings
such as `../beacon` are valid only inside the explicitly admitted containment root. Tasks resolve
relative to the selected project directory. Registry/name files resolve relative to host or selected
package root as their Blob kind says. profiles_root/profile paths retain v4 semantics. Origin URLs
are observations, not repository grammar or remote-execution claims. `repo` remains host/owner/name
or deliberately admitted `local`. Remote task locators are opaque, not fabricated local files.

All real v4 fields and source/legacy pins survive an eventual translation: product/member keys,
parent mapping, bindings/connections, desired runtime/lifecycle/parked state, task/station/result
references, independent review requirements, service branch and profile requirement/selection.
Embedding an immutable source does not make it an installed profile or running member. No
observation/profile-null/fixture substitution is allowed. root display_name is the sole naming label
addition; it cannot alter qualified keys. Optional staffing counts remain advisory declarations.

Existing source-v3-to-v4 converter still requires the selected host project already exist in its valid
source and resolve to the target directory. This design does not repair that by fabricating history.
Adding a missing actual host or new projects is a distinct admitted desired-structure change against
preserved source facts, not lossless conversion. The later implementation must distinguish those
operations, review their exact deltas and run the existing preservation checks where applicable.

## 5. Public index and key selection

Product.identity_key_registry is exactly either `{state: unavailable, reason: not-admitted}` or
`{state: selected, index: JSONBlob}`. Member.identity_key is exactly one of:

- `{state: unavailable, reason: not-admitted|not-published|module-contract-unavailable}`;
- `{state: selected, operator: slug, generation: uint, key_id: key_id}`.

These are **new v5 closed unions**, never null/unknown fields accepted in current v4. Unavailable
means no qualified binding is claimed, not proof there is no key. No conversational/service member
is forced to create a key. A structurally valid card may have every key unavailable; that is not a
key-qualified deployment. A selected member requires a selected registry and an exact resolving
entry. Unavailable registry with a selected member is inconsistent and refuses; a selected but
missing supplied registry is unavailable for key qualification, never a current-valid key. Structural
and key qualification are distinct named results, not an unmarked global success.

Propose new versions for the completed field allocation rather than silently redefining the earlier
inert v1 examples:

| Object | Exactly required fields |
| --- | --- |
| Index | `schema`, `product`, `operators`; schema=`pulse-key-index/v2` |
| Index operator | `operator`, `revision`, `document`; operator slug, immutable revision, JSON Blob |
| Operator key document | `schema`, `product`, `operator`, `sequence`, `keys`; schema=`pulse-operator-keys/v2`, sequence uint |
| Key entry | `member`, `purpose`, `profile`, `algorithm`, `generation`, `key_id`, `custody_scope`, `vault_record`, `public_key`, `status`, `status_at`, `not_before`, `not_after`, `supersedes` |
| Vault record | `kind`, `service`, `purpose`, `version`; kind=`key`; service/purpose `[a-z0-9-]{1,40}`; version uint equals generation |
| Public descriptor | `format`, `blob`; format=`p256-spki-der`; blob is Public Blob |
| Predecessor | `operator`, `key_id`; no other fields |

Index operators are unique, nonempty, exact admitted publisher namespaces (maximum256), joined to the admitted exact operator references above. Each document must match
root product/operator. Empty key lists are allowed: no keys published is different from an unknown
registry. Entry.member is exact qualified logical member. Entries for historical seats absent from a
current card may remain as retained history; they cannot create a current member or selected binding.
Active entries must refer to admitted materialized members; entries for absent historical seats
must be retired/revoked. At most20000 entries total across selected documents. Every selected reference resolves
to exactly one entry matching member/publisher-namespace/generation/key_id and current desired
custody mapping. Selected namespace resolves through the admitted mapping to the member’s exact
Binding.operator, never direct slug-to-text equality or normalization.
Do not choose newest, nearest or another entry on failure. Do not duplicate the public locator in the
member: the index→operator→public-file chain is the single binding. This deliberately replaces the
older proposed duplicated member.reference with one normalized selector. Host-file or supplied-file operator-document paths are exactly
`identity-keys/operators/OPERATOR.json`; public paths are exactly
`identity-keys/public/OPERATOR/KEY_ID.spki.der`, with the entry’s exact operator/key_id. Embedded
operator JSON has no path but the same namespace checks. These paths are relative to their
explicit host/package root. Copied correctly hashed cross-namespace files refuse.

The **only presently concrete consumer profile** is proposed name `mac-keyvault-p256-spki/v1`:
purpose exactly `member-public-binding`, algorithm exactly `ec-p256`. This is a descriptive Pulse
public-binding purpose, **not** a vault usage, grant, bridge/message key or claim of an identity cell.
Vault_record.purpose is the actual independently admitted address component, not this purpose enum.
The owning source at mac-infra commit e96dc9950bc360e75c8c31b71b131aca4508e0de defines record
schema2/address tuple and fingerprint/P-256 parsing: signerclient/record.go and result.go. This profile
uses those public contracts; it introduces no private-store access. The registry issuer is the admitted
operator publishing its namespace, not the vault Record.issuer (which is an X.509 certificate issuer,
nil for a key), the member itself or the host index writer. The admitted operator/source route and
exact source pins establish publication acceptance externally. JSON contains no self-authorizing grant.

Exact P-256 rule: parse one canonical DER SubjectPublicKeyInfo containing id-ecPublicKey and
prime256v1, uncompressed valid on-curve point, no trailing data; canonical DER re-encoding must equal
input and current profile size is91 bytes. sha256 is lowercase hex SHA-256 of those exact bytes;
key_id is unpadded base64url of the same32-byte digest. Hashing PEM/path text or substituting P-384,
Ed25519 or SLH-DSA refuses. The canonical-byte equality is a Pulse consumer constraint in addition
to the source's parser; do not claim the source checks all Pulse namespace/admission rules.

custody_scope is a public opaque slug mapped independently to operator/host/OS principal. It is not
a private locator, OS username, Keychain label or proof of possession. Selected scope must match the
member's admitted desired placement. `(operator,custody_scope,kind,service,purpose,version)` is unique;
key_id cannot be rebound to another member/record. Generation orders one record, not the logical
seat across stores. A new admitted scope may start at1. One active binding per qualified member,
across selected operator documents; no same private key reuse across distinct member bindings.

status is active/retired/revoked. status_at and not_before are stamp; not_after is stamp or explicit
null (unbounded); supersedes is Predecessor or explicit null (initial enrollment). These narrowly
specified nulls occur only in the new subordinate document; they do not weaken v4 or v5 structure.
not_after must exceed not_before. Future status_at refuses at explicit evaluation time. Current key
qualification requires active, status_at<=now, not_before<=now, and now<not_after if bounded. A retired
entry is historical only; revoked never qualifies current use. Historical bytes may explain revocation
without rehabilitating a signature or action. Key status is an operator assertion with admitted source,
not a claim mac-keyvault itself has revocation state.

A predecessor must resolve to a retained exact earlier accepted entry for the same member, acyclic;
receiver admission pins predecessor history when outside the selected documents. If that history is
unavailable, continuity is unavailable, not initial enrollment. Same-record rotation increases version,
retains old entry and explicitly selects successor. Cross-operator transfer requires both actual custody
dispositions plus accepted structural change. Host/OS-user transfer requires a new target key/record,
not export. Missing old private key does not require using it to authorize recovery; existing admitted
operator authority owns recovery. No signing broker or automatic transfer is introduced.

Operator documents use the same accepted-pin/sequence-floor/equivocation/withdrawal rules as member
sources. Known revocation overrides older active pins. An offline snapshot cannot attest unseen-current
status. Current key qualification requires separately admitted evaluation time and finite positive age
bound on context's last accepted refresh; missing/stale context is unavailable and cannot return
current-valid. No60s default is selected. A historical read needs no current-use claim. Read-only
consumption never updates floors or removes a private generation.

Book Ed25519 message/attestation and SLH-DSA identity roles remain known distinct purposes, with
exact adopted module wire revisions and actual custody still unavailable here. They are **not admitted
new profile enum values**. A member awaiting those inputs uses module-contract-unavailable; do not
encode imaginary Ed certificates/SPKI, substitute P-256, infer an identity id or treat a book paragraph
as a module deployment. Grant/attestation/owner-registry/bridge format stays with its owning module.
No grant serialization or root/signer provisioning is added by this contract.

## 6. Naming input and explicit compatibility

Product.name_registry is either `{state: unavailable, reason: not-admitted}` or
`{state: selected, registry: JSONBlob}`. Existing legacy-exact and domain-star-v1 remain byte-for-byte
unchanged. They do not require the new registry merely for preservation. The additional member
identity branch is exactly `{scheme: project-star-v1, star: slug}`. It requires a selected admitted
naming snapshot and caller-supplied existing reservations; it allocates none.

Closed proposed `pulse-name-registry/v1` JSON has exactly `schema`, `projects`, `stars`, `accounts`:

| Table entry | Exact fields |
| --- | --- |
| projects | `zone`, `project`, `product`, `state` |
| stars | `zone`, `product`, `primary_role`, `star`, `holder`, `state` |
| accounts | `mxid`, `holder`, `state` |

zone uses naming amendment DNS grammar; project/product/star slug; primary_role is the existing full
role enum; holder qualified; state active/retired. Projects are unique by(zone,project) across products;
stars by(zone,product,primary_role,star); accounts by full MXID. All retired reservations remain,
never automatically reused. At a selected tuple each active reservation must name the exact product/
member and its resulting MXID; any duplicate key, even equal duplicate, refuses. Pending tuples are
not represented as allocated. Separate product histories require separately pinned union admission
by the zone's actual allocator; one card does not assert it owns the whole zone.

Forward/reverse mapping is exactly identity-names-v2 sections2–6: full name role-star.project.product.zone;
MXID @project.role-star:zone; project/role/star canonical, known role code, localpart<=64 bytes, labels
<=63 and full name<=253. Reverse lookup uses the pinned project owner, never guesses product from
MXID. Every lookup respects audience policy. Current compact qualification, like current key qualification, requires an independently admitted
finite positive context age bound and exact accepted refresh/pins; no default is supplied. Historical
resolution is explicitly bound to its snapshot and is not a current allocation verdict.
Missing/stale/conflicting naming input makes compact
resolution unavailable/refused; never falls back to old spelling or account registration. Existing
legacy zone/project collisions are preserved history and block only dependent new compact admission.

This registry snapshot is a **read-only witness to an existing admitted allocation**, not the allocator,
atomic CAS, DNS, chain identity or account existence. Actual zone-wide admitted writer/reservation
route is a separate required input before live cutover. No new account, alias or new scheme is admitted
by accepting this document. Display_name cannot change naming tuple product or reservation holder.

## 7. Caller-v1, audience and query-version boundary

Keep pulse-caller/v1 exact fields, SSHSIG exact bytes and namespace, host-selected signer/execution
binding and self-only/pinned pulse-visibility/v1 rules. No extra source/key/visibility field is smuggled
into that envelope. Its card_sources entry pins each complete canonical root revision/SHA; the root's
transitive Blob digests pin the member/index/operator/public/name documents. Legacy proof files
remain independently supplied as v4 requires. A caller pin is not source-publisher admission: both
checks are required. Extra product snapshots remain explicitly supplied and allowlisted. A root
cannot add an unpinned extra product merely by calling it a package.

No caller-v1 verifier/query is shipped now. A future version-aware consumer may retain that envelope
with an admitted capability to interpret v5 transitive closure. An old consumer refuses unsupported
root/version. Do not strip fields/downgrade in place or change old v1 view semantics silently.

For v5 projections propose pulse-view/v2 to resolve the prior anonymous-restricted-edge ambiguity.
Closed output has exactly `schema`, `subject`, `sources`, `self`, `peers`, `direct_reports`, `descendants`,
`superiors`, `projects`, `observations`, `scope`, `snapshot`. schema is pulse-view/v2; subject qualified; scope is
literal `audience-scoped`, never complete-organization. sources is the already caller-admitted list of
`{product,revision,sha256}` roots, without hidden source counts or subordinate filenames. observations
is an empty array in this input-only unit: no observation producer is allocated.

`snapshot` is exactly `{interpretation,knowledge,evaluated_at,refresh}`. interpretation is explicitly
selected `last-received` or `historical`; knowledge is always `received-state-only`; evaluated_at is
the explicit evaluation stamp. refresh is exactly `{state: unavailable}` or
`{state: admitted,at: stamp,max_age_seconds: uint}`. Its at/bound are the receiving context's
independently admitted refresh facts applicable to the supplied roots, not a file mtime or key status
timestamp. No source locator, hidden refresh count, private-context digest or per-hidden-source state
is emitted. These public evaluation/refresh values must be admitted for caller disclosure; if their
provenance is unavailable or nondisclosable, refresh is unavailable and current key/name qualification
cannot be claimed. Evaluation time is required for either interpretation; missing time refuses the view.
There is no implicit query mode, time or freshness default and no new caller-v1 field: a future
version-aware consumer receives the explicitly admitted interpretation/evaluation context separately.
The label applies uniformly to the structural snapshot, not unseen-current organization state.

Historical reads may explain an intact previously admitted source whose later withdrawal is known,
using exact historical source/admission pins; the known withdrawal still forbids its current use.
No missing source or corrupt/unadmitted historical bytes are waived. A withdrawn empty source does
not manufacture the prior member list. `last-received` describes current received structural knowledge,
not current operational authority. A stale/unknown refresh can support that labeled structural read,
but cannot produce a key/name qualified-at-evaluation result. Fresh at evaluation means 0 <= evaluated_at - refresh.at <= max_age_seconds; future refresh.at
or missing/nonpositive bound cannot qualify current keys/names. No generic freshness period is invented.

self is the visible Seat object; peers/reports/descendants/superiors are arrays of visible Seat objects.
Seat has exactly `member`,`role`,`project`,`desired_state`,`lifecycle`; project is the closed
object `{product,id}`, preserving the source card’s exact stable product and project ids; optional `parent` only if that
parent is visible, optional `identity` only when admitted naming/legacy resolution is available, and
optional `key` only if selected, visible and its public binding can be explained under the rules below. Parent is qualified; identity is exactly
`{mxid,qualification}` for a chat identity or omitted for non-chat; key is exactly
`{operator,generation,key_id,qualification}`, where operator is the admitted safe publisher namespace.
qualification is `qualified-at-evaluation` or `historical-reference` in either object. In historical
interpretation only historical-reference is allowed: it states the pinned name/binding, not validity at
that historical time or now. It may describe a retained revoked/retired binding without rehabilitation.
In last-received interpretation qualified-at-evaluation requires all relevant concrete key/name rules,
explicit evaluated_at, fresh admitted refresh and no known withdrawal/revocation conflict. It means
qualified under the received context at that time, never unseen-current authority or a grant. If those
checks are unavailable, omit that optional object rather than return a misleading qualification.
Legacy-exact identity preservation remains explainable as historical-reference even with last-received
structure; only a separately qualified naming resolution gets qualified-at-evaluation. Structural and
optional binding interpretation therefore cannot be confused.
Missing optional facts are omitted, never null. projects contains exactly `{product,id,source,location}` entries for visible seats only. source is
exactly `{revision,sha256}` and must match the corresponding already admitted root in sources for
that product; no raw path or new root is introduced. Uniqueness/sort key is `(product,id)`, compared
lexicographically by product then id. Seat.project matches that exact pair. Each unchanged relative
local location resolves under **that source root’s** caller-admitted card directory/containment root;
remote location retains its original opaque semantics. Root association comes from the admitted
invocation context, not an emitted absolute directory. Two allowed products may both have project
beacon/location '.', and both entries remain distinct. Never merge them, guess a root or prohibit
valid extra products. A project reachable only through hidden seats contributes no entry. This deliberately narrow
view does not export profile/custody/operator file details. A richer future view is a separate version.

Construct the induced graph on visible, admitted members. Peers use responsibility level, not depth;
self excluded. Reports are visible direct edges, descendants traverse visible edges only, superiors
traverse visible ancestors nearest-first and stop before a hidden/unavailable node. No skip across
hidden nodes, restricted edge marker, count, hidden identifier or error locator. Others sort by qualified
key; self excluded from reports. Parked/retired visible seats remain. An allowlisted unavailable external
ancestor simply stops traversal; scope never claims completeness, and no boundary object is emitted.
A separate raw custodian diagnostic can identify missing authorized inputs only outside this view;
it is not returned to a caller merely to explain a hidden edge.

For equal visible facts/admitted public root provenance, adding/removing hidden members must not
change returned semantic fields/counts/order/diagnostics. Full-integrity checks may generically refuse
whole input, as already required; caller errors never include hidden ids/paths or failure indexes.
This does not promise constant-time behavior or secrecy of root provenance already in the caller
pin. If root hash/access itself is secret, supply an admitted sanitized snapshot before invocation.
Same-OS-principal raw filesystem access is not isolated by Pulse. Disclosure/use/store/forward
permissions remain distinct; a pinned snapshot or hierarchy output grants no effect authority.

Structural source/shape/hash/caller/binding/admission failures, including a supplied key/name document with
wrong bytes or a forbidden shape, refuse the entire requested view with
no partial output. A missing selected key/name file may leave a structurally qualified seat with key/
identity omitted, **without claiming those operations qualified**. Missing selected member source
cannot be hidden by omission. For pure v4 queries retain the accepted v1 contract; callers explicitly
select the v2 view under the future admitted reader before any writer emits v5. No API/command flag
or runtime route is claimed as existing by this version description.

## 8. Transition, validation stages and review acceptance

Implementation, if later assigned, must stage: exact source/caller admission → decode/bounds/digests →
resolve complete member union → v4-compatible structural relations/legacy proof → optional key/name
qualification → audience projection. No source writes, key operations, network fetches or side effects
at any stage. Shape/authority/integrity failure produces no partial materialized card/file; unavailable
optional qualification stays explicit in the internal result and cannot masquerade as verification.
The view envelope above explicitly carries historical/last-received/evaluation interpretation;
no runtime exit-code API or separate unspecified public qualification envelope is assumed.

For a v5 snapshot with no compact identity, a **review/validation adapter** can construct an in-memory
v4 document: replace member_sources by resolved members; remove only display_name, key/name registry
and Member.identity_key; set schema v4. Run unchanged v4 validation with exact legacy/reservation
premises. It is a necessary structural check, never evidence the original v5 key/source contract passed.
It must not publish that stripped object as a second canonical card. Compact branch must instead get
all equivalent v4 structural checks and the explicit new naming rules, never fake a legacy/domain-star
identity merely to make the old validator pass. No automatic lossy v5→v4 conversion is offered.

Before any live writer/cutover: accept this whole design; independently review exact implementation;
ship version-aware reader/negative controls; agree actual host/source admission and profile/legacy/
public module/custody inputs; verify caller/audience compatibility; only then separately admit actual
host creation/edit, source migration or account/key operations within their holds. The host can remain
local with immutable Git/digest pins. Lack of real public keys does not block format acceptance or a
structural snapshot, but does block any claim of real key qualification. No missing tool/profile/reviewer
launch is permission to weaken exact-head independence or custody.

## 9. Requirement mapping and explicit unresolved inputs

| Requirement | Exact proposal | Status / real dependency |
| --- | --- | --- |
| Canonical host/root | Sections1,3,4; one product-card.yaml; projected product/project/source pins preserve each locator base | Filesystem/source custody and actual root admitted separately; no remote creation. |
| Preserve stable logical keys | Product.id unchanged; display_name optional; exact operator_ref mapped losslessly to safe publisher namespace; sections1,3,4 | Stable-ID migration deliberately unavailable; no guessed continuity. |
| Operator facts/source set | member_sources plus closed member document/Blob; section3 | Actual publisher scope/pins/withdrawal knowledge external; embedded current source allowed. |
| Parent/external scope | v4 graph retained; one union across admitted operators | No arbitrary foreign-parent expansion or authority from self-appointment. |
| Key kind/path/purpose | Section5 normalized member selector and index→operator→Public Blob | Only concrete P-256 profile; Ed/SLH adopted module/key-purpose/custody unresolved, not substituted. |
| Real generation/withdrawal | Full record/custody tuple, supersedes/status, receiver floors and explicit historical-reference versus qualified-at-evaluation output | Actual public bindings, operator dispositions and refresh horizon required for current use. |
| Compact names | Section6 new scheme and closed read-only registry | Exact real zone allocation source/cutover not conferred. Preserve old names. |
| Caller self-only/audience | Section7 caller-v1 unchanged; explicit v2 view with qualified project/source association and snapshot/evaluation/refresh labels | Reader capability and actual local signer/execution context unimplemented. No broad own-org default. |
| Desired vs observed | v4 desired fields and empty v2 observations | No runtime observation fields in card or false installed/liveness claim. |
| Advisory staffing | Existing count/role/profile semantics retained | Actual appointments/admission remain independent. |
| Book/grants/link | Separate key purposes; existing grant/bridge owner contracts, swarma-link unchanged | No new trust mechanism, service, grant serialization or deployment. |
| Preservation/converter | Section4 actual converter prerequisites retained | Missing host is admitted structural delta, not fabricated historical conversion. |

Unresolved **facts/adoption**, not missing field grammar: actual shared host physical writer/custody;
foreign-owner disposition; immutable current profile/project/member/room/legacy source inputs; actual
operator/relationship admission and withdrawal context; real public keys/custody scopes; exact adopted
Ed25519/SLH/grant/bridge module revisions and purpose mapping; finite current-read horizon and actual
refresh route; actual compact zone allocator snapshots; future reader/query implementation/rollout.
No unspecified Blob locator/null union/conflict/compact-registry grammar is deferred here. This unit
does not require those real-world inputs to write/review the schema.

This candidate selects embedded-or-supplied immutable member documents rather than a materialized
member copy plus source copy: one representation avoids conflicting duplicated facts. It narrows
cross-product graphs and current key purpose to what is actually grounded. These are explicit minimal
choices for whole-design review, not changes to accepted current v4 or a claim of bilateral acceptance.

## 9a. Consolidated independent-review corrections

| Finding | Candidate02 complete correction | Paired controls added/changed |
| --- | --- | --- |
| R1/P2 product/root ambiguity | Seat.project is product/id; projected project includes product/id/source pin/location, sorted uniquely by product/id; originating admitted root retained privately. | Two visible products with colliding project ids and '.' keep separate roots; hidden counterpart contributes nothing. |
| R2/P2 non-slug preserved operator | Exact operator_ref on source selection plus independently admitted one-to-one safe publisher mapping; all old Binding.operator bytes unchanged; no path normalization. | Simple fixture mapping; Operator A preserved via operator-a; unadmitted/conflicting mapping refuses. |
| R3/P2 revision scope | Enumerated three newly allocated revision fields only; LegacySource/manifest/caller-v1/view pins explicitly retain their old contracts and exact fixture spellings. | Existing fixture-v3-001/fixture-compat-id-001 valid; new source branch/latest invalid. |
| R4/P2 absent historical label | Closed snapshot interpretation/knowledge/evaluation/refresh fields and separate key/identity qualification tags; intact withdrawn historical source remains explanation only. | Fresh last-received F1, historical F1 and known withdrawn historical snapshot have distinct stated outputs without hidden-source metadata. |
| R5/P3 expiry confounding | Fresh admitted contexts at exclusive expiry boundary and just before; separate stale control inside validity interval. | Expiry cannot pass merely by reporting stale refresh; stale context cannot masquerade as an expired key. |

No other schema feature, answered trust/naming direction or live operation is introduced. Candidate01,
accepted rev04 and capability response remain byte-exact historical inputs; this correction is one full
successor for renewed host comparison and fresh independent whole-design review, not acceptance.

## 10. Paired schema examples — part of this whole candidate

All names, scope, station, models, profiles, time bounds, pins and admission premises below belong
only to fictional Aurora under example.invalid. No real person gets a fabricated pin. Repeated-a
profile source is explicitly a synthetic lexical premise, not an installed source. F0 is a complete
schema example with embedded source and every key unavailable. F1 and F2 are exact RFC6902-style
**data descriptions**, not executed patches: apply their listed replacements to F0 to define their
complete examples; embedded text and all transitive hashes below are computed over exact example
bytes. Decoded duplicates are explanatory displays of those same bytes, never extra canonical sources.

F1 uses the already published inert public P-256 test vector; no key is generated, private material
read, signature issued or real binding enrolled. The declared test/signer/1 address is the source
fixture's convention, not a live vault item. The supplied public file is a virtual example payload,
not a request to install it. Fictional receiving context below is a test premise, **not a new machine
configuration/admission protocol**. Its fixed3600s value is fixture-specific, not a chosen production
horizon. F0 structural validity is conditional on those stated fictional admissions/reservations.
Legacy control references existing immutable fixtures rather than fabricating real historical cards.

Every case gives a nearby positive control and the intended refusal or invariant. Semantic variants
explicitly named in prose require consistent hashes when their premise is a correctly repinned bad
input; digest-mismatch controls intentionally keep the old hash. Sequence2 revocation/withdrawal
controls also provide matching admitted context. An unrelated parse failure does not satisfy their
intended verdict. These are schema/contract review cases, **not executed v5 tests**. No v5 verifier,
source composer, caller/query, deployment or no-effect instrument exists as a result of this unit.

```json
{
  "F0": {
    "schema": "product-card/v5",
    "product": {
      "id": "aurora",
      "display_name": "Aurora example",
      "description": "Entirely fictional contract fixture",
      "privacy": "private",
      "keeper": "keeper-seat",
      "default_binding": "fixture",
      "host_project": "aurora-host",
      "topology": {
        "connection": "fixture",
        "space": "!fixtureSpace01:example.invalid",
        "lobby": "#aurora-lobby:example.invalid",
        "escalations": "#aurora-escalations:example.invalid"
      },
      "identity_key_registry": {
        "state": "unavailable",
        "reason": "not-admitted"
      },
      "name_registry": {
        "state": "unavailable",
        "reason": "not-admitted"
      }
    },
    "external_members": [
      {
        "product": "constellation",
        "member": "external-seat"
      }
    ],
    "connections": {
      "fixture": {
        "homeserver": "https://matrix.example.invalid",
        "server_name": "example.invalid"
      }
    },
    "bindings": {
      "fixture": {
        "operator": "fixture",
        "host": "station",
        "connection": "fixture",
        "identity_domain": "example.invalid"
      }
    },
    "profiles_root": "../profiles",
    "profiles": {
      "control": {
        "path": "control",
        "requirement": {
          "context": "fixture-context",
          "compatible": ">=0.1.0 <0.2.0"
        },
        "selected": {
          "version": "0.1.0",
          "source_rev": "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa",
          "lock_sha256": "213f06f441a513aad9ea5b18334b68328207df8dfb5b91e2882b920f469f0ebd"
        }
      }
    },
    "projects": [
      {
        "id": "aurora-host",
        "description": "Fictional aurora-host",
        "repo": "local",
        "desired_state": "active",
        "orchestrator": "keeper-seat",
        "task_system": {
          "kind": "tasks-md",
          "path": "tasks.md"
        },
        "channels": {
          "mode": "shared",
          "team_room": "#aurora-team:example.invalid"
        },
        "location": {
          "kind": "local",
          "path": "."
        },
        "orchestrator_mode": "keeper",
        "orchestrator_ref": "fixture-host-management"
      },
      {
        "id": "beacon",
        "description": "Fictional beacon",
        "repo": "local",
        "desired_state": "active",
        "orchestrator": "beacon-seat",
        "task_system": {
          "kind": "tasks-md",
          "path": "tasks.md"
        },
        "channels": {
          "mode": "shared",
          "team_room": "#aurora-team:example.invalid"
        },
        "location": {
          "kind": "local",
          "path": "../beacon"
        }
      }
    ],
    "member_sources": [
      {
        "id": "fixture-members",
        "operator": "fixture",
        "operator_ref": "fixture",
        "revision": "sha256:c4eb844025d5a45a64f86db67bb6af5e2999e00f79a242b40d8bb9b082e28032",
        "document": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-member-source/v1\",\"product\":\"aurora\",\"operator\":\"fixture\",\"sequence\":1,\"state\":\"active\",\"members\":[{\"id\":\"keeper-seat\",\"role\":\"keeper\",\"parent\":{\"product\":\"constellation\",\"member\":\"external-seat\"},\"project\":\"aurora-host\",\"scope\":\"product\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"capella\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"beacon-seat\",\"role\":\"orchestrator\",\"parent\":\"keeper-seat\",\"project\":\"beacon\",\"scope\":\"project\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"rigel\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"worker-seat\",\"role\":\"developer\",\"parent\":\"beacon-seat\",\"project\":\"beacon\",\"scope\":\"member\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"vega\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"result_route\":\"parent-native\"}]}",
          "sha256": "c4eb844025d5a45a64f86db67bb6af5e2999e00f79a242b40d8bb9b082e28032"
        }
      }
    ]
  },
  "F0_member_document_decoded": {
    "schema": "pulse-member-source/v1",
    "product": "aurora",
    "operator": "fixture",
    "sequence": 1,
    "state": "active",
    "members": [
      {
        "id": "keeper-seat",
        "role": "keeper",
        "parent": {
          "product": "constellation",
          "member": "external-seat"
        },
        "project": "aurora-host",
        "scope": "product",
        "binding": "fixture",
        "identity": {
          "scheme": "domain-star-v1",
          "star": "capella"
        },
        "profile": "control",
        "lifecycle": "persistent",
        "desired_state": "active",
        "context_mode": "continue",
        "runtime": {
          "kind": "codex_cli",
          "model": "fixture-model",
          "effort": "high"
        },
        "identity_key": {
          "state": "unavailable",
          "reason": "not-admitted"
        },
        "a2a": {
          "connection": "fixture",
          "parent_route": "#aurora-team:example.invalid",
          "rooms": [
            "#aurora-team:example.invalid"
          ],
          "subscriptions": {
            "required": [
              {
                "rooms": [
                  "#aurora-team:example.invalid"
                ],
                "kinds": [
                  "system",
                  "owner-needed",
                  "decision"
                ]
              }
            ],
            "self": []
          }
        }
      },
      {
        "id": "beacon-seat",
        "role": "orchestrator",
        "parent": "keeper-seat",
        "project": "beacon",
        "scope": "project",
        "binding": "fixture",
        "identity": {
          "scheme": "domain-star-v1",
          "star": "rigel"
        },
        "profile": "control",
        "lifecycle": "persistent",
        "desired_state": "active",
        "context_mode": "continue",
        "runtime": {
          "kind": "codex_cli",
          "model": "fixture-model",
          "effort": "high"
        },
        "identity_key": {
          "state": "unavailable",
          "reason": "not-admitted"
        },
        "a2a": {
          "connection": "fixture",
          "parent_route": "#aurora-team:example.invalid",
          "rooms": [
            "#aurora-team:example.invalid"
          ],
          "subscriptions": {
            "required": [
              {
                "rooms": [
                  "#aurora-team:example.invalid"
                ],
                "kinds": [
                  "system",
                  "owner-needed",
                  "decision"
                ]
              }
            ],
            "self": []
          }
        }
      },
      {
        "id": "worker-seat",
        "role": "developer",
        "parent": "beacon-seat",
        "project": "beacon",
        "scope": "member",
        "binding": "fixture",
        "identity": {
          "scheme": "domain-star-v1",
          "star": "vega"
        },
        "profile": "control",
        "lifecycle": "persistent",
        "desired_state": "active",
        "context_mode": "continue",
        "runtime": {
          "kind": "codex_cli",
          "model": "fixture-model",
          "effort": "high"
        },
        "identity_key": {
          "state": "unavailable",
          "reason": "not-admitted"
        },
        "result_route": "parent-native"
      }
    ]
  },
  "Fictional_context_not_a_production_input": {
    "fixture_only": true,
    "publisher": "fixture",
    "accepted_members": [
      "aurora/keeper-seat",
      "aurora/beacon-seat",
      "aurora/worker-seat"
    ],
    "accepted_relationships": "exactly the fictional F0 graph",
    "accepted_custody_scope": {
      "id": "fixture-station",
      "operator": "fixture",
      "host": "station",
      "principal": "fictional-principal"
    },
    "domain_star_reservations": [
      {
        "holder": "aurora/keeper-seat",
        "domain": "example.invalid",
        "product": "aurora",
        "primary_role": "keeper",
        "star": "capella"
      },
      {
        "holder": "aurora/beacon-seat",
        "domain": "example.invalid",
        "product": "aurora",
        "primary_role": "orchestrator",
        "star": "rigel"
      },
      {
        "holder": "aurora/worker-seat",
        "domain": "example.invalid",
        "product": "aurora",
        "primary_role": "developer",
        "star": "vega"
      }
    ],
    "evaluation_time": "2026-10-30T12:01:00Z",
    "last_refresh": "2026-10-30T12:00:00Z",
    "max_age_seconds": 3600,
    "sequence_floor": 1,
    "real_admission": false,
    "root_pin_rule": "Compute SHA-256 of the selected complete root serialization before constructing its fictional caller pin; never use this context object as a caller file."
  },
  "F1_selected_key_patch_from_F0": [
    {
      "op": "replace",
      "path": "/product/identity_key_registry",
      "value": {
        "state": "selected",
        "index": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-key-index/v2\",\"product\":\"aurora\",\"operators\":[{\"operator\":\"fixture\",\"revision\":\"sha256:0ae3c5293b148125bf956487dc8fc030fe3fc5e037ff10890b506d456643b696\",\"document\":{\"kind\":\"embedded-json\",\"text\":\"{\\\"schema\\\":\\\"pulse-operator-keys/v2\\\",\\\"product\\\":\\\"aurora\\\",\\\"operator\\\":\\\"fixture\\\",\\\"sequence\\\":1,\\\"keys\\\":[{\\\"member\\\":\\\"aurora/worker-seat\\\",\\\"purpose\\\":\\\"member-public-binding\\\",\\\"profile\\\":\\\"mac-keyvault-p256-spki/v1\\\",\\\"algorithm\\\":\\\"ec-p256\\\",\\\"generation\\\":1,\\\"key_id\\\":\\\"2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s\\\",\\\"custody_scope\\\":\\\"fixture-station\\\",\\\"vault_record\\\":{\\\"kind\\\":\\\"key\\\",\\\"service\\\":\\\"test\\\",\\\"purpose\\\":\\\"signer\\\",\\\"version\\\":1},\\\"public_key\\\":{\\\"format\\\":\\\"p256-spki-der\\\",\\\"blob\\\":{\\\"kind\\\":\\\"host-file\\\",\\\"path\\\":\\\"identity-keys/public/fixture/2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s.spki.der\\\",\\\"sha256\\\":\\\"da75ca58c9d6995e47baba4ccaf9ebb7eb5ea58f35da5b75ddc1bf1230f8d36b\\\"}},\\\"status\\\":\\\"active\\\",\\\"status_at\\\":\\\"2026-10-01T00:00:00Z\\\",\\\"not_before\\\":\\\"2026-10-01T00:00:00Z\\\",\\\"not_after\\\":\\\"2026-11-01T00:00:00Z\\\",\\\"supersedes\\\":null}]}\",\"sha256\":\"0ae3c5293b148125bf956487dc8fc030fe3fc5e037ff10890b506d456643b696\"}}]}",
          "sha256": "db882f53255a398ddcf02c90be0b00669395443e18d8acf09ed770e1113f573d"
        }
      }
    },
    {
      "op": "replace",
      "path": "/member_sources/0",
      "value": {
        "id": "fixture-members",
        "operator": "fixture",
        "operator_ref": "fixture",
        "revision": "sha256:9edc59dd112ed1ad9ddd914d2162ea79967eb36d310ee20f9f87755898c5378d",
        "document": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-member-source/v1\",\"product\":\"aurora\",\"operator\":\"fixture\",\"sequence\":1,\"state\":\"active\",\"members\":[{\"id\":\"keeper-seat\",\"role\":\"keeper\",\"parent\":{\"product\":\"constellation\",\"member\":\"external-seat\"},\"project\":\"aurora-host\",\"scope\":\"product\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"capella\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"beacon-seat\",\"role\":\"orchestrator\",\"parent\":\"keeper-seat\",\"project\":\"beacon\",\"scope\":\"project\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"rigel\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"worker-seat\",\"role\":\"developer\",\"parent\":\"beacon-seat\",\"project\":\"beacon\",\"scope\":\"member\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"vega\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"selected\",\"operator\":\"fixture\",\"generation\":1,\"key_id\":\"2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s\"},\"result_route\":\"parent-native\"}]}",
          "sha256": "9edc59dd112ed1ad9ddd914d2162ea79967eb36d310ee20f9f87755898c5378d"
        }
      }
    }
  ],
  "F1_operator_document_decoded": {
    "schema": "pulse-operator-keys/v2",
    "product": "aurora",
    "operator": "fixture",
    "sequence": 1,
    "keys": [
      {
        "member": "aurora/worker-seat",
        "purpose": "member-public-binding",
        "profile": "mac-keyvault-p256-spki/v1",
        "algorithm": "ec-p256",
        "generation": 1,
        "key_id": "2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s",
        "custody_scope": "fixture-station",
        "vault_record": {
          "kind": "key",
          "service": "test",
          "purpose": "signer",
          "version": 1
        },
        "public_key": {
          "format": "p256-spki-der",
          "blob": {
            "kind": "host-file",
            "path": "identity-keys/public/fixture/2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s.spki.der",
            "sha256": "da75ca58c9d6995e47baba4ccaf9ebb7eb5ea58f35da5b75ddc1bf1230f8d36b"
          }
        },
        "status": "active",
        "status_at": "2026-10-01T00:00:00Z",
        "not_before": "2026-10-01T00:00:00Z",
        "not_after": "2026-11-01T00:00:00Z",
        "supersedes": null
      }
    ]
  },
  "F1_index_decoded": {
    "schema": "pulse-key-index/v2",
    "product": "aurora",
    "operators": [
      {
        "operator": "fixture",
        "revision": "sha256:0ae3c5293b148125bf956487dc8fc030fe3fc5e037ff10890b506d456643b696",
        "document": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-operator-keys/v2\",\"product\":\"aurora\",\"operator\":\"fixture\",\"sequence\":1,\"keys\":[{\"member\":\"aurora/worker-seat\",\"purpose\":\"member-public-binding\",\"profile\":\"mac-keyvault-p256-spki/v1\",\"algorithm\":\"ec-p256\",\"generation\":1,\"key_id\":\"2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s\",\"custody_scope\":\"fixture-station\",\"vault_record\":{\"kind\":\"key\",\"service\":\"test\",\"purpose\":\"signer\",\"version\":1},\"public_key\":{\"format\":\"p256-spki-der\",\"blob\":{\"kind\":\"host-file\",\"path\":\"identity-keys/public/fixture/2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s.spki.der\",\"sha256\":\"da75ca58c9d6995e47baba4ccaf9ebb7eb5ea58f35da5b75ddc1bf1230f8d36b\"}},\"status\":\"active\",\"status_at\":\"2026-10-01T00:00:00Z\",\"not_before\":\"2026-10-01T00:00:00Z\",\"not_after\":\"2026-11-01T00:00:00Z\",\"supersedes\":null}]}",
          "sha256": "0ae3c5293b148125bf956487dc8fc030fe3fc5e037ff10890b506d456643b696"
        }
      }
    ]
  },
  "F1_public_file_fixture": {
    "path": "identity-keys/public/fixture/2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s.spki.der",
    "encoding": "base64-of-public-DER",
    "bytes": 91,
    "sha256": "da75ca58c9d6995e47baba4ccaf9ebb7eb5ea58f35da5b75ddc1bf1230f8d36b",
    "key_id": "2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s",
    "data": "MFkwEwYHKoZIzj0CAQYIKoZIzj0DAQcDQgAEzy1HdI63vAcAf4cUlYvWpS6iaeaI6ROZ8mBfKzQxrvlI9Q72+ezK4lkUbdhWk/LOLq9ywBPyt9SQyXupx+dllA==",
    "source": "existing public docs/fixtures/identity-keys/fixture-key.json; not enrolled"
  },
  "F2_compact_patch_from_F0": [
    {
      "op": "replace",
      "path": "/product/name_registry",
      "value": {
        "state": "selected",
        "registry": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-name-registry/v1\",\"projects\":[{\"zone\":\"example.invalid\",\"project\":\"beacon\",\"product\":\"aurora\",\"state\":\"active\"}],\"stars\":[{\"zone\":\"example.invalid\",\"product\":\"aurora\",\"primary_role\":\"developer\",\"star\":\"vega\",\"holder\":\"aurora/worker-seat\",\"state\":\"active\"}],\"accounts\":[{\"mxid\":\"@beacon.dev-vega:example.invalid\",\"holder\":\"aurora/worker-seat\",\"state\":\"active\"}]}",
          "sha256": "a76c3d44205edc2735f39874a79142ac7e25d3f9a516007e883713eb7a76c858"
        }
      }
    },
    {
      "op": "replace",
      "path": "/member_sources/0",
      "value": {
        "id": "fixture-members",
        "operator": "fixture",
        "operator_ref": "fixture",
        "revision": "sha256:c4ae41e0a097d5e6a810926f986e7c415507d046a7e307b3ec23cf8a176c4906",
        "document": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-member-source/v1\",\"product\":\"aurora\",\"operator\":\"fixture\",\"sequence\":1,\"state\":\"active\",\"members\":[{\"id\":\"keeper-seat\",\"role\":\"keeper\",\"parent\":{\"product\":\"constellation\",\"member\":\"external-seat\"},\"project\":\"aurora-host\",\"scope\":\"product\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"capella\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"beacon-seat\",\"role\":\"orchestrator\",\"parent\":\"keeper-seat\",\"project\":\"beacon\",\"scope\":\"project\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"rigel\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"worker-seat\",\"role\":\"developer\",\"parent\":\"beacon-seat\",\"project\":\"beacon\",\"scope\":\"member\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"project-star-v1\",\"star\":\"vega\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"result_route\":\"parent-native\"}]}",
          "sha256": "c4ae41e0a097d5e6a810926f986e7c415507d046a7e307b3ec23cf8a176c4906"
        }
      }
    }
  ],
  "F2_name_registry_decoded": {
    "schema": "pulse-name-registry/v1",
    "projects": [
      {
        "zone": "example.invalid",
        "project": "beacon",
        "product": "aurora",
        "state": "active"
      }
    ],
    "stars": [
      {
        "zone": "example.invalid",
        "product": "aurora",
        "primary_role": "developer",
        "star": "vega",
        "holder": "aurora/worker-seat",
        "state": "active"
      }
    ],
    "accounts": [
      {
        "mxid": "@beacon.dev-vega:example.invalid",
        "holder": "aurora/worker-seat",
        "state": "active"
      }
    ]
  },
  "F3_colliding_project_roots_expected_projection": [
    {
      "product": "aurora",
      "id": "aurora-host",
      "source": {
        "revision": "sha256:03e1d372f3d0164d578ed5bfb0fb0cd2a526f03f2759cf1d9325ceac73aaa2f3",
        "sha256": "03e1d372f3d0164d578ed5bfb0fb0cd2a526f03f2759cf1d9325ceac73aaa2f3"
      },
      "location": {
        "kind": "local",
        "path": "."
      }
    },
    {
      "product": "borealis",
      "id": "aurora-host",
      "source": {
        "revision": "sha256:c75d022f5c02f97ade12381fc6fa715e7ff8a9d1192a94f47108ddaa127591cb",
        "sha256": "c75d022f5c02f97ade12381fc6fa715e7ff8a9d1192a94f47108ddaa127591cb"
      },
      "location": {
        "kind": "local",
        "path": "."
      }
    }
  ],
  "F3_second_root_from_F0_patch": [
    {
      "op": "replace",
      "path": "/product/id",
      "value": "borealis"
    },
    {
      "op": "replace",
      "path": "/product/display_name",
      "value": "Borealis example"
    },
    {
      "op": "replace",
      "path": "/member_sources/0",
      "value": {
        "id": "fixture-members",
        "operator": "fixture",
        "operator_ref": "fixture",
        "revision": "sha256:30c8d2e590f83425e5512f9fd3249e4f168a87b06c98ffae50ba68c1a8bb54af",
        "document": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-member-source/v1\",\"product\":\"borealis\",\"operator\":\"fixture\",\"sequence\":1,\"state\":\"active\",\"members\":[{\"id\":\"keeper-seat\",\"role\":\"keeper\",\"parent\":{\"product\":\"constellation\",\"member\":\"external-seat\"},\"project\":\"aurora-host\",\"scope\":\"product\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"capella\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"beacon-seat\",\"role\":\"orchestrator\",\"parent\":\"keeper-seat\",\"project\":\"beacon\",\"scope\":\"project\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"rigel\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"worker-seat\",\"role\":\"developer\",\"parent\":\"beacon-seat\",\"project\":\"beacon\",\"scope\":\"member\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"vega\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"result_route\":\"parent-native\"}]}",
          "sha256": "30c8d2e590f83425e5512f9fd3249e4f168a87b06c98ffae50ba68c1a8bb54af"
        }
      }
    }
  ],
  "F4_non_slug_operator_root_from_F0_patch": [
    {
      "op": "replace",
      "path": "/bindings/fixture/operator",
      "value": "Operator A"
    },
    {
      "op": "replace",
      "path": "/member_sources/0",
      "value": {
        "id": "fixture-members",
        "operator": "operator-a",
        "operator_ref": "Operator A",
        "revision": "sha256:b835eb890492071e05d5a3d3ddec05b979b147fb6357dc7de1caf09d5b2b1a95",
        "document": {
          "kind": "embedded-json",
          "text": "{\"schema\":\"pulse-member-source/v1\",\"product\":\"aurora\",\"operator\":\"operator-a\",\"sequence\":1,\"state\":\"active\",\"members\":[{\"id\":\"keeper-seat\",\"role\":\"keeper\",\"parent\":{\"product\":\"constellation\",\"member\":\"external-seat\"},\"project\":\"aurora-host\",\"scope\":\"product\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"capella\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"beacon-seat\",\"role\":\"orchestrator\",\"parent\":\"keeper-seat\",\"project\":\"beacon\",\"scope\":\"project\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"rigel\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"worker-seat\",\"role\":\"developer\",\"parent\":\"beacon-seat\",\"project\":\"beacon\",\"scope\":\"member\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"vega\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"result_route\":\"parent-native\"}]}",
          "sha256": "b835eb890492071e05d5a3d3ddec05b979b147fb6357dc7de1caf09d5b2b1a95"
        }
      }
    }
  ],
  "F4_independently_admitted_mapping": {
    "namespace": "operator-a",
    "operator_ref": "Operator A",
    "real_admission": false
  },
  "R3_legacy_pin_controls": [
    {
      "fixture_file": "source-v3.json",
      "legacy_revision": "fixture-v3-001",
      "sha256": "70ec21346a86efda80dfcf0433b0405acf41ab25751b00b1fdcad25ee504fc11",
      "required": "preserve exact LegacySource revision, no new prefix"
    },
    {
      "fixture_file": "compat-id-source-v3.json",
      "legacy_revision": "fixture-compat-id-001",
      "sha256": "e113d68237022c9635d5c2b05942534d74f5d8f70fb2b8cb2f45f17af3e299d7",
      "required": "preserve exact LegacySource revision, no new prefix"
    }
  ],
  "R4_fresh_snapshot_output": {
    "interpretation": "last-received",
    "knowledge": "received-state-only",
    "evaluated_at": "2026-10-30T12:01:00Z",
    "refresh": {
      "state": "admitted",
      "at": "2026-10-30T12:00:00Z",
      "max_age_seconds": 3600
    }
  },
  "R4_fresh_key_output": {
    "operator": "fixture",
    "generation": 1,
    "key_id": "2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s",
    "qualification": "qualified-at-evaluation"
  },
  "R4_historical_snapshot_output": {
    "interpretation": "historical",
    "knowledge": "received-state-only",
    "evaluated_at": "2026-10-30T12:01:00Z",
    "refresh": {
      "state": "admitted",
      "at": "2026-10-30T12:00:00Z",
      "max_age_seconds": 3600
    }
  },
  "R4_historical_key_output": {
    "operator": "fixture",
    "generation": 1,
    "key_id": "2nXKWMnWmV5HurpMyvnrt-tepY812lt13cG_EjD402s",
    "qualification": "historical-reference"
  },
  "R4_withdrawn_history_premise": {
    "old_source": {
      "id": "fixture-members",
      "operator": "fixture",
      "operator_ref": "fixture",
      "revision": "sha256:c4eb844025d5a45a64f86db67bb6af5e2999e00f79a242b40d8bb9b082e28032",
      "document": {
        "kind": "embedded-json",
        "text": "{\"schema\":\"pulse-member-source/v1\",\"product\":\"aurora\",\"operator\":\"fixture\",\"sequence\":1,\"state\":\"active\",\"members\":[{\"id\":\"keeper-seat\",\"role\":\"keeper\",\"parent\":{\"product\":\"constellation\",\"member\":\"external-seat\"},\"project\":\"aurora-host\",\"scope\":\"product\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"capella\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"beacon-seat\",\"role\":\"orchestrator\",\"parent\":\"keeper-seat\",\"project\":\"beacon\",\"scope\":\"project\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"rigel\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"a2a\":{\"connection\":\"fixture\",\"parent_route\":\"#aurora-team:example.invalid\",\"rooms\":[\"#aurora-team:example.invalid\"],\"subscriptions\":{\"required\":[{\"rooms\":[\"#aurora-team:example.invalid\"],\"kinds\":[\"system\",\"owner-needed\",\"decision\"]}],\"self\":[]}}},{\"id\":\"worker-seat\",\"role\":\"developer\",\"parent\":\"beacon-seat\",\"project\":\"beacon\",\"scope\":\"member\",\"binding\":\"fixture\",\"identity\":{\"scheme\":\"domain-star-v1\",\"star\":\"vega\"},\"profile\":\"control\",\"lifecycle\":\"persistent\",\"desired_state\":\"active\",\"context_mode\":\"continue\",\"runtime\":{\"kind\":\"codex_cli\",\"model\":\"fixture-model\",\"effort\":\"high\"},\"identity_key\":{\"state\":\"unavailable\",\"reason\":\"not-admitted\"},\"result_route\":\"parent-native\"}]}",
        "sha256": "c4eb844025d5a45a64f86db67bb6af5e2999e00f79a242b40d8bb9b082e28032"
      }
    },
    "known_withdrawal_sequence": 2,
    "known_withdrawal_at": "2026-10-30T12:00:30Z",
    "mode": "historical",
    "expected": "historical-reference only; current use refused"
  },
  "R5_expiry_contexts": {
    "common_refresh": {
      "state": "admitted",
      "at": "2026-10-31T23:59:30Z",
      "max_age_seconds": 3600
    },
    "positive_evaluated_at": "2026-10-31T23:59:59Z",
    "negative_evaluated_at": "2026-11-01T00:00:00Z",
    "not_after": "2026-11-01T00:00:00Z",
    "expected_negative": "expiry, not stale refresh"
  },
  "R5_stale_contexts": {
    "common_refresh": {
      "state": "admitted",
      "at": "2026-10-30T12:00:00Z",
      "max_age_seconds": 3600
    },
    "positive_evaluated_at": "2026-10-30T12:59:59Z",
    "negative_evaluated_at": "2026-10-30T13:00:01Z",
    "inside_validity": true,
    "expected_negative": "freshness, not expiry"
  },
  "paired_cases": [
    {
      "id": "closed-version",
      "positive_control": "F0 exact closed shape",
      "counterexample": "Add root members or product.unknown",
      "required_verdict": "shape refusal",
      "invariant": "No downgrade, stripping or partial file"
    },
    {
      "id": "source-bytes",
      "positive_control": "F0 embedded text and its computed digest",
      "counterexample": "Change one decoded text byte without repinning",
      "required_verdict": "digest refusal",
      "invariant": "No partial member union"
    },
    {
      "id": "source-admission",
      "positive_control": "F0 fixture source admitted in fictional context",
      "counterexample": "Identical hash but unadmitted publisher/member scope",
      "required_verdict": "admission refusal",
      "invariant": "Digest never bootstraps authority"
    },
    {
      "id": "two-operators",
      "positive_control": "Split F0 records into fixture and second fictional operator documents; explicitly update their root bindings/admission",
      "counterexample": "Two sources publish worker-seat, even with equal records",
      "required_verdict": "duplicate member refusal",
      "invariant": "No source-order winner"
    },
    {
      "id": "foreign-parent",
      "positive_control": "F0 developer parent beacon-seat",
      "counterexample": "Set developer parent to an external object",
      "required_verdict": "reporting refusal",
      "invariant": "No general foreign graph inferred from a union"
    },
    {
      "id": "root-path",
      "positive_control": "F0 host . and beacon ../beacon under admitted common parent",
      "counterexample": "Admit only host directory, or sibling symlink escapes root",
      "required_verdict": "layout refusal",
      "invariant": "No root widening or checkout creation"
    },
    {
      "id": "task-base",
      "positive_control": "F0 beacon task path tasks.md resolves under beacon",
      "counterexample": "Interpret path relative to host",
      "required_verdict": "wrong-target refusal during preservation/layout",
      "invariant": "No fake task file created"
    },
    {
      "id": "withdrawal",
      "positive_control": "Active sequence1 F0 source with no known supersession",
      "counterexample": "Receiver knows exact selected source was withdrawn at sequence2",
      "required_verdict": "current source refusal",
      "invariant": "Old host cannot restore withdrawn facts"
    },
    {
      "id": "sequence",
      "positive_control": "Same admitted source sequence and exact bytes",
      "counterexample": "Same sequence but different admitted bytes, or lower than floor",
      "required_verdict": "equivocation or rollback refusal",
      "invariant": "Independent publisher sequences never globally compared"
    },
    {
      "id": "unavailable-key",
      "positive_control": "F0 every key unavailable",
      "counterexample": "Claim key-qualified deployment from F0",
      "required_verdict": "qualification unavailable",
      "invariant": "Structural eligibility is not key validity"
    },
    {
      "id": "key-binding",
      "positive_control": "F1 exact fixture member/operator/generation/fingerprint",
      "counterexample": "Select generation2 or another member while operator entry stays unchanged",
      "required_verdict": "key mismatch refusal",
      "invariant": "No newest/nearest fallback"
    },
    {
      "id": "public-bytes",
      "positive_control": "F1 exact inert91-byte public DER",
      "counterexample": "Append a byte, replace P-256 with P-384, or hash PEM",
      "required_verdict": "public profile/digest refusal",
      "invariant": "No algorithm substitution"
    },
    {
      "id": "purpose",
      "positive_control": "F1 member-public-binding / ec-p256",
      "counterexample": "Relabel F1 as a message, grant or SLH identity key",
      "required_verdict": "unsupported purpose/profile refusal",
      "invariant": "No P-256 substitute for unknown module contract"
    },
    {
      "id": "namespace",
      "positive_control": "F1 public Blob exact fixture namespace",
      "counterexample": "Point it into a different operator namespace with same correct bytes",
      "required_verdict": "namespace refusal",
      "invariant": "No implicit foreign ownership"
    },
    {
      "id": "revocation",
      "positive_control": "F1 active at explicit fixture time and fresh accepted context",
      "counterexample": "Accepted operator doc marks key revoked, including known later revocation over old pin",
      "required_verdict": "current key refusal",
      "invariant": "Retained private key or historical bytes cannot restore current binding"
    },
    {
      "id": "expiry",
      "positive_control": "F1 at2026-10-31T23:59:59Z with fresh independently admitted refresh2026-10-31T23:59:30Z and bound3600s",
      "counterexample": "Evaluate the same F1 at2026-11-01T00:00:00Z with that same fresh context",
      "required_verdict": "current qualification fails exclusive not_after boundary, not freshness",
      "invariant": "No stale-context refusal substitutes for expiry"
    },
    {
      "id": "custody",
      "positive_control": "F1 scope mapped to fixture/station/fictional-principal",
      "counterexample": "Reuse same private generation under a second host/principal without admitted successor",
      "required_verdict": "custody refusal",
      "invariant": "No key export or automatic transfer"
    },
    {
      "id": "source-file",
      "positive_control": "F1 supplied public file exact path/hash",
      "counterexample": "File absent versus file present with wrong digest",
      "required_verdict": "absent: key qualification unavailable; wrong digest: whole-input integrity refusal",
      "invariant": "Missing is distinct from corrupt; no network fetch"
    },
    {
      "id": "legacy-preserve",
      "positive_control": "Existing aurora source-v3 and pilot-v4 exact legacy source_ref fixtures at pinned source HEAD",
      "counterexample": "Relabel stable product id but retain old qualified source member",
      "required_verdict": "legacy source-key refusal",
      "invariant": "No fabricated continuity/source rewrite"
    },
    {
      "id": "compact",
      "positive_control": "F2 exact admitted fictitious project/star/account tables",
      "counterexample": "Add second product holder for same zone/project or reuse retired account",
      "required_verdict": "reservation refusal",
      "invariant": "No allocation or hidden fallback"
    },
    {
      "id": "naming-unavailable",
      "positive_control": "F0 old domain-star tuple with existing reservations and no new registry",
      "counterexample": "Use F2 compact identity while registry is unavailable",
      "required_verdict": "compact resolution unavailable; cannot claim resolved identity",
      "invariant": "Old scheme not retroactively made dependent on new registry"
    },
    {
      "id": "caller",
      "positive_control": "Exact separately fictional pulse-caller/v1 signature/binding/pin plus pinned policy",
      "counterexample": "Add extra caller key or unpinned policy/snapshot",
      "required_verdict": "whole-query refusal",
      "invariant": "No extra authority from index/member sources"
    },
    {
      "id": "hidden-edge",
      "positive_control": "Self-only view with visible self; omit hidden parent, scope audience-scoped",
      "counterexample": "Add hidden descendants/ancestors and compare semantic result",
      "required_verdict": "same disclosed fields/counts/order; no boundary marker",
      "invariant": "No hidden relationship existence or locator disclosure"
    },
    {
      "id": "visible-chain",
      "positive_control": "Visible three-seat F0 graph",
      "counterexample": "Hide middle seat while keeping endpoints allowlisted",
      "required_verdict": "Do not traverse through hidden middle",
      "invariant": "No indirect hidden-edge proof; never claim complete organization"
    },
    {
      "id": "optional-source-integrity",
      "positive_control": "F1/F2 selected optional bytes valid, versus omitted file",
      "counterexample": "Supply wrong optional key/name digest instead of omission",
      "required_verdict": "whole-input integrity refusal",
      "invariant": "No partial response concealing corrupt selected input"
    },
    {
      "id": "v4-compatibility",
      "positive_control": "Unmodified current v4 positive fixtures",
      "counterexample": "Feed F0 or new key/source field to shipped v4 reader",
      "required_verdict": "unsupported schema/unknown field refusal",
      "invariant": "Do not report hypothetical v5 pass as executed"
    },
    {
      "id": "preserved-host",
      "positive_control": "Valid source already contains chosen host and actual relative target",
      "counterexample": "Attempt existing converter with host absent from source",
      "required_verdict": "conversion_host_project refusal",
      "invariant": "Do not repin a fabricated historical source"
    },
    {
      "id": "no-effects",
      "positive_control": "Any schema-only positive or negative above",
      "counterexample": "Attempt file publication, registration, key/vault/sign/network operation",
      "required_verdict": "outside this unit; not authorized by a fixture",
      "invariant": "No-effect property needs executable instrumentation in later implementation, not this draft"
    },
    {
      "id": "project-qualified-root",
      "positive_control": "Two explicitly pinned/visible aurora and borealis host projects have same aurora-host id and location dot",
      "counterexample": "Merge by id, associate either seat with the other root, or expose hidden second project",
      "required_verdict": "Keep two product/id/source/location entries; resolve each against its own admitted root; hidden entry absent",
      "invariant": "No absolute path disclosure or extra-product prohibition"
    },
    {
      "id": "operator-reference-compat",
      "positive_control": "F0 fixture->fixture, and F4 admitted operator-a->Operator A with exact preserved Binding.operator",
      "counterexample": "Unknown mapping, normalization, or two namespaces claiming Operator A",
      "required_verdict": "Admitted exact mapping works; conflicting/unadmitted mapping refuses",
      "invariant": "Preserve operator reference bytes and safe path namespace"
    },
    {
      "id": "revision-scope",
      "positive_control": "Existing fixture-v3-001 and fixture-compat-id-001 LegacySource controls with exact manifest bytes",
      "counterexample": "New MemberSourceSelection.revision is fixture-v3-001, main or latest",
      "required_verdict": "Legacy accepted grammar retained; new source strict grammar refuses",
      "invariant": "No historical repinning or caller-v1 grammar change"
    },
    {
      "id": "snapshot-interpretation",
      "positive_control": "F1 last-received fresh at explicit evaluation emits received-state-only and qualified-at-evaluation",
      "counterexample": "Render historical F1 with same tags or without interpretation/refresh",
      "required_verdict": "Historical mode emits historical interpretation and historical-reference; unknown refresh cannot qualify current name/key",
      "invariant": "No unseen-current validity or hidden source metadata"
    },
    {
      "id": "withdrawn-history",
      "positive_control": "Historical mode with intact earlier admitted member source plus known later withdrawal",
      "counterexample": "Reuse exact old source for current last-received qualification",
      "required_verdict": "Historical source explanation permitted; current qualification refuses",
      "invariant": "Historical label does not revive authority"
    },
    {
      "id": "stale-refresh",
      "positive_control": "F1 evaluated2026-10-30T12:59:59Z with admitted refresh12:00:00Z and3600s bound",
      "counterexample": "Evaluate same F1 at13:00:01Z, still inside key validity",
      "required_verdict": "Optional current qualification unavailable for freshness; no expiry claim",
      "invariant": "Independent stale control; same key bytes and validity interval"
    }
  ]
}

```

## 11. Evidence and next gate

Candidate01 remains68156B/SHA256 b8221de37eb1ea4c5dc5a0ac79e2dc876ab4213e9dfa02d0f4d3702d6e33e289.
Its full independent CHANGES verdict is25087B/SHA256
0c71f9f12e15e32c2c2864ded11556e38223eafe50f006b30363da5177b35761. Candidate02 incorporates
R1–R5 together, with34 paired descriptions. F3/F4 and R3/R4/R5 data below are review examples,
not an implemented view, admission configuration or executed time/compatibility verdict.


Basis: landed Pulse b226d861a91de7cd767d64ba8f7b23e4fa9bd464; accepted conceptual rev04
SHA256 cf992e05601c26f4b57b93b667693bcc03ef4d17c9268aca0144f3cc446210bf; accepted capability
response SHA256 7d8ac2a149983651d07d40da8a3ff5c48622c4711dcefd26e4648509dab47729.
Current schema.go/validate.go/layout.go and format-v4 define preserved contracts; specification v1
section6 defines caller-v1; identity-names-v2 defines exact compact mapping/reservations; host/key
proposal sections4–6 define public custody/fingerprint/rotation constraints. Its v1 proposed fields
are deliberately completed/replaced here with v2 subordinate schemas and a normalized key selector.
Book grounding is rev04's targeted source map, with advisory-book status preserved.

Owning P-256 source read for this candidate: mac-infra e96dc9950bc360e75c8c31b71b131aca4508e0de,
internal/keyvault/signerclient/record.go SHA256 3762a58ad87f1108cf4f04bbec89bdc7edeea51cd0546a4e3b314072b2cb8467;
result.go SHA256 5c0aeb8bb51dafa9104bebbf930ac9b3cc221a743cf29ec7404534235b6c4311.
These source bytes establish public address/fingerprint/parser interfaces, not current installed
host qualification. No foreign native homes, credential stores or live keys were inspected.

Next gate is host-custodian comparison and **fresh independent whole-candidate design review** of
this one immutable artifact, including examples/mapping. Preparation self-check is not that verdict.
No review acceptance, bilateral adoption, schema implementation or publication is claimed. Record
only material review corrections as a successor full candidate; preserve this reviewed candidate's
bytes. No fragment-by-fragment approval sequence and no source work begins merely because this
candidate has been delivered.
