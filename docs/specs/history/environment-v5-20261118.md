# V5 declared environment docking contract — successor 02

2026-11-18. Immutable successor to proposal01 SHA256061118363af0eeb0978ae4a2c114bf2f5956ba7ec5a5bc3845f6ac36795da4a3, incorporating all C1–C5 from full architect verdict SHA25685bb15d362db040d55b49d8e5a51de5899587ac37f7b83be0249fe26ed5e3ac6 and accepted owning-manager direction. Prior proposal, verdict and inputs remain unchanged. Complete proposed contract for exact-digest bilateral agreement and manager delta review; not shipped support, a revised implementation brief, migration or launch permission. Continuation of the accepted direction after governance reader landing. Checked remote/default: d52023335aa9b6993edfad16b2c08327449c0c99, PR25 merged; five most recent PRs contain no successor. Current governance reader landing and independent acceptance remain complete and unchanged.

## Goal and four deltas

Preserve a legacy card's declared environment while adding strict v5 governance. Keep the canonical v3 source usable through candidate reader/preservation/consumer-input qualification, then perform the reviewed canonical swap with rollback; actual first-real-use launch/readback is a separate post-swap acceptance gate. The source/card custodian supplies actual card and root premises; this proposal reads no new canonical card, private home, key store or credential.

1. **Source:** allow the existing closed pulse-member-environment/v1 declaration on v5 conversational agents, with whole-document validation; retain the human and service execution boundaries. V3/v4 validation and converter contracts stay unchanged.
2. **Authoring:** explicitly reviewed v3-to-v5 authoring may preserve this supported extension directly, with source pins, host/external/path premises and complete declaration accounting. No new automatic converter or weakening of the existing v3-to-v4 converter.
3. **Reader:** explicit --view environment additionally accepts strict v5 self mode and one optional exact --member target selector under the direct-manager/explicit-self predicate. It emits the complete distinct self/target successor outputs below. Keep all existing v3/company output and v4 refusal semantics unchanged. Default, hierarchy, routes and discovery still refuse v5. Governance retains its exact17-field view.
4. **Custodian adoption:** qualify the reviewed reader, exact authored candidate, full preservation ledger and intended stable-target consumer inputs; perform the separately reviewed canonical swap and byte/pin/self/target readbacks with rollback retained; then obtain actual manager launch/profile-model readback before usable-adoption acceptance. Each receipt binds the same intended target/candidate/reader. Canonical replacement is not first-real-use completion.

## Agreement choices made explicit

The proposed v5 self environment discriminator is **pulse-view/v6**, using v2's17 root field names. Explicit target mode allocates **pulse-view/v7**, replacing root self with target, and **pulse-environment/v2** for the nullable-identity targeted environment. All three exact allocations require bilateral digest agreement; they are absent from the checked shipped source. Its self adds explicit kind and responsibility while role remains the v5 declared title. Reusing pulse-view/v2 would let a consumer mistake the formerly mechanical role for a title. No existing source contains pulse-view/v6 at the checked head; allocation and this semantic boundary require architect and both owning sides' acceptance before code. This is a proposed allocation, not a shipped claim.

The optional pulse extension is admitted on **conversational agent members only**. Human and service records continue to forbid it; services acquire no profile or model. This narrows the earlier generic agent wording explicitly and needs agreement. A well-formed service with a declared matching chat identity remains valid for governance, but its environment caller is environment_invalid; a human is never an agent caller and stays caller_unknown. A non-chat conversational member has no caller match, but may be an eligible target without fabricated chat admission. These are intentional cases, not a rule that rejects every v5 card.

## Source grammar and whole-document boundary

Only schema=product-card/v5 gains optional Member.pulse, in its conversational branch. Member.kind=agent and responsibility!=service, required profile, supported conversational runtime, existing reporting/identity/chat rules and all current bounds still apply. No new generic extensions map or opaque passthrough.

| Object | Required | Optional | Closed branches |
| --- | --- | --- | --- |
| pulse | schema: pulse-member-environment/v1 | a2a_config_profile: Selector; working_root: DeclaredRelative; network: Network | No other key, null or implicit version. |
| Network direct | mode: direct | none | Exactly one key. |
| Network proxy | mode: proxy; ref: Selector | none | Exactly two keys. |

Selector is exactly [a-zA-Z0-9][a-zA-Z0-9._-]{0,127}, case preserved. DeclaredRelative is exactly the existing environment predicate: nonempty UTF-8 string, no control character, leading slash, leading tilde, backslash or leading URI/drive scheme [a-zA-Z][a-zA-Z0-9+.-]*:. Relative dot and sibling .. components remain legal coordinates. No existence, realpath, symlink, containment or file read follows from a declaration. The eventual consumer independently admits the coordinate against its own roots.

All present pulse blocks, including unselected members, are checked before output by **both** v5 governance and environment readers. Unknown/malformed optional declarations never disappear because their member is not selected. Existing scanner checks all original values. The typed public-key privacy exception remains limited to already validated public_bytes/key_id; pulse receives no scanner exemption.

