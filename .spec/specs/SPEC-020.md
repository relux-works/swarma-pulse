# SPEC-020: Deferred Messaging/Launcher Integration & Per-Member Migration Gates

<!-- axiloom-spec-sync: key=SPEC-020 type=spec state=accepted rev_no=5 rev_id=rev_i24t67ithfxerxb5uu3ok6qlvu -->

> **Key:** `SPEC-020` · **Type:** `spec` · **State:** `accepted` · **Support:** `supported` · **Revision:** `r5` (`rev_i24t67ithfxerxb5uu3ok6qlvu`)
> **Grounded On:** [SPEC-002](./SPEC-002.md), [SPEC-007](./SPEC-007.md), [SPEC-017](./SPEC-017.md)
> **Supports:** [REG-001](./REG-001.md)

## 1. Abstract, Scope & Non-Goals

This specification defines the abstract external integration contract and per-member seven-stage migration state machine governing live transitions of conversational agents and sessionless services from legacy messaging bindings onto a new messaging domain/connection, while preserving logical member seats, prior work history, single-active-consumer custody, and reversible rollback.

### Scope
- Abstract integration interfaces between Haligward Pulse descriptors and two external subsystems (both explicitly **Out of Scope**): the External Messaging Transport / Onboarding Adapter and the External Supervised Session Host / Runtime Launcher.
- Complete 7-stage per-member migration FSM (`Prepared -> Registered -> Provisioned -> Qualified -> Cut over -> Proven -> Retired from active use`) for both conversational members and sessionless services.
- Inventory accounting discipline (`migrated`, `planned/parked`, `foreign-adoption-pending`, `blocked`), shared-room federation transition rules, and failure/rollback custody invariants.

### Non-Goals & Out-of-Scope Subsystem Boundaries
- **Implementation & Live Qualification Status (`open`):** External messaging adapter integration and live per-member migration are **not enacted or qualified** by Haligward Pulse (`maturity: prose`). No live registration, room change, credential access, or session start is performed by Pulse.
- **External Messaging Transport & Onboarding Adapter (Out of Scope)** (e.g., Matrix homeserver and A2A messaging CLI/bridge): owns named connection isolation, secure bootstrap registration, room provisioning/JOINs, selector installation, inbox durability, and agent-card publication.
- **External Supervised Session Host & Runtime Launcher (Out of Scope)** (e.g., Haligward Sanctuary or agent runtime launcher): owns profile installation/locks, single-active-consumer custody, idle wake, resumed inbox dispatch, and runtime enforcement of `service_session_forbidden`.
- **External Secret Store & Bootstrap Credential Provisioner (Out of Scope)** (e.g., OS Keychain or hardware KMS): holds registration tokens and messaging bearer tokens; agents MUST NEVER read raw bootstrap token values or substitute human credentials.

## 2. Terminology & Numbered Rule Inventory

The key words "MUST", "MUST NOT", "REQUIRED", "SHALL", "SHALL NOT", "SHOULD", "SHOULD NOT", "RECOMMENDED", "MAY", and "OPTIONAL" in this document are to be interpreted as described in BCP 14 (RFC 2119 and RFC 8174).

