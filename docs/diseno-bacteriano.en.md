# Chase as a bacterium: applied bacterial design

Chase is becoming a bacterium: extremely useful and extremely small
(~36 MB measured RAM, ~12 MB binary, local tools at 0 tokens before
any model call). This guide separates pretty metaphor from verifiable
mechanism: each bacterial principle states what the bacterium does,
what concrete mechanism Chase has, and its real status. The new code
lives in `internal/microbe` (Go standard library, 0 tokens, tested).

| Bacterial principle | In the bacterium | In Chase | Status |
|---|---|---|---|
| Minimal genome | *Mycoplasma* lives on ~500 genes | Go stdlib core, no heavy dependencies; frequent work at 0 tokens | Available |
| Endospore | Dormant state that survives years and revives intact | `microbe.Sporulate/Germinate`: minimal checksummed state, no secrets, revives on another machine, rejects tampered copies | New (`internal/microbe`) |
| Plasmids + horizontal transfer | Useful genes pass between bacteria | Transferable skill packs (USB, repo, another instance) with a manifest | New: manifest + restriction |
| Restriction-modification | Enzymes cut unmarked foreign DNA | `microbe.AcceptPlasmid`: manifest hash + host capability allowlist; everything else is cut | New |
| Quorum sensing | Group action only past a signal threshold | `microbe.Quorum`: multi-instance decisions only with enough independent signals (standby promotion, copy coordination) | New |
| CRISPR | Immune memory: remembers invaders by signature | `microbe.CRISPR`: hashes of known-bad patterns, without storing harmful content | New |
| Chemotaxis | Climbs measured chemical gradients, no route planning | `microbe.Chemotaxis`: picks provider/route/source by net gradient (benefit − cost), deterministic | New |
| Binary fission | One cell splits into two identical ones | Portable USB clone: same config and brain on another machine | Available (v0.21.2) |
| Persister cells | A fraction sleeps and survives antibiotics | Standby instance that does not listen to Telegram but revives if the active one falls | Available (universal wiring) |
| Efflux pumps | Expel toxins from the cell | Privacy scanner expelling secrets before commit/export | Available (Phase A) |
| Biofilm | Protective layer attached to a surface | Persistent local index/cache over notes: protects and speeds up without re-reading everything | Available (incremental index) |
| Operons | Genes for one job switch on together | Tool groups activated together per task (fieldwork, trading, documents) | Available (modular skills) |
| Symbiosis / microbiome | Microbes do work the host cannot | The model is the host; Chase is the microbiome that computes, searches and verifies locally, passing only micro-tasks | Available (core philosophy) |
| Antibiotic resistance | Survives by switching metabolic routes | Provider/model fallback chain: if one filters or falls, the next continues and it is declared | Available |
| Sporulation under scarcity | When starving, sleeps and spends almost nothing | Hard token budget and offline mode: with no balance, deterministic work continues at 0 tokens | Available |
| Conjugation | Two bacteria pass material through a bridge | Encrypted delta sync between PC, Android, USB and server | Partial: transportable encrypted pack; automatic daemon pending |
| Mutation + selection | Variants compete; the working one stays | Strategy/prompt variants measured with a ledger, selected by real outcome | Proposal: not implemented, not claimed |
| Bioluminescence | Visible signal when quorum is reached | Visible status indicator (desktop/Telegram) only when something real changed | Available (status/health) |

## Rules bacterial design imposes on Chase

1. **Small by default.** Every new capability must fit the measured
   RAM/disk budget; if it needs gigabytes, that is the model, not
   Chase, and it is declared.
2. **Sleeping is surviving.** With no network, balance or model,
   Chase does not die: it sporulates (minimal verifiable state) and
   deterministic work continues at 0 tokens.
3. **Transfer with restriction.** No skill enters from another
   instance or repo without manifest, hash and allowed capabilities.
4. **Nobody decides on noise alone.** Decisions between copies
   require a quorum of independent signals.
5. **Threat memory without storing poison.** CRISPR stores
   signatures (hashes), not secrets or harmful content.
6. **Gradients, not habits.** Provider, route and source are chosen
   by measured net benefit (live price, latency, freshness).

## Real wiring (M-258)

Four mechanisms now run in real flows, deterministic and at
0 tokens, in plain language:

- **Endospore in chat:** "haz espora" (make a spore) stores the
  minimal revival state (instance, role, cerebro, configured
  model; never keys) in `spore.json` next to the ledger, with a
  SHA-256 checksum; "germina la espora" verifies it whole and a
  tampered copy is rejected, not half-revived
  (`internal/agent/microbe_answer.go`).
- **CRISPR at the safety gate:** every gate block teaches the
  immune memory the bad pattern's hash (persisted in
  `crispr-spacers.json`, hashes only); a reincidence phrased with
  extra words around it is recognised and refused even where the
  exact pattern would miss it.
- **Skill plasmids:** a skill folder arriving with `plasmid.json`
  loads only if its `SKILL.md` SHA-256 matches the manifest and
  every requested capability is on the host allowlist (never
  shell, sending, paying or secrets); cuts are declared in
  "estado bacteriano" (`internal/skills/plasmid.go`). No manifest
  means the owner's own local skill, loaded as always.
- **Chemotaxis in the fallback chain:** healthy endpoints attract
  and a cooling-down endpoint repels, so the healthy one climbs
  first; the offline reserve stays last (`internal/model`,
  `chemotaxisOrder`).
- **"estado bacteriano"** reports the real numbers: spore on disk
  or not, CRISPR signatures remembered, plasmids accepted/cut.

Declared overlaps: the quorum vote already wired is the swarm's
(`swarm.Quorum`, several agreeing subagents = decision) and the
signed chain lives in `internal/chainlog`; neither was duplicated.

Honest status: the above is implemented and tested; promoting a
standby copy by quorum is **not** wired yet (no automatic promotion
flow exists) and sporulation happens on chat order, not
automatically on shutdown. It reaches the user in the consolidated
release with regenerated installers, per the rule that every
change requires updated installers; until that version ships, it
does not arrive via `/update`.
