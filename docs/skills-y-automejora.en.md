# Chase skills and self-improvement

Chase is for any person and any trade; agriculture is one domain
among many. Everything new ships wired and documented: reachable in
ordinary words, in the catalog, in help, on the desktop and on every
channel, with GitHub updated and verified at destination.

## House skills

A skill is a folder with `SKILL.md` (frontmatter
`name`/`description`/`trigger`) plus a hash-signed `plasmid.json`
manifest. At rest only a one-line index per skill exists; the body
loads on demand when a message matches, inside the budget. The
embedded pack ships 16 skills: business accounting, notes and
contacts, price spreadsheets, verified web search, documents and
data, statistics and science, memory and RAG, commands and status,
Hermes self-improvement, field and farm, business and market,
education and study, programming, health information, home and daily
life, and editorial and DOI. Each declares ordinary-word examples and
honest limits. They install into `<brain>/skills/` without
overwriting owner edits.

## Hermes-style self-improvement, with brakes

A real cycle, not a declared one: observe → propose → test → approve
→ apply → curate → roll back.

1. **Observe.** Every failure and owner correction lands in a
   redacted append-only registry with a verifiable hash chain.
2. **Propose.** An improvement is born as a proposal with its origin
   case and test. Forbidden moves (loosening security, touching
   secrets, deleting memory or ledger, raising budget, unsigned
   installs, modifying the verifier, skipping approval) are born
   quarantined.
3. **Test.** Regression gate with named evidence: no passing test,
   declared quarantine.
4. **Approve.** Only with the owner's word, only from tested.
5. **Apply.** Installs the skill with plasmid manifest and a backup
   of the previous state.
6. **Curate.** Periodic curation: stale at 14 idle days, archived at
   30, every change declared and registered.
7. **Roll back.** Rollback by hash restores the backup or removes
   the skill, leaving a registry event.

Never a silent rewrite: no behavior changes without a registered
proposal, a test, approval and an event. `/status` and ordinary
words ("what have you learned", "what is quarantined") answer with
the registry's real report, not canned text.
