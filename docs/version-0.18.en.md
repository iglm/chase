# Chase 0.18 — Search is analyzed, never dumped raw on the owner

Author: Lucas Mateo Tabares Franco · MIT License

Real failure evidenced by Lucas on 2026-12-19 at 02:07 Bogota
time: he asked "para que putas sirve entonces freebsd" and
Chase answered with a raw list of five irrelevant links from
2008 to 2025 containing the profanity, without answering what
FreeBSD is for, closing by asking whether to open one or
filter by city. Instead of analyzing web search with AI to
give him an answer, Chase sent him the raw search and put all
the work on him.

Root cause, verified in code, was triple: the profanity word
sat in the escorts detector, so a factual question with an
intensifier filler was classified as an adult request before
conversation; the web query kept the profanity and poisoned
results; and the web route delivered the raw link list with
no synthesis.

Fix: filler profanity is never an adult request, while real
adult requests still enter with no own censorship and hard
limits stay intact. The web query is cleaned keeping intent.
Relevance filtering requires touching the topic and discards
profanity-only matches: on Lucas's exact evidence, 5 of 5
irrelevant results entered the answer before and 0 after.
Every web route synthesizes a direct answer with cited
sources, using the configured model when there is one or
local extractive analysis when there is not, declaring the
missing model and offering `chase setup`. The raw dump remains
only for the explicit "sources only" request, and the price
comparison keeps its deterministic 0-token analysis.

Permanent tests cover Lucas's exact phrase and profanity
variants, clean queries, relevance on his evidence, synthesis
with and without a model, and the full suite and static
analysis pass green. Published on every platform and the
server, per the permanent rule since 0.11.

Full Spanish note: [version-0.18.md](version-0.18.md).

Second evidence at 02:24: the same question forwarded via
Telegram made Chase search the forwarded-content wrapper first
and then "escorts directorio Colombia". Framed forwarded
content is data, never the owner's instruction: deterministic
search and adult routes only look outside the frame, and no
query ever carries the wrapper.