> Preserve the public CLI phases: selector validation; real/effective UID equality; empty caller-context refusal; existing safe input read; source digest; remaining caller-context validity; schema discrimination and strict original-byte validation; caller resolution; selected-subject eligibility and projection. The internal byte-projection helper has its existing digest-before-context order and is not a substitute for public CLI precedence tests. Strict v5 raw-document, privacy and bounds errors retain their existing phase precedence and safe issue names, including null_value before object grammar. Only after those phases do isolated pulse/network grammar defects use object_shape, unknown_field, missing_field, enum_value, environment_selector_format or environment_path_format as applicable. Missing network.mode, pulse.schema or proxy.ref is missing_field; present unsupported schema/mode is enum_value. Validated public_bytes/key_id remain the only typed privacy exception. Query decoding maps every strict v5 source-validation issue to card_invalid. Existing v3/company mapping and ordering remain unchanged.

Human/service pulse is an unknown_field in that forbidden branch. No null is relabeled as an object/selector/path issue merely because later object grammar would also reject it.

Share one pure grammar implementation or independently prove the complete compatibility table against the existing predicate. A second approximately equivalent grammar is not an acceptance oracle. Its placement/API is an implementation detail for the source architect, not a license to change v3 error mapping or introduce a cardv4-to-pulse import cycle.

## Entry point, validation order and compatibility

Self entry point stays `pulse me --local-unsigned --view environment --card FILE --revision sha256:DIGEST --format json`. Add only optional `--member VALUE` for explicit target mode on this view and strict v5 source. No caller override, implicit selection, fallback source, clock flag, source manifest or network read. Empty/missing VALUE, duplicate --member, or use with another view is usage before source access. VALUE is the complete exact member.id without normalization or portable-id narrowing; preserve legacy id strings and do not split slash-containing ids.

| Input | Existing view | Proposed result |
| --- | --- | --- |
| Valid product-card/v3 or company-card/v1 | environment | Existing pulse-view/v2 bytes/shape/meaning, unchanged. |
| Valid product-card/v4 | environment | Existing unsupported_schema refusal. |
| Valid conversational caller in complete product-card/v5 | environment | pulse-view/v6 as below. |
| Valid v5 missing optional environment facts | environment self | Successful v6 incomplete view with explicit nulls/sorted missing. |
| Valid same-card v5 direct child or explicitly selected self | environment --member EXACT_ID | pulse-view/v7 target-only under the predicate below. |
| Legacy v3/company or v4 | environment --member VALUE | unsupported_schema, no legacy target support. |
| Non-chat conversational v5 direct child | environment --member EXACT_ID | Nullable-identity pulse-environment/v2 with exact missing markers; no caller/account invented. |
| Valid v5 with human/contact-only caller | environment | caller_unknown. |
| Valid v5 service whose chat identity matches caller | environment | environment_invalid; no synthetic profile/runtime. |
| V5 | default, hierarchy, routes, discovery | Existing unsupported_schema, no partial output. |
| Valid v3/v4/v5 | governance | Current pulse-view/v5 output unchanged; valid v5 pulse does not appear in the view. |

Preserve public CLI phases exactly: selector validation; real/effective UID equality; empty caller-context refusal; existing safe input read; source digest; remaining caller-context validity; schema discrimination and strict original-byte validation; caller resolution; selected-subject eligibility and projection. The internal byte helper retains digest-before-context order and does not substitute for public CLI precedence controls. Preserve safe input symlink/size/read bounds. Reparse original v5 bytes through the strict whole-document reader with explicit evaluation time; no normalized legacy parse supplies v5 data. All graph, privacy, principals/keys and present pulse declarations validate before caller/target selection. The actual caller retains existing exact matching/ambiguity rules. Resolve the complete target id only after source validation and actual caller eligibility. No v5 support leaks to default, hierarchy, routes or discovery.

Query failures preserve exit1 plus exactly `RULE NAME: $` and newline, empty stdout and no effect; usage remains exit2. Strict v5 raw/grammar/privacy/descriptor errors -> card_invalid. Keep source_digest, caller_context, caller_unknown, caller_ambiguous, self_project_missing, environment_invalid and output_encoding in their existing phases. Matching service caller is environment_invalid before target lookup. After caller eligibility, target refusal precedence is target_unknown (no exact id), target_ineligible (human/service), target_forbidden (eligible target outside direct-manager/explicit-self predicate), then environment_invalid for selected inherited coordinates. Duplicate member ids are whole-card card_invalid, never target_ambiguous. Transport output_write may leave partial delivery; validation refusal must not. No source/config/process/network write or launch occurs in a query.

## Complete v5 environment output table

Every listed object is closed. Emit all named keys, using null exactly where specified; arrays preserve existing stable conventions, missing is lexically sorted. JSON is one object plus newline using the existing deterministic encoder. No additional governance/root principal/public-key projection is introduced by environment.

### Root: exactly17 keys

