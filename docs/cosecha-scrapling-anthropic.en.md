# Harvest: polite web extraction and agent engineering

Author: Lucas Mateo Tabares Franco · MIT License

[Español](cosecha-scrapling-anthropic.md) · [English](cosecha-scrapling-anthropic.en.md)

## Scrapling (D4Vinci, BSD-3-Clause)

Chase studied Scrapling, D4Vinci's BSD-3-Clause web extraction
framework, and reimplemented its good ideas in native Go
(`internal/webextract`) without copying its Python program. Credit
and notice: Scrapling is © D4Vinci and contributors, distributed
under BSD-3-Clause; this reimplementation keeps the attribution and
does not use the Scrapling name to endorse Chase.

Harvested and working, with tests: adaptive selector with a
structural fingerprint (tag, id, `data-testid` anchors, classes,
ancestor path, text shape) and reported confidence with its reasons;
similar-element search; a cost ladder starting with structured data
(JSON-LD, OpenGraph, title) then readable text; clean text sanitized
against web instruction injection before reaching the model, counting
removed lines; polite per-domain pacing that respects intervals and
backs off on 429/503 with `Retry-After`; pausable, resumable crawling
with visible page/depth limits, same domain only; owner sessions
encrypted with AES-GCM and revocable; saved responses for development
without hitting sites; robust selector generation; small web tools
with origin and date on every extraction; SSRF protection revalidating
every redirect against private networks; and honest statistics for
route, bytes, characters, elements, and time.

Left behind, with reasons: fingerprint spoofing, CAPTCHA evasion,
residential proxies, indiscriminate crawling, and mass personal-data
collection. A wall stays a wall.

Prototype measurement, against test pages and their redesigned copy
(renamed classes, new wrapper): the price element relocates with
reported confidence and the correct new text; similars are found;
sanitization removes 2 of 2 injection lines while keeping the data;
pacing waits the interval and backs off on 429; a paused crawl does
not advance, saved and loaded it resumes and visits only the allowed
domain. All in `internal/webextract/webextract_test.go`, green in CI.

## Anthropic's agent-engineering method

From Anthropic's published method, the discipline was harvested in
native Go (`internal/agenteng`), with no third-party cloud and no
expensive swarm by default: criterion routing between a fixed local
flow at zero tokens and a free agent only when reasoning is needed
(the 0.07 intent router, now measured); context as a finite budget
keeping the smallest high-signal set and naming what was dropped;
progressive tool loading from a short index, opened on demand; few,
clear tools with a vagueness and token-cost lint; filtering data in
code before the model; structured memory outside the context with
notes and one-line-per-key compaction; a long-work harness with
checkpoints and evidence-based resume; evaluations with real phrases
and typos measuring accuracy, tokens, time, and memory; containment
security with permissions, budget, and folders, without sermons; and
multi-agent only where work truly partitions, with an owner who
synthesizes and a verifier distinct from the producer.

Before/after routing measurement, with 12 real phrases from Lucas
including typos (`internal/agent/intent_eval_test.go`): the old naive
behavior scored 5 of 12 and fired web search 5 times; the current
router scores 12 of 12 and fires web only 3 times, exactly on the
external-current-information cases.
