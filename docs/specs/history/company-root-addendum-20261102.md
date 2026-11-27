# Additive company root and local card coordinate contract

2026-11-02. Exact additive delta to accepted Pulse discovery candidate02, SHA256 aab78e0bfb364c328d0227597394f3fe9899da2bcda46bb443477c0dfe5e41d1. That accepted artifact remains immutable. All clauses outside the two changes below retain their acceptance and meaning. This document changes no product-v3 semantics, remote inventory, trust authority, grants, launches or custody.

## 1. Explicit company root

For company-card/v1 members the parent key remains required. Only the unique designated company.keeper member may set parent:null; this explicitly declares the company root and terminates its superior traversal. A second member declaring parent:null, null on a member other than the designated company.keeper, or an omitted parent refuses card_invalid. Other company members, whatever their existing role (keeper included), have a nonempty string parent resolving to a local member or an explicitly declared external_members alias; a dangling undeclared string or local cycle refuses card_invalid. The designated keeper may instead retain a valid external string parent: that remains an unresolved parent boundary with partial hierarchy, never a fabricated null root. This grants no authentication, permission or root-of-trust meaning. Product-card/v3 still rejects null parents under its unchanged validator.

## 2. Local company product card coordinates

Replace only section5's requirement that product-card.yaml be directly under host.path. For host:{kind:local,path:RELATIVE}, card.path may identify product-card.yaml directly under the normalized host path OR within a relative subdirectory beneath it. Both locators retain the company card directory as their base. The normalized card path must be a strict component-contained descendant of the normalized host root, with exact leaf product-card.yaml. Use component containment after normalization, not a textual path-prefix comparison. Host and card locators keep the accepted relative-path syntax rules.

The primary card, manifest and every supplied additional source still lie inside the explicit admitted --root, with existing owner/UID/regular-file/bounded-read/no-symlink component checks unchanged. Inventory does not open an unsupplied card or inspect its host. A supplied local source must still equal the normalized declared card path and product id, and match the query-owned exact content pin. Company card.revision remains optional; when present it must match that same query pin. A product's internal locators keep that product card's own directory as their base. No card is relocated or rewritten to change its coordinates.

Remote host/card inventory remains opaque: only relative locator syntax is checked, no local filesystem reinterpretation or remote access; a supplied remote entry still refuses remote_source_unsupported.

## 3. Paired documentary expectations

These are contract fixtures, not executable PASS claims.

| Valid control | Forbidden neighbor and intended refusal |
| --- | --- |
| Single designated company keeper with explicit parent:null; another company member with role keeper and parent naming that company keeper | Omitted parent, second member declaring parent:null, null on a member other than the designated company.keeper, dangling undeclared parent or company local cycle: card_invalid. |
| Company keeper with a declared external string alias | Unresolved alias remains external_unresolved/partial, rather than becoming a null root. |
| Existing valid product-v3 keeper external parent | Product-v3 null parent still refuses card_invalid. |
| host ../swarma-host; card ../swarma-host/product-card.yaml | Same host; card ../swarma-host-other/product-card.yaml or ../outside/product-card.yaml: input_path. |
| Same host; card ../swarma-host/product-card/product-card.yaml | Normalize a .. escape outside that host, host root itself, wrong leaf, absolute/tilde/URI/drive/control locator: input_path. |
| Actual supplied source equals the declared contained path and query pin | Supplied path disagreement: source_reference_mismatch; mismatching well-formed content pin: source_digest. |
| Real nonsymlink owner-held supplied file inside admitted read root | A symlink component refuses input_trust; read-root escape refuses input_path, before opening a disallowed destination. |
| Company revision omitted or exactly equal to the current query pin | Present company pin disagreement: source_digest; no alternate source selection or input write. |

The source implementation adds matching positive and negative controls before readiness. The integrated solution still requires independent review binding its exact head and the existing signed delivery gates; this additive acceptance does not attest runtime observations or perform live effects.