| Key | Value/type |
| --- | --- |
| schema | Literal pulse-view/v6. |
| mode | Literal local-unsigned. |
| query | Exactly {view: environment}. |
| caller | Exactly {agent: supplied bare localpart, cryptographically_verified: false, trust: single-user local trust}. |
| known_limit | Exact existing text: caller not cryptographically verified; single-user local trust. |
| sources | Exactly one SourceReceipt below, for the original selected v5 bytes. |
| self | Self below; exactly13 keys. |
| peers | Empty array. |
| direct_reports | Empty array. |
| descendants | Empty array. |
| superiors | Empty array. |
| projects | Exactly one selected project summary for valid v5; never other projects. |
| products | Empty array. |
| boundaries | Empty array. |
| hierarchy_status | Exact text: self-only; hierarchy not disclosed. |
| observations | Exactly runtime, registration, installed_profile, assignment, each exactly {state: unknown}. |
| query_observed_at | Actual explicit query evaluation time, UTC RFC3339Nano; not an observation of any declared resource. |

### SourceReceipt: exactly8 keys

| Key | Value/type |
| --- | --- |
| id | Exact product.id. |
| schema | Exact product-card/v5. |
| revision | Supplied verified sha256: plus64 lowercase hexadecimal digits. |
| sha256 | Lowercase SHA256 of original source bytes, without prefix. |
| card_root | Existing cleaned actual source parent directory, never query cwd or a declared target. |
| freshness | unknown. |
| observed_at | null. |
| validation | Exact existing modern-source limit: local declarations only; source attestations and star reservations unverified. |

### Self: exactly13 keys

| Key | Value/type |
| --- | --- |
| key | Exact product-id/member-logical-id. Never normalized into a path. |
| kind | agent. |
| role | Exact declared v5 free title, no privilege meaning. |
| responsibility | Exact mechanical role code from the source. |
| scope | product for keeper, project for orchestrator, member for other eligible conversational responsibilities; derived from responsibility. |
| desired_state | Exact declaration. No liveness assertion. |
| resolved_name | Exact selected declared full MXID matching the bare caller. |
| execution_binding | Exactly {key, operator, host, connection}, using selected binding declarations. |
| profile | Exactly {requirement: {context, compatible}, selected: {version, source_rev, lock_sha256}}, preserving values. |
| project | Exact product-id/project-id. |
| project_state | declared. |
| level | Same mechanical product/project/member scope. |
| environment | Environment below; exactly8 keys. |

Human contacts do not enter matching. Logical-source pins, star claims and profile locks remain declarations and unverified source coordinates; neither the output nor a Git signature authenticates live owner/caller authority.

### Selected project summary

Exactly {key, repo, desired_state, location}. key is product-id/project-id. The other values are source declarations. Location is exactly {kind: local, path} or {kind: remote, operator, execution_host, project_locator, optional checkout_path}; never synthesize a local path for a remote declaration. No task inventory or manager/foreign profile details.

### Environment: exactly8 keys, same nested grammar as pulse-environment/v1

| Key | Value/type |
| --- | --- |
| schema | pulse-environment/v1. |
| state | complete iff missing is empty; otherwise incomplete. |
| profile | Exactly {key, source, requirement, selected}. key is selected profile map key. requirement/selected exactly as Self.profile. Source is one of the two forms below. |
| runtime | Exactly {kind, model, effort}; source kind/model, optional effort becomes null when absent. No model/default guessed. |
| a2a | Exactly {agent, resolved_name, binding, operator, host, connection, server_name, config_profile}. Last value is exact pulse.a2a_config_profile or null; others are caller/selected binding/connection declarations. No homeserver HTTPS endpoint, token or authentication state. |
| working_root | RootCoordinate below or null. |
| network | Exact admitted {mode: direct}, {mode: proxy, ref}, or null. No default direct mode. |
| missing | Sorted subset of a2a.config_profile, network, working_root for null values. No effort omission marker. |

Profile source forms: local exactly {source: product-id, base: profiles_root, profiles_root: declared-relative, path: declared-relative}; registry exactly {source: product-id, base: registry, repo: exactrepository, directory: declared-relative}. Local profile path is relative to profiles_root, itself relative to actual card parent; registry directory is relative to its named repository. Existing environment syntax checks still apply to inherited coordinates. No profile or repository is opened.

RootCoordinate is exactly {source: product-id, base: card, path: declared-relative, origin}. Resolve precedence by **presence**: pulse.working_root; else member.clone; else local project.location.path; else null. Invalid present data refuses rather than falling through. Origins are respectively pulse.working_root, member.clone and project.location.path. For a remote project neither project_locator nor checkout_path supplies this card-relative fallback. An explicit pulse/clone root remains usable as a declaration for a remote project; otherwise null/incomplete. This intentionally preserves bases rather than guessing a remote host's filesystem. Sibling .. and dot are legal syntax, not an access grant.

The environment object describes configuration coordinates only. complete is not installed/verified/launchable authority. Consumer selection, admitted roots, connection configuration and runtime permission remain separate.

## Explicit v5 target contract — normative C4


