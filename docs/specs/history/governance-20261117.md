# Owner public records, human members and Pulse governance view

Status: immutable bilateral CONTRACT CANDIDATE r2, 2026-11-17. Proposed delta to the existing product-card/v5 proposal, not a second incompatible v5, shipped schema, implementation or adopted trust policy. Contains no real keys or identifiers selected as trust roots. All behavioral scenarios below are NOT_RUN.

## 1. Scope, owners and baselines

Revision r2 incorporates the Pulse side's two bounded corrections: declaration field names preserve the live-status prohibition, and owner identity roots are explicitly separate from envelope authority roots. R1 remains immutable historical input.

Accountable element: TASK-261117-99dkfw — pulse-product-card-owner-keys-d455, `/Users/alexis/src/meta-keeper/.task-board`. Vega is the authorized element writer and single contract assembler; Betelgeuse owns the Pulse-side compatibility input; Meta accepts the bilateral result. Original estimate2h, draft target16:15Z, parent reply-by16:30Z. This candidate is agreed only when both sides name its exact digest; it is not independent Source review or authorization to implement, sign, install, launch or access Keychain. Existing holds remain.

Accepted legacy FORMAT v3.1: relux-works/swarm/product-card/FORMAT.md, accepted df90f52a90b60320b75e0d1eb7ad331cd3bb8cc3; actual23355B/SHA2566792a5e287c738702ac2e47fd3e2172cc6c145c7c94ade7ace1dcd720457bbb3. Local November13 card23569B/bb282f63cfa21ebb95444b78f25f3dc983f75882189c5b8c114331e4d6daacfa is a dated declaration, not current source. GitHub relux-works/swarm returned404; no current hosting claim is made for that locator.

Current owning Source independently read: swarma-pulse main985bb764d78973d6c0f1d6a84a8916fdfddcc2dc. Read docs/format-v4.md (implemented v4 contract) and docs/specs/product-host-key-registry-v1.md (entire existing incomplete v5 proposal). Pulse's same-head compatibility memo5929B/SHA256904795f211ed301b143b291daa7cbe2cfcc634eaaaccee96e27f97250a46cc87 is incorporated. Source must publish one consolidated complete successor before implementation; this bounded agreement does not declare the older proposal's unresolved registry/locator/caller contracts resolved.

The dated owner d455 words are attached separately to the element; they request owner identity/public grant keys, the meta keeper, human/agent typing and a free role/title in product cards/Pulse. The owner did not choose landing signer option A or B. Later Namecoin/Nostr chain verification remains separate.

## 2. One version line and explicit field delta

Target card schema is product-card/v5, reconciled with the existing proposal. Preserve v4 encoding, duplicate-key, whole-document, size/path/root, reference and privacy constraints unless explicitly changed below. Old v3/v4 readers/converters/checkers retain their contracts and reject unsupported successor input; permissive v3 unknown fields are not an owner-key API. Do not edit an existing v4 fixture to accept this delta.

New/changed closed fields:

| Location | Exact proposed contract |
| --- | --- |
| Card.principals | Required list of HumanPrincipal, possibly empty. IDs unique in this card. This directory does not create membership, an account or a runtime. |
| HumanPrincipal | Required id (v4 portable id), kind literal human, name (v4 text, max255UTF-8 bytes), contacts (list Contact), keys (list PublicKey). No other fields. Owner principals need not be workers. |
| Contact | Exactly kind literal matrix and mxid (v4 full MXID). Exact full IDs only; no localpart inference. A listed contact is declared, never authenticated by this record. |
| Product.governance | Optional closed object with required owners (nonempty unique principal-id list) and meta_keeper (v4 Parent reference: local member id or declared External object). Absence means undeclared governance, never no owners. Existing Product.keeper remains unchanged. |
| Member.kind | Required agent or human in v5. Missing kind is legal only in explicit v3/v4 conversion, mapping to agent. Unknown/new discriminator refuses. |
| Member.role | Required free human-readable title, v4 text max255UTF-8 bytes. It carries no authority, scope, identity naming or runtime semantics. No second title alias; title is the meaning of role. |
| Member.responsibility | Required closed v4 Role code: keeper, orchestrator, developer, tester, architect, reviewer, researcher or service. All former mechanical uses of Member.role use this field explicitly. |
| Human Member | Required id, kind=human, role, responsibility, project, parent, scope, desired_state and principal (one local HumanPrincipal id). Optional desired_state_ref and capabilities (existing closed responsibility codes). No other member fields. responsibility=service refuses in the human branch. |
| Agent Member | Existing v4 conversational or service member shape, with kind=agent, free role and responsibility replacing the old role discriminator. No principal field. Existing profile/runtime, binding/identity, admission and independent-review constraints remain exactly on the corresponding agent branch. |