| Rule ID | State | Normative Requirement |
| --- | --- | --- |
| `HP-MIG-001` | `decided` | Migration operational state (`Prepared` through `Retired`), rollout ledgers, and per-member qualification receipts MUST live exclusively in external native operational tracking systems, NEVER inside `product-card.yaml`. |
| `HP-MIG-002` | `decided` | Every inventoried identity MUST be explicitly accounted for as `migrated`, `planned/parked`, `foreign-adoption-pending`, or `blocked` (with named owner and dependency); partial migration MUST NOT be collapsed into a blanket "all migrated" claim, and parked members MUST remain parked without being started. |
| `HP-MIG-003` | `decided` | Registration MUST use ONLY the target's explicitly named connection and admitted secure bootstrap credential reference; human access tokens/passwords MUST NEVER be substituted, and an ambiguous or failed registration MUST halt that member's step without blind retry, journal deletion, speculative fallback naming, or old-account mutation. |
| `HP-MIG-004` | `decided` | Cutover MUST enforce single-active-consumer custody: at the member custodian's safe point, stop ONLY that member's old owned consumer and preserve its checkpoint BEFORE activating the target consumer and applying the reviewed per-member card delta (`SPEC-007`). Both old and new consumers MUST NEVER be active simultaneously, and NO foreign or peer session MAY be stopped. |
| `HP-MIG-005` | `decided` | Conversational member proof (`Proven`) MUST verify end-to-end: addressed peer event -> durable target inbox -> eligible idle wake -> resumed member read -> attributable reply in original topic, PLUS ordinary required owner-MXID message delivery (where required by admitted conversational policy), single active consumer, exact room IDs, and pinned target connection. |
| `HP-MIG-006` | `decided` | Sessionless service migration MUST enforce `service_session_forbidden` on any conversational launcher invocation, MUST retain `subscriptions: {required: [], self: []}` unless overridden by `selector_policy_ref` (NEVER inheriting conversational owner selectors or agent hooks), and MUST prove durable owned-runner handling and attributable result/health readback rather than conversational idle wake. |
| `HP-MIG-007` | `decided` | Post-cutover rollback MUST stop ONLY the new owned consumer first, restore the exact prior binding/card bytes (`SPEC-007`) and checkpoint, re-verify delivery on the old path, and record partial remote effects honestly WITHOUT deleting remote accounts or copying cross-server sync cursors, mailbox receipts, or leases. |
| `HP-MIG-008` | `decided` | Product default binding (`product.default_binding`) MUST NOT switch until every member relying on it has an explicit reviewed binding; room IDs/aliases MUST update independently of account domains (NEVER via global string search-and-replace over YAML or runtime state); shared cross-operator rooms MUST join by federation without assuming foreign membership or power changes. |
| `HP-MIG-009` | `open` | Live execution of all seven migration stages, external messaging onboarding adapter support for new tuples, host bootstrap token provisioning, and external launcher enforcement of `service_session_forbidden` remain open external prerequisites. |

## 3. State Machine, Three-Valued Verdict Semantics & Data Model

### Seven-Stage Per-Member Migration FSM (External Operational Ledger)
```mermaid
stateDiagram-v2
  [*] --> Prepared
  Prepared --> Registered: secure bootstrap registration verified (N/A for non-chat service)
  Registered --> Prepared: rejected / ambiguous (old path preserved; no blind retry)
  Registered --> Provisioned: allowlisted rooms joined & selectors read back
  Provisioned --> Qualified: target inbox/runner staged (no dual live session)
  Qualified --> CutOver: safe point; stop old consumer -> start target -> apply card delta
  CutOver --> Proven: conversational wake/reply OR service durable result/health verified
  CutOver --> Prepared: rollback (stop new consumer -> restore exact prior bytes/checkpoint)
  Proven --> RetiredFromActiveUse: old consumer inactive, refs updated, old account preserved
```

### Conversational vs. Sessionless Service Stage Evidence
| Stage | Conversational Member Evidence | Sessionless Service Evidence |
| --- | --- | --- |
| `1. Prepared` | Old identity/binding/card rev, continuation refs, consumer owner, room/selector map, rollback record, single-live telemetry confirmed | Service owner, `service_contract_ref`, old runner/checkpoint, allowlisted project rooms, explicit selector policy (`[]` baseline), rollback record |
| `2. Registered` | Reserved target account created via secure route; full MXID + endpoint verified; distinguish `no-attempt` / `rejected` / `ambiguous` / `partial-storage` / `ready` | Chat service: exact reserved service account via secure route. Parent-native service: explicit `not-applicable` record (no account created) |
| `3. Provisioned` | Join target replacement rooms + federated shared rooms via authorized invites; install & read back `required` (including required owner MXIDs) & `self` selectors; zero Spaces/global rooms | Chat service: join allowlisted rooms ONLY; read back `required: []`, `self: []` (or explicit `selector_policy_ref`); zero owner/global defaults. Parent-native: verify native result interface |
| `4. Qualified` | Stage target membership, sender/address resolution, inbox durability, and launcher/hook/card handoff WITHOUT starting a second live session | Stage target runner config and health/result interface WITHOUT starting a second publisher or creating conversational hooks/profile |
| `5. Cut over` | Stop old consumer -> save checkpoint -> activate target consumer/profile -> apply reviewed per-member card delta (`SPEC-007`) | At durable checkpoint, stop old owned runner -> start new owned runner via service contract -> apply reviewed per-member card delta |
| `6. Proven` | Addressed peer event -> durable inbox -> idle wake -> resumed read -> attributable reply in topic + required owner message + 1 active consumer | Expected event/request handled durably with attributable result/health readback on target route + verified actual empty/policy selectors |
| `7. Retired from active use` | Announce mapping, update callers/cards, confirm zero active old dependency; preserve old account/rooms/state with hooks/consumer inactive (no deletion) | Confirm old runner inactive, new route proven, zero active old dependency, preserved old account/state (no deletion, no conversational hooks) |