> Add one optional --member VALUE selector only to --view environment. VALUE is one exact, unqualified member.id in the same supplied product-card/v5; compare the complete source string without normalization, portable-id narrowing, slash splitting, MXID/title interpretation or roster lookup. The selector changes the projection subject, never A2A_AGENT or the caller. Missing/duplicate selector values and its use with any other view are usage before source access. Target mode with a supported legacy card or v4 refuses unsupported_schema; it adds no legacy target support. No additional source, traversal or fetch is allowed.
>
> First validate the complete v5 document and resolve the actual caller with the existing matching/ambiguity rules. Humans never match; a matching service caller remains environment_invalid. For a different target, the caller must be a conversational keeper or orchestrator by responsibility and target.parent must equal that caller's exact local member.id. Self as an explicitly selected eligible target is also allowed. Do not admit ancestors transitively, peers, another manager's members, external references or a title-based manager. This is a positive projection predicate over declarations, not authenticated managerial or launch authority.
>
> A target must be kind=agent with responsibility other than service and a valid conversational profile/runtime. It need not have a2a or an admitted running identity. Parked/retired desired states remain readable declarations and grant no launch right. A target absent from members refuses; an identityless one-off seat or roster slot is not materialized into one.

Direct manager is the smallest predicate that serves the supplied stable-member use case and matches d470's direct-manager delegation direction. No ancestor-wide export is needed. Listing public product data does not change the established self/environment projection contract or authenticate a caller.

**Output — exact wording:**

> Leave no-selector self results unchanged: legacy v2 and proposed v5 v6. Allocate pulse-view/v7 for explicit target mode, subject to both owning sides' discriminator agreement. Its root has exactly the same 17 names as the v6 self table except target replaces self. Query is exactly {view: environment, member: VALUE}. Caller remains exactly the original three-field object for the actual invoking caller. There is no self field and no caller environment export. Sources is the same single eight-field receipt for the original supplied v5 bytes and actual source parent. Projects contains only the target's one declared project summary. Relationship/product/boundary arrays remain empty; hierarchy_status is exactly `target-only; hierarchy not disclosed`. Observations remain the four unknown objects; time and local-unsigned limitation retain their existing meanings.
>
> Target has exactly the 13 names in the proposed Self table: key, kind, role, responsibility, scope, desired_state, resolved_name, execution_binding, profile, project, project_state, level, environment. All values derive from the target's declarations, not the manager's. Profile, binding, selected project, scope and level use the existing table rules. If target.a2a is present, resolved_name is its exact declared full MXID; otherwise resolved_name is null, even if a prospective identity is declared.
>
> The targeted environment has schema pulse-environment/v2 and exactly the same eight field names as the proposed Environment table. Preserve its profile, runtime, working-root, network and coordinate predicates. A2a remains exactly the eight named fields in the original table: agent, resolved_name, binding, operator, host, connection, server_name, config_profile. Binding/operator/host/connection/server_name come from the target's explicit binding and its connection; config_profile preserves target.pulse.a2a_config_profile or null. For a chat target, agent is the bare localpart of the target's exact declared full MXID and resolved_name is that full MXID, never the invoking caller context. For a non-chat target, those two fields are null; do not turn its prospective identity into chat admission or drop a supplied config_profile. Missing is the sorted subset of a2a.agent, a2a.resolved_name, a2a.config_profile, network and working_root for the corresponding null fields. The first two occur together exactly when target.a2a is absent. State is complete iff missing is empty. Absence of effort adds no marker. Non-chat/incomplete target projection is successful data, with no fabricated values or launch claim.
>
> Allocate pulse-environment/v2 only for this targeted nullable-identity contract; do not silently widen the already shipped pulse-environment/v1 grammar. All other nested closed objects, fixed limits, declared root precedence, no-read/privacy boundaries and unverified receipts are as in the revised self contract.

These two additional discriminators were absent from the pinned source. They are exact proposed spellings for renewed agreement, not an assertion that source already implements them.

**Target refusal codes and order:** after complete source validation and caller resolution/eligibility, resolve VALUE, check target eligibility, then the relationship predicate, then inherited-environment projection. Use `target_unknown` for no exact member, `target_ineligible` for a human or service target, `target_forbidden` for an eligible target outside the predicate, and `environment_invalid` for an invalid selected inherited environment coordinate. Each is exit 1, exactly `RULE NAME: $` plus newline, empty stdout and no effect. Duplicate member ids are already whole-card `card_invalid`; do not bypass that to return `target_ambiguous`. Caller bare-localpart ambiguity remains `caller_ambiguous` before target resolution. There is no ambiguous target in a valid same-card unique-id namespace.

**Paired controls:** a manager and its direct child with deliberately different profiles/models/efforts, bindings/domains, networks and roots must emit only the child's exact target values while caller.agent stays the manager's actual context. Explicit self selection succeeds; no selector retains exact self behavior. A non-chat child succeeds with explicit null identity and the specified missing markers, without losing config_profile. A parked child remains parked. Unknown member fails target_unknown; human/service fails target_ineligible; peer, grandchild and another manager's child fail target_forbidden. A worker titled keeper must not gain manager selection. Duplicate ids and malformed unselected declarations fail card_invalid; cross-domain caller ambiguity fails caller_ambiguous. An unlisted one-off seat fails target_unknown. Equal-key-count self/target rename, manager-value substitution, target-context mutation, new input reads and extra environment exports must each fail their intended assertion. Target mode does not authorize launching any of these records.

### Target root: exactly17 keys


