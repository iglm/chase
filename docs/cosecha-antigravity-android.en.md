# Clean-room concept harvest: antigravity-android for Chase and ChaseOS

Date: 2026-12-24. Mission M-407. Project author: Lucas Mateo Tabares Franco.

Source reviewed: https://github.com/Yhoanes/antigravity-android. Its license is mixed and restrictive (non-commercial modifications with mandatory attribution over an Apache 2.0 base; GitHub reports `NOASSERTION`), so this harvest takes **general concepts only, written from scratch**: no code, text, images or assets were copied into Chase (MIT) or ChaseOS.

Harvested concepts: (1) a native lightweight host UI with no heavy embedded browser loaded at rest, measured RAM budgets; (2) native ARM64 execution without mandatory containers, Go-first for Chase; (3) signed on-demand add-ons and drivers only for present hardware, with visible licenses and rollback; (4) visible memory/latency telemetry measured on the person's device; (5) updates with backup, restore and one-tap rollback, secrets never in backups; (6) optional real-time voice, off at rest, visible recording indicator; (7) bounded parallel subagents with budgets and a separate verifier; (8) tiered execution policies, approval per sensitive action; (9) wake locks only while requested work runs, CPU sleep in the kernel roadmap.

Rejected: heavy reverse-engineering preloads, binary patches on third-party apps, privileged bridges by default, unverifiable model claims, any non-commercial code or assets, and unsigned catalogs.

Acceptance gates are tabulated in the Spanish document and mirrored machine-readably in `cosecha-antigravity-android.json` in the Chase repository.