Only Member.role changes to free text. Existing Slot.role and capabilities remain closed mechanical role codes with their existing semantics; no global string substitution or title-derived capability. Scope/reporting consistency uses responsibility. Human reporting links can be represented without synthesizing an agent account or conversational manager. A human manager/title never selects an agent launcher. Human reviewers retain actual independence requirements on their review route; no invented fresh model/profile is used to simulate independence.

Human members forbid runtime, model, profile, context_mode, binding, agent identity/name derivation, clone, git_dir, station, staffing and a2a/hook configuration. Contacts come from their principal record. No automatic human caller admission is added to pulse me. A future authenticated human query route is a separate contract.

Existing service members convert to kind=agent, responsibility=service, role=the original service title/code; this is the compatibility bucket, not a claim that a service is an LLM. They retain runtime.kind=none, context_mode=none, no profile/model and their separately admitted service_contract_ref/result route. They remain nonconversational and ineligible for an agent session. The human/agent dichotomy does not erase this explicit service branch.

Explicit conversion preserves every logical id, exact existing MXID, parent, project, binding and mechanical role: old role -> responsibility and initial free role. It creates no HumanPrincipal/owner/key data by inference. Legacy services retain their full branch. No change of title, list order or friendly display changes an identifier or star reservation.

## 3. Public key descriptors and purposes

PublicKey is a closed object with required purpose, algorithm, encoding, public_bytes, key_id, public_sha256, declared_state and declared_state_at; optional not_before and not_after only. Purpose is exactly identity or grant-authority. declared_state is exactly active, retired or revoked and describes the admitted snapshot's declaration, not live verification. declared_state_at and optional interval bounds use exact envelope UTC second timestamps; supplied intervals must be ordered and declared_state_at cannot be a future scheduled transition relative to the explicit evaluation time. Missing bounds are unknown/unbounded declarations, never evidence for current-use authority. No private record address, vault handle, seed, secret scalar, nsec, service token, signing command or custody claim is accepted.

The algorithm/encoding/public byte grammar reuses swarm-envelope/2 at065e25f69da8b28cdf3ea35d9fcd7fc4aacc4d5e, spec/swarm-envelope-2.md sections2.3–2.4, exact fileSHA256d67467011753cef7e84643b2321e1106623d962988d700e237353486ff7c2617. public_bytes is canonical unpadded base64url with decode/re-encode equality. public_sha256 is64lowercase hex SHA-256 of exactly those decoded public bytes. key_id must equal the stated prefix plus exactly public_bytes. No implicit codec, curve guess or PEM/DER coercion.

| algorithm | encoding literal / decoded public bytes | key_id prefix | Allowed purpose |
| --- | --- | --- | --- |
| Ed25519 | ed25519-raw /32 bytes; canonical nonidentity prime-order point with envelope strict subgroup checks | ed25519: | identity or grant-authority |
| P-256 | sec1-compressed /33 bytes,02or03 prefix, correct finite on-curve point/parity and canonical encoding | p256: | identity or grant-authority |
| BIP-340 | secp256k1-x-only /32 bytes, x below field prime and successful even-y lift_x | bip340: | identity only |

The owner-directory fields deliberately use declared_state and declared_state_at, preserving the existing recursive prohibition on live status facts. There is no global CheckForbiddenFacts bypass or untyped exception. The separate proposed station registry files retain their own unaccepted field contract; they are not fields injected into a v4 card.

These are display/storage descriptors; an owner identity in this directory is not thereby an envelope agent attestation or admitted owner root. A BIP-340 identity descriptor may declare an owner identity root for later Nostr/Namecoin identity verification; it does not become an envelope grant-authority/authority-chain root or landing issuer through this delta. For grant signatures, existing Ed25519 and P-256 low-S authority/provenance rules remain; a descriptor performs no signature or chain validation. SSH caller signers, Git signers, publisher keys, station identity keys and grant keys are not substituted for one another.

Within a principal, (purpose,key_id) is unique. The same bytes may be recorded for both purposes only as two explicit purpose entries authorized through intake; no implicit purpose widening. Multiple owners and multiple distinct keys per purpose are allowed; no first/newest/only-active key selection. Exact key reference is the closed object {principal, purpose, key_id}; all three must resolve uniquely. No default owner, algorithm, current generation or A/B choice exists. If an authorization consumer requires one key, its independently protected policy/intake supplies the exact reference.