| Key | Value/type |
| --- | --- |
| schema | Literal pulse-view/v7. |
| mode | Literal local-unsigned. |
| query | Exactly {view: environment, member: VALUE}. |
| caller | Exactly {agent: supplied bare localpart, cryptographically_verified: false, trust: single-user local trust}. |
| known_limit | Exact existing text: caller not cryptographically verified; single-user local trust. |
| sources | Exactly one SourceReceipt below, for the original selected v5 bytes. |
| target | Target below; exactly13 keys. No self field. |
| peers | Empty array. |
| direct_reports | Empty array. |
| descendants | Empty array. |
| superiors | Empty array. |
| projects | Exactly one target project summary for valid v5; never other projects. |
| products | Empty array. |
| boundaries | Empty array. |
| hierarchy_status | Exact text: target-only; hierarchy not disclosed. |
| observations | Exactly runtime, registration, installed_profile, assignment, each exactly {state: unknown}. |
| query_observed_at | Actual explicit query evaluation time, UTC RFC3339Nano; not an observation of any declared resource. |

### Target: exactly13 keys

All fields in this table refer to the selected target, never the invoking manager.


| Key | Value/type |
| --- | --- |
| key | Exact product-id/member-logical-id. Never normalized into a path. |
| kind | agent. |
| role | Exact declared v5 free title, no privilege meaning. |
| responsibility | Exact mechanical role code from the source. |
| scope | product for keeper, project for orchestrator, member for other eligible conversational responsibilities; derived from responsibility. |
| desired_state | Exact declaration. No liveness assertion. |
| resolved_name | Exact target declared full MXID when target.a2a exists; otherwise null. Never the manager name. |
| execution_binding | Exactly {key, operator, host, connection}, using selected binding declarations. |
| profile | Exactly {requirement: {context, compatible}, selected: {version, source_rev, lock_sha256}}, preserving values. |
| project | Exact product-id/project-id. |
| project_state | declared. |
| level | Same mechanical product/project/member scope. |
| environment | Target Environment below; exactly8 keys, schema pulse-environment/v2. |

### Target Environment: exactly8 keys


| Key | Value/type |
| --- | --- |
| schema | pulse-environment/v2. |
| state | complete iff missing is empty; otherwise incomplete. |
| profile | Exactly {key, source, requirement, selected}. key is selected profile map key. requirement/selected exactly as Self.profile. Source is one of the two forms below. |
| runtime | Exactly {kind, model, effort}; target source kind/model, optional effort becomes null when absent. No model/default guessed. |
| a2a | Exactly {agent, resolved_name, binding, operator, host, connection, server_name, config_profile}. Binding/connection facts come from target. Chat target uses its own exact declared MXID/localpart. Non-chat target has agent and resolved_name null; config_profile remains its own value or null. No caller-context substitution or HTTPS endpoint. |
| working_root | RootCoordinate below or null. |
| network | Exact admitted {mode: direct}, {mode: proxy, ref}, or null. No default direct mode. |
| missing | Sorted subset of a2a.agent, a2a.resolved_name, a2a.config_profile, network, working_root for corresponding nulls. First two occur together exactly when target.a2a absent. Effort absence adds no marker. |

Target SourceReceipt is the same exact8-key receipt above. Target profile source forms, selected project shape, coordinate bases and root precedence are the same declared rules as self; they read only target declarations.

## Explicit lossless v3 authoring and independent preservation

Authoring is a reviewed source-custodian act, not a new Pulse conversion API. Keep the existing v3-to-v4 converter refusing unsupported pulse. Do not strip pulse merely to make that converter accept. Existing v4-to-v5 authoring remains valid; this proposal adds the specifically represented v3/pulse route.

Before authoring require: immutable original source bytes/pin, valid bounded v3 reader result including its admitted alias/merge expansion, reviewed host_project, complete exact External mappings, explicit source and target card roots/admitted coordinate dispositions, every changed local/remote project/task/path disposition, and the explicit reviewed prospective binding/domain-star identity premises for every non-chat agent specified below. Missing premise refuses preparation; no inferred host, owner, timestamp, parent, reservation or OS user.

Build an inventory of every expanded source declaration before transformation. Account for all card/product/project/member/binding/connection/profile/runtime/staffing/subscription/room/desired-state/station/path facts, including both complete pulse objects; retained fields, explicitly mapped fields and representation changes must be exhaustive. Refuse any unsupported extension or unaccounted source fact. Preserve original raw bytes separately; losslessness concerns semantic declarations plus exact original rollback bytes, not identical YAML formatting.

For each existing agent: add kind=agent; copy mechanical old role to responsibility; initial title copies old role unless a separately approved title change is recorded. Materialize legacy-exact chat identities from unchanged source binding and exact old MXID with source pins; preserve logical ids without normalization and required logical_source_ref for legacy nonportable ids. Preserve non-chat/service restrictions without fabricated profile/runtime or chat identity; new reviewed prospective declarations for non-chat agents are explicitly accounted for below, not mislabeled as preserved source facts. Preserve binding selection, exact Matrix spelling, routing selector order/multiplicity, profile requirement+selected source/lock tuple and all runtime facts. Keep source identity_prefix in the immutable source rather than inventing a successor field.

Copy pulse config/profile/network declarations exactly. For working_root and other path fields compare source and target **resolved declared coordinates under the explicitly supplied bases**, not just path strings. When card parent is unchanged, pulse bytes can remain exact. When parent changes, require an explicit reviewed lossless path rebase; if the receiver requires exact pulse text instead, retain the parent or refuse rather than silently change meaning. No target-path access is implied by lexical proof; real custodian root checks remain separate.

