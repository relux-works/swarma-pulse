# Haligward Pulse knowledge DAG

Axiloom project `proj_xd5glidyhdre7dpgbkmv47uoum` holds the source contracts
and their epistemic dependencies. The pinned 2026-11-27 audit snapshot in
`knowledge-dag.json` records the project under its historical slug `archon-pulse`
and remains unchanged. Each derived node has a six-section rule inventory, explicit maturity
and implementation disposition, exact source hashes, and complete source blobs.
The [machine-readable index](knowledge-dag.json) pins every accepted revision.

Acceptance records the stated contract and its limits. Historical proposal records
do not enact their deferred APIs, tentative schema versions or operational powers.
`vectors` means bounded source/fixture evidence; no node claims independent dual
implementation or live adoption from this repository audit.

| Key | Contract | Maturity | Disposition |
| --- | --- | --- | --- |
| AXIOM-001 | Archon Pulse: desired facts, stable seats and explicit authority boundaries | prose | foundational |
| SPEC-002 | Product cards, stable seats and preservation architecture | prose | mixed design and implemented subsets |
| SPEC-003 | V3.1 source reader and explicit compatibility | vectors | implemented |
| SPEC-004 | Complete closed product-card/v4 format and admission premises | vectors | implemented |
| CONF-001 | Versioned conformance corpus and refusal oracles | vectors | implemented v4 vectors; signed-caller vectors are illustrative |
| SPEC-005 | Read-only validation, rooted layout and deterministic diagnostics | vectors | implemented |
| SPEC-006 | Explicit conversion and atomic publication | vectors | implemented |
| SPEC-007 | Read-only pilot delta and exact rollback verification | vectors | implemented |
| SPEC-008 | Explicit local unsigned self query and trusted input custody | vectors | implemented |
| SPEC-009 | Legacy declared self environment and launch-coordinate boundary | vectors | implemented |
| SPEC-010 | Company inventory and explicit pinned-source discovery | vectors | implemented |
| SPEC-011 | Caller-relative hierarchy and external-parent boundaries | vectors | implemented |
| SPEC-012 | Paired room metadata and declaration preservation | vectors | implemented |
| SPEC-013 | Declared directed DM descriptors and exact room routes | vectors | implemented |
| SPEC-014 | Canonical declared public descriptors and key-purpose separation | vectors | implemented public point validation only |
| SPEC-015 | Product-card/v5 human membership and declared governance | vectors | implemented |
| SPEC-016 | V5 self and bounded target environment projections | vectors | implemented reader; actual adoption separate |
| SPEC-017 | Owner naming decision and deferred compact resolver | prose | owner-selected naming; successor resolver unimplemented |
| SPEC-018 | Deferred host, identity-key registry and cross-operator custody | prose | proposal; verifier and shared trust policy unimplemented |
| SPEC-019 | Historical signed-caller successor and protected source/visibility inputs | prose | historical accepted design; unimplemented; tentative v5 superseded |
| SPEC-020 | Deferred a2a/launcher integration and per-member migration gates | prose | external integration and real migration not qualified by this audit |
| SPEC-021 | Skill distribution, build attribution and external scratch discipline | vectors | implemented skill; live consumer adoption separate |
| REG-001 | Open inputs and honest implementation/adoption boundary register | prose | maintained dependency register |

```mermaid
graph TD
  root["AXIOM-001: root"]
  architecture["SPEC-002: architecture"]
  root --> architecture
  legacy["SPEC-003: legacy"]
  architecture --> legacy
  v4["SPEC-004: v4"]
  legacy --> v4
  vectors["CONF-001: vectors"]
  v4 --> vectors
  validator["SPEC-005: validator"]
  v4 --> validator
  vectors --> validator
  converter["SPEC-006: converter"]
  validator --> converter
  change["SPEC-007: change"]
  converter --> change
  self["SPEC-008: self"]
  validator --> self
  environment["SPEC-009: environment"]
  self --> environment
  discovery["SPEC-010: discovery"]
  environment --> discovery
  hierarchy["SPEC-011: hierarchy"]
  self --> hierarchy
  discovery --> hierarchy
  rooms["SPEC-012: rooms"]
  v4 --> rooms
  routes["SPEC-013: routes"]
  hierarchy --> routes
  rooms --> routes
  publickeys["SPEC-014: publickeys"]
  v4 --> publickeys
  governance["SPEC-015: governance"]
  v4 --> governance
  publickeys --> governance
  envv5["SPEC-016: envv5"]
  governance --> envv5
  environment --> envv5
  naming["SPEC-017: naming"]
  architecture --> naming
  hostkeys["SPEC-018: hostkeys"]
  architecture --> hostkeys
  naming --> hostkeys
  signed["SPEC-019: signed"]
  hostkeys --> signed
  self --> signed
  migration["SPEC-020: migration"]
  architecture --> migration
  naming --> migration
  change --> migration
  build["SPEC-021: build"]
  self --> build
  open["REG-001: open"]
  signed --> open
  migration --> open
  envv5 --> open
  build --> open
```

Full documents remain in their current source paths or the provenance-pinned
[historical archive](history/README.md). The conformance record includes the v4
vector coverage and refusal oracles; the open-input register retains unresolved
authority, namespace, custody, migration and actual-use prerequisites.
