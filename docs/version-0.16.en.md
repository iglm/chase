# Chase 0.16 — Legitimate web reading, audited

Author: Lucas Mateo Tabares Franco · MIT License

On 2026-12-19 Lucas approved a legitimate-web-reading audit
after rejecting a post promoting an anti-bot evasion browser:
Chase does not disguise itself, rotate identity or fingerprint,
or evade verifications. Instead it reads the web coherently,
politely and through official routes, and when a site says no,
it says so plainly and offers to open the link for the user.

## Measured audit, same sites before and after

Ten real public pages Lucas uses or Chase actually reads, two
rounds, from the same machine: Chase's GitHub, his
lucasmateo.cloud page, Spanish Wikipedia, A Tour of Go, Zenodo,
Federación Nacional de Cafeteros, an X link, ICA, Agronet and
OpenAlex.

- Before: 4 of 10 read in each round, about 57 seconds per
  round. Transient network cuts (EOF, TLS) failed with no
  retry, and the second round hit every site again.
- After: 7 of 10 in the first round and 8 of 10 in the second,
  25 seconds for the second round, with already-read pages
  served from cache in 0 ms without hitting the site again.
- Measurement honesty: the measuring machine's network is
  unstable and part of the gain comes from retrying a transient
  cut once; Agronet did not answer from that network and
  OpenAlex blocked with HTTP 403, declared without forcing it.

## What changed

- Coherent presentation: one User-Agent with Chase's real
  version and one es-CO Accept-Language on every permitted
  request. Chase/0.5 and Chase/0.6 used to coexist.
- Bounded cache with a 10-minute expiry and a 64-page cap: the
  same page is not hit twice within a few minutes, saving
  network, time and repeated synthesis.
- Per-domain politeness on single reads too: at most one
  request in flight per host and a minimum 350 ms pause between
  starts against the same site.
- Backoff on limits: 429/503 retry once honoring Retry-After
  capped at 3 seconds; a transient network cut retries once. A
  403 is never insisted on.
- Official routes when the page blocks: the public Wikipedia,
  GitHub, Zenodo or Crossref API depending on the link,
  declaring it was read through the official API.
- Honest error when no legitimate route exists: the block is
  declared and opening the link is offered. Never a disguise,
  never evasion.

New tests for cache, backoff, honest error, official route and
coherent presentation, race detector green.