Independently compare the full source inventory with a hand-specified expected transformation ledger and the full authored target, not only old-reader/new-reader agreement. Required environment projection comparison fixes an evaluation time and explicitly enumerates permitted differences: output schema; source schema/hash/pin/validation; self.kind/responsibility; the explicitly recorded projectless-keeper host materialization below; title only when separately approved; path spelling/origin only when explicit mapped targets match. No wildcard permits a changed root absence/missing/state or an unrecorded project change. All remaining comparable declared profile/runtime/a2a/network/root values must match the independent ledger. Compare source-to-target and target-to-source for extra or missing facts.

### C1: keeper structural mapping and absent-root preservation

> The transformation ledger explicitly records a projectless v3 keeper's assignment to the reviewed v5 host_project. The corresponding self.project, project_state and selected projects-summary differences are permitted only for that recorded structural mapping. If a keeper already declares a project incompatible with the target host anchor, refuse lossless authoring unless a separately authorized declaration change is reviewed. Compare the keeper as well as every other query-eligible member. Preserve the selected environment root's resolved declared coordinate, or its absence, and the resulting missing/state values. A required v5 host project must not silently turn a source null root into a declared root. Where the v5 fallback makes the source absence unrepresentable, refuse this lossless authoring route; a separately authorized new root is a declaration change, not preservation.

Controls: projectless keeper with an explicit equivalent clone passes the recorded structural mapping; the same keeper without pulse root or clone must fail lossless preservation when the host fallback introduces a root. An already-declared conflicting keeper project also fails. Do not solve either case by excluding the keeper from comparison or ignoring missing/state.

### C2: non-chat prospective authoring premises

> For each source non-chat agent, require an explicit reviewed prospective binding and domain-star-v1 identity choice, together with any required additional binding/connection and reservation premises. Record those newly supplied declarations separately from preserved source facts in the transformation ledger. Missing or conflicting premises refuse preparation. Preserve absence of a2a and the source's native result-route semantics. Do not invent a legacy chat identity, infer a prospective tuple from a title, or add chat admission to make the member queryable. A prospective declaration creates no account, messaging identity, runtime or launch permission. Service authoring retains its separate existing branch and source premises.

Controls: the existing non-chat conversational source plus explicit valid prospective premises produces a still non-chat target; missing choices, an inferred star/binding, added a2a, or changed native route fails before replacement. Target reads under C4 must not require the target to become a caller.

Add governance/principals only from separately authenticated public records with exact declared-state/time/purpose supplied by their owner. Empty keys are allowed; absent public records are not guessed. BIP340 remains identity-only; the separate grants-purpose revision waits for the actual landed verifier pin. Source signing proves publication integrity, not key possession/grant authority. No key-store or protected issuer-pin operation is authorized here.

## Actual consumer and staged usable adoption — normative C5

Required consumer is the owning manager launching its actual stable card member through the existing admitted Curator route, deriving the member configuration from the canonical target view and recording actual launched profile/model. A self-query alone or an identityless one-off seat absent from the card cannot satisfy it. Exact target member key and direct manager, live card/roots, profile/runtime admission and session readback are named later custodian/manager inputs, not facts fabricated by this source proposal.

> (1) The independently reviewed signed reader lands, and its exact source/build pin is qualified. The custodian prepares the exact independently reviewed authored v5 candidate, original rollback bytes/pin, and full preservation ledger. The manager names the actual stable target member key and its direct manager; a one-off seat absent from the card is not the first-use target.
>
> (2) Before replacement, qualify the reviewed reader and actual manager's target-query path on that candidate: exact source/target card pins, caller and target keys, every declared profile/runtime/a2a/network/root fact, all preservation controls and the consumer's documented input interpretation. Record the actual qualification file parent and the intended canonical parent separately, with their explicit reviewed coordinate mapping. Never forge card_root, add a nonexistent root override or treat a staged receipt as a canonical one. Honest incompleteness may pass preservation only when the ledger preserves the exact missing facts; it does not prove a launch or authorize defaults. All receipt pins must refer to the same reviewed candidate and reader.
>
> (3) The custodian publishes/replaces the canonical card and its selected revision pin through its existing reviewed route, retaining the exact original bytes/pin and the agreed rollback procedure. Re-read the canonical bytes and pin, then run a separate canonical self-query receipt and the manager's target-query receipt. Verify actual canonical card_root, target, byte digest, reader pin and ledger coordinates before use. A partial/mismatched card-and-pin state must refuse safely; receipt delivery alone is not proof of successful replacement. No source tool acquires a card-writing or runtime operation.
>
> (4) Only through the separately admitted Curator/manager launch route, at a safe owned-session point and with existing holds respected, perform the first real use on that stable card member. Read its runtime/model/effort and exact profile selection from the canonical target result. Record the actual launch inputs and the session's actual profile and model readback against that target's card selection; disclose any unobservable fields. If the required profile/model readback is unavailable or differs, the real-use gate remains unmet. Target data, a signed reader or d470's hierarchy description is not a launch grant. A successful query, including an incomplete one, is not the real-use receipt. Missing launch prerequisites remain pending rather than being guessed.
>
> (5) Bind publication, preservation, canonical readback and real-use receipts to the same candidate, reader, canonical path and target. Only then can the accountable manager accept usable adoption. On mismatch stop further use and follow the custodian's agreed rollback/continuation procedure. Restoring card bytes and their pin does not restore a running session; preserve session state and do not reset/restart it by implication. Until real-use acceptance, record canonical replacement and usable delivery as separate states, retaining the rollback source.

