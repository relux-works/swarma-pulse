# Haligward Pulse (`haligward-pulse`) — Workspace Instructions

- **Axiloom Board:** `Archon Pulse` (current historical slug `archon-pulse`, `proj_xd5glidyhdre7dpgbkmv47uoum`), bound via local `.axiloom.json` (gitignored); the product is now Haligward Pulse.
- **Lead Role Profile:** `tech-lead (ap-role-tech-lead)` supervised under `haligward-sanctuary` (compatibility `archon-sanctuary`; see `LAUNCH.md` for launch runbook).
- **Orientation:** Run `axiloom guide --with-status`, `axiloom validate --strict`, and `haligward-sanctuary guide` (compatibility `archon-sanctuary guide`) at session start.
- **Go verification:** Offload heavy Go test, race, and vet suites (`go test -race -count=1 ./...`) to `work-mac` over SSH using a private `0700` `TMPDIR` under `$HOME/Library/Caches` so Pulse's strict non-symlink/no-group-write ancestry checks pass.
- **Scope:** Cryptographic agent presence, cardv4/cardpublish, and fleet liveness telemetry.