### Verdict Semantics
- `Admit`: Every precondition and stage gate passes with verifiable operational readback from the external subsystem.
- `Refuse`: Missing bootstrap token, tuple/MXID/connection mismatch, ambiguous registration, dual active consumer, account-class conflict, implicit owner selector on a service, or `service_session_forbidden` halts migration cleanly while preserving prior working custody.
- `Close`: `planned/parked`, `foreign-adoption-pending`, `blocked`, and non-chat service `not-applicable` stages remain explicit pending/bounded dispositions.

## 4. Wire / CLI / Config / Registry Contract

### Abstract External Integration Interface Contract (Out of Scope)
| Integration Boundary | Required External Contract (Non-Normative Subsystems: Messaging Bridge, Session Host) |
| --- | --- |
| Identity & Onboarding Descriptor | Versioned descriptor carrying `(descriptor_schema, card_revision, card_sha256, qualified_member_key, naming_tuple, full_mxid, named_connection, audience_rooms, admission_refs)`; MUST reject tuple/MXID/connection mismatch before side effects. |
| Named Connection Isolation | Target named connection pins `(homeserver, server_name, credential_store)` independently of runtime profiles; changing one member's connection MUST NOT mutate any other running member. |
| Room Provisioning & Federation | Missing rooms MUST NOT trigger implicit auto-creation; shared federated rooms retain exact room IDs and join by federation without silent alias retargeting. |
| Notification & Wake Handoff | External session host propagates `(connection, full_mxid)` into hooks/bindings; busy delivery MUST NOT interrupt an active human draft. |
| Service Launch Guard | Passing any `role: service` / `responsibility: service` seat to a conversational agent launcher MUST refuse `service_session_forbidden` BEFORE hooks, session writes, or model invocation. |

## 5. Honest Threat Model, Security & Access Control Invariants

- **Zero Credential Leakage:** Registration tokens and human credentials MUST stay inside the External Secret Store (Out of Scope); agents never print, read raw values of, or transfer bootstrap tokens.
- **No Account Takeover on Name Collision:** An already-existing messaging account without locally held admitted custody is an ownership conflict (`Refuse`), NEVER an invitation to reuse or take over.
- **No Cross-Server State Cloning:** Copying sync cursors, mailbox receipts, or session leases across homeservers corrupts ordering and fabricates receipts; pending old mail drains under the old account and new handoffs reference it explicitly.
- **No Unilateral Foreign Mutation:** Cross-operator members migrate solely under their owning operator's explicit acceptance; no membership, power, or deletion action is inferred on a peer operator's side.

## 6. Conformance Matrix, Vector Suites & Mutation/Race Gates

| Migration Contract | Conformance Evidence | Disposition |
| --- | --- | --- |
| Desired-card pilot delta & byte-exact rollback (`HP-MIG-001`, `HP-MIG-007`) | `CONF-001`, `CONF-002` (`card-v4-check-change`, `SPEC-007`) | Implemented & verified (`vectors`) for desired card snapshots only |
| Service zero-selector & runtime-none static checks (`HP-MIG-006`) | `CONF-001`, `CONF-004` (`services-v4.json`, `reject-service-owner-selector.json`, `reject-service-model.json`) | Implemented & verified (`vectors`) for card validation only |
| Runtime `service_session_forbidden` launcher control (`HP-MIG-006`) | `docs/fixtures/v4/full/operation-cases.json` | `open` — requires External Session Host / Launcher integration test |
| Live 7-stage registration, wake/reply, and rollback (`HP-MIG-003`–`005`, `HP-MIG-009`) | External operational qualification | `open` (`prose`) — requires external messaging adapter, bootstrap token, and custodian runbook |
