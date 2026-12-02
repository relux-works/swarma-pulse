# Haligward Pulse — Specification Snapshot (`.spec/`)

> Generated directly from published Axiloom `knowledge` nodes (`accepted`, `superseded`, `deprecated`, `retired`). Do not hand-edit; refresh via `make spec-sync` or `axiloom spec sync --commit`.

- **Project:** `Haligward Pulse` (`proj_xd5glidyhdre7dpgbkmv47uoum`)
- **Board Sequence (`board_seq`):** `445`
- **Published Nodes:** `27` (`49` epistemic edges)
- **Artifacts:** [SPEC-COMPILED.md](./SPEC-COMPILED.md) · [spec-graph.json](./spec-graph.json) · `./specs/<KEY>.md`

## Table of Contents & Status

| Key | Type | State | Support | Rev | Title |
|---|---|---|---|---|---|
| [AXIOM-001](./specs/AXIOM-001.md) | `axiom` | `accepted` | `supported` | r3 (`rev_242mwsvvj5zbkknackwp4x4mxq`) | AXIOM-001: Haligward Pulse — Desired Facts, Stable Seats & Explicit Authority Boundaries |
| [SPEC-002](./specs/SPEC-002.md) | `spec` | `accepted` | `supported` | r6 (`rev_sgz6l57dugnt6l5u5j3qgumq7m`) | SPEC-002: Product Cards, Stable Seats & Preservation Architecture |
| [SPEC-003](./specs/SPEC-003.md) | `spec` | `accepted` | `supported` | r5 (`rev_m2usfigmjqdy77aemmppgmzjj4`) | SPEC-003: Product-Card v3.1 Source Reader & Explicit Compatibility |
| [SPEC-004](./specs/SPEC-004.md) | `spec` | `accepted` | `supported` | r5 (`rev_qo7oupeecjrxuxp2ohcq3a57ju`) | SPEC-004: Closed product-card/v4 Format & Admission Premises |
| [SPEC-005](./specs/SPEC-005.md) | `spec` | `accepted` | `supported` | r5 (`rev_6uewqwihdwurfkzkblelgxy4ee`) | SPEC-005: Read-Only Card Validator, Rooted Layout & Deterministic Diagnostics |
| [SPEC-006](./specs/SPEC-006.md) | `spec` | `accepted` | `supported` | r5 (`rev_57huhpyapfs6yl56edv2k3up44`) | SPEC-006: Explicit v3-to-v4 Conversion & Atomic Destination Publication |
| [SPEC-007](./specs/SPEC-007.md) | `spec` | `accepted` | `supported` | r5 (`rev_wtmoqlzxmtv2lzmqqnxs44gjzm`) | SPEC-007: Read-Only Pilot Change Checker & Exact Byte-for-Byte Rollback Verification |
| [SPEC-008](./specs/SPEC-008.md) | `spec` | `accepted` | `supported` | r5 (`rev_pzgp535pjk6xzandyp43yhqsry`) | SPEC-008: Explicit Local Unsigned Self Query & Trusted Input Custody |
| [SPEC-009](./specs/SPEC-009.md) | `spec` | `accepted` | `supported` | r5 (`rev_brcx3eeyxbaufpt55wylpb445y`) | SPEC-009: Legacy Declared Self Environment & Launch-Coordinate Boundary |
| [SPEC-010](./specs/SPEC-010.md) | `spec` | `accepted` | `supported` | r5 (`rev_nul5acsosbxeoflcgqwwdi6acu`) | SPEC-010: Company Inventory (company-card/v1) & Explicit Pinned-Source Discovery |
| [SPEC-011](./specs/SPEC-011.md) | `spec` | `accepted` | `supported` | r5 (`rev_h7aj5juf2xppm6epg5dk6qdovm`) | SPEC-011: Caller-Relative One-Card Hierarchy (pulse-view/v3) & External-Parent Boundaries |
| [SPEC-012](./specs/SPEC-012.md) | `spec` | `accepted` | `supported` | r5 (`rev_uz4zj7mfq7pfqwcu2yf2detmhm`) | SPEC-012: Optional Paired Room Metadata & Declaration Preservation |
| [SPEC-013](./specs/SPEC-013.md) | `spec` | `accepted` | `supported` | r5 (`rev_ky363c7tm2gcyd6gsctnxmfuke`) | SPEC-013: Declared Directed DM Descriptors & Exact Room Routes (pulse-view/v4) |
| [SPEC-014](./specs/SPEC-014.md) | `spec` | `accepted` | `supported` | r5 (`rev_i2jhe76rqz3uoyjmpbjwtpixl4`) | SPEC-014: Canonical Public-Key Descriptors & Key-Purpose Separation |
| [SPEC-015](./specs/SPEC-015.md) | `spec` | `accepted` | `supported` | r5 (`rev_h2tw5y6ra6ex2fclw7quyrvewu`) | SPEC-015: Product-Card v5 Human Membership & Declared Governance (pulse-view/v5) |
| [SPEC-016](./specs/SPEC-016.md) | `spec` | `accepted` | `supported` | r5 (`rev_cuhu5j7dzwnwmfbzzisiwdst7q`) | SPEC-016: Product-Card v5 Self & Bounded Target Environment Projections (pulse-view/v6, v7) |
| [SPEC-017](./specs/SPEC-017.md) | `spec` | `accepted` | `supported` | r5 (`rev_knafiqb575yft2j7ukvdsxbtwa`) | SPEC-017: Full DNS & Compact Messaging Naming Contract and Deferred Resolver |
| [SPEC-018](./specs/SPEC-018.md) | `spec` | `accepted` | `supported` | r5 (`rev_ilxyqa5aaqb4sq7mr4uvnzeeki`) | SPEC-018: Deferred Product Host, Public Identity-Key Registry & Cross-Operator Custody |
| [SPEC-019](./specs/SPEC-019.md) | `spec` | `accepted` | `supported` | r5 (`rev_aal7k5ydok4zslqjql2cjkwq24`) | SPEC-019: Historical Signed-Caller Successor & Protected Source/Visibility Contract |
| [SPEC-020](./specs/SPEC-020.md) | `spec` | `accepted` | `supported` | r5 (`rev_i24t67ithfxerxb5uu3ok6qlvu`) | SPEC-020: Deferred Messaging/Launcher Integration & Per-Member Migration Gates |
| [SPEC-021](./specs/SPEC-021.md) | `spec` | `accepted` | `supported` | r5 (`rev_slzf5xuefh6r7eux6z7gmrvmce`) | SPEC-021: Skill Distribution, Reproducible Build Attribution & External Scratch Discipline |
| [REG-001](./specs/REG-001.md) | `registry` | `accepted` | `supported` | r5 (`rev_6a4lrrvn3ki2wdgeewaybnl3oy`) | REG-001: Closed Rule Registry, Open Inputs & Implementation/Adoption Boundary Register |
| [CONF-001](./specs/CONF-001.md) | `conformance` | `accepted` | `supported` | r5 (`rev_ehsghf2eeamif7zokswa4syqhy`) | CONF-001: V3/V4 Product-Card Conformance Corpus & Refusal Oracles |
| [CONF-002](./specs/CONF-002.md) | `conformance` | `accepted` | `supported` | r3 (`rev_5ey6iniaczxgr46zdw7hnvgldy`) | CONF-002: Conversion, Atomic Publication & Pilot Change-Check Conformance Suite |
| [CONF-003](./specs/CONF-003.md) | `conformance` | `accepted` | `supported` | r3 (`rev_74okc5xi4hoiyzlmejssn5fofu`) | CONF-003: Pulse Local Query, Environment, Discovery, Hierarchy & Routes Conformance Suite |
| [CONF-004](./specs/CONF-004.md) | `conformance` | `accepted` | `supported` | r3 (`rev_lvrcdb52yxghydd4dhgksf256i`) | CONF-004: Product-Card v5 Public Keys, Governance & Bounded Environment Conformance Suite |
| [CONF-005](./specs/CONF-005.md) | `conformance` | `accepted` | `supported` | r3 (`rev_fxcdyuo2jjy3qcwz5agodheq5u`) | CONF-005: Naming Vectors, Static Capability Admission & Build-Qualification Conformance Suite |