Controls: substitution of a different candidate, reader, parent mapping or target after qualification must block use. A manager-only self-query must not satisfy the target consumer receipt. A staged query must not satisfy canonical readback. A valid incomplete preservation receipt must not satisfy launch/readback. Canonical digest mismatch refuses; a launch with the manager's profile instead of the child's fails the real-use check. Rollback restores the exact old card and pin; it claims no automatic runtime rollback.

## Acceptance controls and forbidden outcomes

| Contract property | Legal positive/control | Required counterexample and observable |
| --- | --- | --- |
| Exact extension compatibility | Existing schema-only, direct, proxy, mixed-case128-character selector, dot/sibling relative root; both profile source forms | Unknown/schema-missing/wrong-type/extra-network/ref-on-direct/missing-proxy-ref;129-char or leading punctuation selector; absolute/tilde/URI/drive/backslash/control paths. Exact source issue or query mapping, empty stdout and unchanged inputs. |
| Optional means incomplete | No pulse and schema-only pulse on valid conversational agent; absent network/config/root each independently | Null/wrong type is invalid, never incomplete; do not guess profile/network/root/effort. Exact sorted missing and explicit nulls. |
| Whole-card validation | Selected and unselected valid pulse declarations; valid owners/keys | One invalid unselected pulse/principal/key still card_invalid, no partial selected success; valid synthetic secret-like public key remains accepted only via current typed rule. |
| Branch separation | Eligible agent caller; valid human/service coexist in card | Human/service pulse source field unknown_field; human contact cannot become caller; matching chat service environment_invalid with no synthetic profile/model. |
| Mechanical identity/scope | Free title differing from responsibility; exact legacy and valid prospective tuples | Title privilege words never change name/scope/level/profile; wrong responsibility/scope/name still whole-card refusal. |
| Root/base semantics | pulse then clone then local location.path; local dot; remote with explicit root | Removing local fallback yields wrong/incomplete output; treating remote checkout/project locator as local fallback must fail its expected null/missing control; invalid present root must not fall through. |
| Closed output | Selfv6:17root/13self/8receipt/8environment; targetv7:17root/13target/8receipt/8environmentv2, exact recursive names/values | Equal-count self/target rename, caller environment export, manager-value substitution, extra/missing names and governance leakage each fail precise assertions. |
| Existing compatibility | Current v3/company environment golden bytes fixed-time unchanged; v4 refusal; current governance fixtures unchanged; v5 no-member selfv6 unchanged by target support | V5 default/hierarchy/routes/discovery without member still unsupported_schema; member on those views is usage before read. Legacy target mode unsupported_schema. New valid pulse appears nowhere in governance. |
| Source preservation | Hand-specified complete before/after inventory, two distinct pulse records, expected exact pins/MXIDs and declared targets | Drop/change an unselected pulse/profile/room/selector, add a guessed external mapping, misbase root or lose unknown extension: intended preservation failure before card replacement. Valid unchanged neighboring fixture must pass. |
| Safe CLI/source access | Actual compiled consumer valid pinned v5 and incomplete v5; legacy valid controls | Wrong digest, unsafe source/symlink, human caller, bad/unselected source and forbidden flags retain exact exit/safe diagnostic/empty stdout/input preservation. |
| No effects or implied custody | Unavailable declared target paths remain valid coordinates; source itself uses admitted safe-read path | Fixture no-read witness and existing AST boundary detect a planted disallowed target-read API; no process, config, network, JOIN, signing or session operation. AST remains a finite source control, not a machine-code sandbox. |


### Additional exact C1–C5 controls