For a Nostr identity display, x-only lowercase64hex may be derived from an accepted BIP-340 descriptor's exact32bytes; it is not another key. npub presentation/codec is outside this bounded delta and cannot be accepted as public_bytes or grant key. Future Namecoin/Nostr verification is a separate evidence state, with no automatic chain lookup or verification claim.

Existing proposed station identity registry stays separate: its P-256 canonical SPKI DER, explicit vault generation/custody_scope and unpadded base64url SHA-256 fingerprint do not become the owner-directory encoding. Station refs never resolve implicitly through principals. Do not rename or reinterpret pulse-key-index/v1 / pulse-operator-keys/v1 or their one-active-station-key rule to govern a human's multiple public keys. Consolidating complete v5 must preserve this distinction and its existing unresolved locator/caller inputs. Public key material remains inside the product's admitted audience even though it is mathematically public.

## 4. Writer, source and change authority

The existing canonical card custodian remains the sole source writer. Each human authenticates their own public key material and any key/identity/contact change through the existing independently admitted owner/operator route. A card, contact address, valid self-signature, Git author label or newly listed key cannot establish that authority. Product custodian review alone cannot impersonate a different owner's namespace. Source publication retains independent exact-head review, existing human signed-commit/publication gates and marker/privacy checks; this contract invents no additional signer or signature format.

Public key addition/replacement and owner/meta-keeper reference changes are exact reviewed card changes, not live security or runtime changes. Preserve old accepted snapshot evidence. Rotation/revocation is explicit authorized successor input; no newest lookup or opportunistic pin refresh. Current-use decisions require their owning authority, sequence/freshness/revocation policy and existing adopted formats; an offline declaration cannot know about a later unseen revocation. Missing authority input yields unverified/unknown or refusal in an authorizing consumer, never automatic authorization. No raw card/index is called a signed authorization merely because its repository commit was signed.

No actual key inventory is needed for this contract. Later population uses only public bytes already supplied by their owner through an admitted route; Keychain/vault list/describe/export access is not authorized here.

## 5. Explicit Pulse view/version

Propose one opt-in selector: pulse me --local-unsigned --view governance --card ABS --revision sha256:HEX --format json. It returns schema pulse-view/v5. It is a proposal, not a shipped invocation; no current binary is executed for this contract. Keep existing selectors and pulse-view/v1-v4 closed shapes unchanged. New successor cards and this view require their own Source implementation/adoption; old view decoders never silently consume v5 objects.

The view returns exactly the existing pinned-source/caller limitation metadata, self summary with kind/free role/responsibility, and governance: {state, owners, meta_keeper}. Exact current source metadata fields are carried unchanged from the owning query contract; the Source publishes the consolidated complete output table before code. state is declared when Product.governance is supplied and valid; undeclared when absent or from an explicitly supported legacy v3/v4 source. undeclared has owners=[] and meta_keeper=null, explicitly meaning not supplied, not no owners. Declared owners project only referenced principal ids/names/contacts/public key descriptors and per-descriptor declaration state. An owner's keys=[] means no public key supplied, never auto-generate or access a store. meta_keeper projects only its qualified member reference and declared summary when supplied; an unresolved external ancestor stays unresolved, with no fetch.

Every valid project agent caller in the explicitly selected own-product context can opt in to this same product governance projection. This grants no cross-product view, human caller impersonation or visibility widening. Existing caller matching, duplicate/ambiguous identity refusal and whole-card validation apply. A supplied malformed key/principal/ref rejects the whole new view even when it is not self's record; no partial trusted result. Existing explicitly selected input/path/UID/root/size bounds and no implicit fetch/write remain. No raw vault/private home paths are exposed. Default old projections need not acquire owner metadata.

Keep caller.cryptographically_verified=false, local-unsigned trust/limitation and unknown source freshness. Distinguish declared metadata, independently pinned intake, possession proof, chain/revocation verification and current authority. No new verified=true flag or pulse verify implementation is introduced. A signed caller-envelope extension, if later desired, needs its own version and source agreement; this view does not alter closed pulse-caller/v1.

## 6. Landing-card r3 docking

Current immutable landing r3:38204B/SHA256acd2c61f649676aa1f38709d285dd68c6a36a9a2b221ff9936d4bf3b4173a6d4. Owner A/B question2177B/SHA2564e91dd3dbc5e9d9a1d0b087eb515c30828915a276d1d58f4a1b9c71833a45511 remains unanswered. R3 is with envelope Source via Meta for its verdict of record; this contract does not replace that review or modify r3 in place.

