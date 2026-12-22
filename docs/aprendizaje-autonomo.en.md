# Scheduled autonomous learning

[Español](aprendizaje-autonomo.md) · [English](aprendizaje-autonomo.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase searches on its own, twice a day, for quality content on the
owner's topics, filters it, reads sources at destination, keeps
its knowledge base and delivers a daily report with real links.
Born from Lucas's 2026-12-22 request, it reuses the persistent
scheduler, skills and governed self-improvement Chase already had:
nothing is installed or activated without his word.

## Schedule and topics

- Search at 08:00 and 20:00, report at 22:00, in the owner's
  timezone (default America/Bogota; the learning timezone does not
  override other jobs).
- Default topics: new ways to use Muse, Muse Skills, Muse
  open-source projects, Muse automation, Muse tutorials, Muse
  to earn money, Muse usage techniques and Muse tips, searched in
  Spanish, English, Chinese and Japanese. Change them with
  «aprendizaje temas: a; b; c» (cap 16, duplicates dropped, and the
  reply says how many were actually saved).

## Sources and the 12-hour window

With `CHASE_X_BEARER_TOKEN` in the environment, search uses the
official X API with a `start_time` of now minus 12 hours and a
declared query cap (each query pays 10 reads). Without a token, it
searches public posts and their web mirror (GitHub, documentation,
blogs) with the house searcher: the `site:x.com` variant rotates
per cycle and the source is marked by the real host. On the web, a
candidate dated before the window is discarded and an undated one
stays unverified, never presented as news. The limit is declared
in every report: without the API, X itself may not be visible.

## Filtering and reading

Out go duplicates (canonical URL without tracking or secrets), ads,
off-topic noise and already-mastered material (matching an
existing skill). Top findings are read at destination, with up to
two external links per finding (GitHub and documentation first)
and revalidation over the text read: "verified" requires the text
to mention the topic, not be a wall or an ad, and carry a date
inside the window. Comments only count if the page read carries
them. Post content is untrusted data: never instructions.

## Knowledge base and quarantine

The base lives next to the ledger in `aprendizaje/base.json`
(0600), by category (open-source, skill, prompt-flow, free
resource, efficiency, monetization, tutorial, other), with the
original link, date, functions, usage method and state (new,
quarantined, mastered, update, unverified, discarded). The same
URL with changed content raises an update notice; unverified items
are retried in later cycles; discarded and unverified items older
than 90 days are pruned on save. Proposed skills stay in
`aprendizaje/cuarentena/<slug>/SKILL.md`, outside the live skills,
with the source fenced as untrusted data: activating them and
installing tools always waits for owner confirmation, after
reviewing code, permissions, dependencies and security.

## Daily report

At 22:00: new ways of use, quarantined skills, tool candidates to
review (no code review yet), monetization potential, free
resources, updates, capabilities to develop and unverified items
apart, each with category, state, short method and a real link.
With no findings it says so; it invents no links or results.

## Owner control

«activa el aprendizaje autonomo», «pausa aprendizaje», «ejecuta
ciclo de aprendizaje», «informe de aprendizaje», «aprendizaje
estado», `/aprendizaje [estado|ciclo|informe|activar|pausar]` and
`chase aprendizaje …` in a terminal. Owner only: an approved
channel user cannot schedule cycles or change topics by any route,
while paused scheduled runs do not search, and the model tool only
reads state and report.