- C1: enumerate every query-eligible source member, including keeper. Projectless keeper plus equivalent explicit clone passes only its recorded host structural mapping. Projectless keeper with neither pulse root nor clone fails preservation when host fallback would invent a root; conflicting already-declared keeper project also fails. Assert project/project_state/projects differences separately from root/missing/state invariants. Full inventory still covers non-chat members and all unused profiles/bindings/routes.
- C2: existing non-chat conversational source plus explicitly supplied prospective binding/star premises yields a still non-chat target. Missing/inferred/conflicting choices, fabricated legacy chat identity, added a2a or changed native result route fail intact before replacement. C4 target read must not require chat admission or a running target identity.
- C3 public CLI: empty caller plus unsafe/missing input -> caller_context without read; nonempty caller plus wrong digest -> source_digest before parse; malformed unselected v5 pulse plus unknown caller -> card_invalid before caller_unknown. Raw pulse/network null -> null_value in strict reader and card_invalid in query; credential-named extra key retains privacy precedence. Missing network.mode/pulse.schema/proxy.ref -> missing_field, unsupported present values -> enum_value, with valid neighboring controls.
- C4: manager/direct child use deliberately distinct profile/model/effort, binding/domain, network/root; output contains child's values while caller stays manager. Explicit self succeeds and no selector preserves self. Non-chat child preserves config_profile with identity nulls/missing; parked child stays parked. Unknown -> target_unknown; human/service -> target_ineligible; peer/grandchild/other manager child -> target_forbidden. Worker titled keeper gains no manager predicate. Duplicate ids and malformed unselected facts -> card_invalid; actual caller cross-domain ambiguity -> caller_ambiguous. Unlisted one-off -> target_unknown. No target_ambiguous branch.
- C4 effects: exact recursive shape catches equal-count self/target rename and extra environment exports; distinct-value fixture catches manager substitution; caller witness catches attempted target-context mutation. Existing effect boundary plus intended planted disallowed target read catches new source access. Target success is never a launch grant.
- C5: substitute candidate/reader/staging parent mapping/target and assert use blocked; staged receipt cannot satisfy canonical readback; manager self-query cannot satisfy target input; valid incomplete preservation cannot satisfy real launch/readback. Wrong canonical digest refuses; launching manager profile in place of child fails first-use readback. Rollback compares exact original card and pin and claims no automatic runtime rollback.

Unsupported extension refusal must account for every expanded source key/type before typed narrowing, at each relevant nesting level. Dropping or changing unselected pulse/profile/runtime/room/station/selector multiplicity must fail the independent two-way ledger, not merely old/new reader comparison. Known and newly supplied facts have separate finite ledger entries; no allowed-differences wildcard.

Instrument qualification is bounded: one source plant dropping pulse validation while legal neighbors pass; one query plant retaining legacy project.path fallback on v5; one output rename at unchanged key count; one preservation-ledger plant losing an unselected pulse field. Each must fail its intended assertion; setup/build crash or skipped plant does not qualify. Preserve existing negative guarantees. Run all selected lanes before judging; record NOT_STARTED versus FAIL distinctly and preserve the lease gates.

Proposed implementation validation: exact-head ordinary/race/vet serial-p2 under admitted Mac manual leases; focused deterministic source/CLI/self/target/preservation controls; existing golden fixtures; compiled CLI cases for all paired target results/refusals and public phase ordering. Qualify meaningful bounded plants for unselected validation, legacy path fallback, equal-count target rename, manager-value substitution, caller-context mutation, disallowed target read and lost unselected pulse facts; require the named assertion and nearby legal controls, not a setup crash. Run every selected lane before judging. Independent cross/final review of the whole integrated head and independent test execution remain required. All new controls here are acceptance requirements, NOT_RUN; no executable product result is claimed by this document.

## Delivery DAG, custody, revised estimate and exact-digest agreement

Manager records the accepted contract/review before implementation. One source landing unit: agreed successor02 -> source grammar part and self/target CLI/projection parts (review=none, dependencies native) -> docking/preservation readiness -> one integrated candidate with developer cross-review, nonbuilder final architect and independent test -> worker signed nonrewriting landing -> manager remote acceptance. Custodian's actual card intake/authoring/candidate/review/landing and stable-target real-use check follow as their own existing native elements, aggregated by the governance story. No source producer writes the canonical card or launches Meta's seat. No member is materialized from a roster slot or an identityless one-off process.

Revised proposed estimate: **13 hours** from revised immutable implementation-brief acceptance through signed source landing and remote acceptance, including target selector, three distinct output discriminators, nullable target identity, source/authoring preservation controls, independent exact-head reviews/test and ordinary admitted lease queue assumptions. This supersedes proposal01's8h estimate; no clock has started. Actual canonical authoring/adoption and manager first-use launch have separate owners/clocks and are excluded from that13h. Manager reconciles the estimate with actual admitted review/test capacity and creates the native source part/candidate/review/test/landing DAG before revised-brief delivery; this document supplies neither staffing nor launch permission.

Source counterpart agrees C1–C5 exactly by issuing this successor for agreement. Vega must agree this complete immutable file on its exact SHA256, and Meta performs the requested short delta review. A reply accepting the earlier direction or proposal01 is not acceptance of these new bytes. The actual producer then accepts a revised immutable brief/native assignment before code. Record the accepted digest and any ownership/required-source inputs; never rewrite the old freeze, proposal, verdict or landed governance objects. Further blocking changes require another explicit revision and affected re-agreement.

This successor includes the complete proposed v5 extension, selfv6, targetv7/environmentv2, source/refusal/legacy compatibility, lossless C1/C2 authoring and C5 real-use gates; it replaces proposal01 for this unit only after exact-digest agreement. First contract delivery deadlineNov18 12:00Z is already met by the earlier proposal; successor is review preparation, not an implementation clock. No new source branch, product write, runtime, identity, credential read, installed-profile change or canonical migration occurred. Own timer NOT_ARMED.

Canonical v3/old pin/rollback and OS-user/home hold remain in existing custody until their own agreed gates. First real use is accepted only with same-target canonical receipt plus actual admitted launch/profile-model readback, not reader source landing or query success. If real-use readback is unavailable, record the exact missing manager input without inventing success or relaxing a hold.