A future agreed successor may reference an exact card snapshot/digest plus {principal,purpose=grant-authority,key_id} and canonical public-byte digest. In the SAME authenticated exchange that confirms the recipient encryption key, the recipient independently pins the issuer's complete canonical key or independently confirms its fingerprint against subsequently supplied exact bytes. Bind product, card revision+digest, owner principal, purpose, key id/public-byte digest, intended server/request and recipient encryption key. Confirm both directions. Card-carried public data does not authenticate itself. Missing/contradictory/wrong-owner/wrong-purpose data stops before code issue or field use.

Raw outer signature verification against that independently established issuer pin precedes decryption and all profile/server/code use. A valid attacker-encrypted, attacker-signed card is insufficient. Changing a card, list order or public key never replaces the protected pin. Replacement requires authenticated re-intake with the existing cancellation/continuity rules. Intermediate pinned-key verification remains ISSUER_PINNED_UNVERIFIED_CHAIN; no owner/root/delegation/revocation verification is inferred. R3's grant-authority Ed25519/P-256 author row, finite sealed profile and existing owner A/B gate remain unchanged. Actual Source feedback and bilateral re-agreement precede one future successor delta.

## 7. Paired acceptance and forbidden outcomes

These are agreed-check candidates for later Source implementation, all NOT_RUN. Each refusal must report its intended rule safely and leave no card/registry/pin/key/runtime side effect or secret/raw failed-input echo. Keep existing positive controls; rejecting all inputs is not success.

| Positive control | Required nearby refusal/invariant |
| --- | --- |
| Explicit valid v3.1/v4 conversion retains exact logical id, MXID, hierarchy and mechanical code; old missing kind becomes agent | Unknown kind, silent rename, dropped role code or changed old-reader verdict refuses |
| Human member points to a valid local principal, carries a free title and no agent runtime | Fabricated profile/model/hook/derived Matrix account or human-as-service shape refuses; human presence creates no query caller |
| Legacy nonconversational service keeps no-runtime branch | Default agent bucket cannot launch the service or synthesize an LLM profile |
| Two valid titles on the same responsibility retain identical mechanics | Title keeper, administrator or reviewer never grants the corresponding responsibility/launch rights |
| Two owners with distinct explicit key sets and empty-key owner are visible from their own product project contexts | First-owner/newest-key/A-or-B selection, duplicate principals or dangling/ambiguous refs refuse |
| Each typed public descriptor canonical-decodes and matches key_id+public_sha256 | Wrong length/curve, noncanonical encoding/trailing bits, unknown algorithm/encoding/purpose, mismatch or duplicate pair refuses |
| Valid identity-only BIP-340 descriptor projects as declared identity | The same valid key cannot satisfy grant-authority or an envelope authority-chain root/landing grant signer |
| Explicit station SPKI and owner SEC1 descriptors retain their distinct domains | Interchanging fingerprint/key_id formats, deriving private custody or a newest vault generation refuses |
| Valid admitted successor owner change keeps exact accepted snapshot evidence | Foreign-owner edit, self-appointed key replacement, stale pin or revoked key cannot become current authority |
| Governance absent in supported legacy source gives undeclared, empty owners and null meta_keeper | Absence cannot mean authenticated no-owner; malformed supplied governance cannot become absence/partial output |
| Same independently authenticated product/card/owner/purpose/key and recipient request pins issuer | Self-asserted card, wrong purpose/principal, transplanted intake, changed bytes under same key ref or valid attacker card refuses before decrypt/use |
| Explicit admitted source bounds and no-effect behavior hold on valid input | Input escape, network fetch, key-store access, private handle disclosure or side effect on rejection is forbidden |

Later checker qualification includes a bounded planted violation of each claimed instrument property with its expected refusal, followed by a nearby valid positive control; an unrelated crash or skipped plant is not evidence. This text has no executable result.

## 8. Result boundary and remaining Source work

Bilateral acceptance of this exact delta can complete the contract-only assignment after Meta accepts its delivery; independent Source review, complete consolidated v5/output tables, implementation, tests, signed publication and canonical adoption remain separate. The existing incomplete registry proposal's exact locator/custody/caller acceptance is not silently settled by this delta. No new board/runtime goal is created or original goal cleared. Existing current writer/custodian and owner decisions decide actual Source work through their admitted planning route.

After Pulse's exact-digest acceptance or bounded corrections, Meta receives this one candidate and precise remaining decisions before16:30Z. A request to implement needs its own admitted assignment; no ready field or public key creates that authority.
