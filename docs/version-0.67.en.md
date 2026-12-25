# Chase 0.67 — Evidence guardians (M-556/M-560)

Author: Lucas Mateo Tabares Franco · MIT License

Own Go package `internal/guardianes`, deterministic, 0 tokens, no network and no credentials, with the `/guardianes` command in the central registry (35 commands): lease heartbeat with formal unknown state and bounded idempotent retry; evidence gate requiring artifact at destination, exit-0 command, tests and an independent verifier, with a planted bad canary rejected in tests; judge against the real execution log; QA rounds where regression blocks delivery; permission guard where sensitive verbs always need the owner's explicit word per piece and never auto-approve, with rollback required for destructive actions; quota with declared freshness and 20%/5% alerts; active learning with named unknowns and persistence only on owner confirmation.

Harvested as rewritten concepts with credit, zero third-party code: muse-active-learning, no-bluff-muse-skills, Alex ACT ONE, myths-labs/muse, muse-agent-operations-kit, sparkguard (MIT) and metacog (Apache-2.0). Rejected for installation: muse-guardian and MuseBridge (no license; the former also promises auto-allowing approvals, against per-piece brakes) and usage (AGPL-3.0, idea only, never linked into MIT Chase). None of the ten was installed or executed.

Full v0.67 installers: Linux, Windows, macOS, Termux, Android APK and portable USB with SHA-256, plus the ChaseOS v0.67-debian ISO. Old releases deleted keeping current and rollback.
