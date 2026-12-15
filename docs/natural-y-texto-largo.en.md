# Chase without commands: natural intent and long text

[Español](natural-y-texto-largo.md) · [English](natural-y-texto-largo.en.md)

Nobody has to learn prefixes. Chase infers the route from plain
words, with deterministic classifiers that cost 0 tokens. The old
prefixes (`web:`, `fetch:`, `schedule:`…) keep working as an
optional shortcut, never as a requirement.

## Natural intent

| You say naturally | Chase runs |
|---|---|
| "search who is Lucas Mateo Tabares Franco" | Web search + cited synthesis |
| "search coffee parchment price" | Web search, cited results, 0 model tokens |
| "who is Lucas Mateo Tabares Franco?" | Web (proper name), not memory |
| "research coffee leaf rust" | Search, read top sources, synthesise |
| Paste a link, alone or in a sentence | Reads it with lectura-web-universal (X/Facebook, no account) |
| "look at this link https://…" | Reads that link |
| "search X for coffee" / "check my Facebook" | Official APIs, read-only |
| "remind me tomorrow at 7 to search the coffee price" | One-shot safe cron |
| "every day at 7 tell me the coffee price" | Daily cron |
| "what do you have scheduled" / "cancel CRON-XXXXXX" | List / cancel jobs |
| "ask Gemini to audit the book" | Big task in the shared workspace, under lease |
| "search your memory for budget" / "search: budget" | Cerebro memory only |

Anti-hijack rules: an ordinary question with no action verb and no
current-info signal still goes to memory/model as before; "tomorrow
at 7 I leave for the farm" is conversation, not a cron (a reminder
verb or daily phrase is required). With no web search provider,
Chase says so and answers from memory instead of a dead end.
`allow/ask/deny` permissions classify natural phrasing exactly like
prefixes: they cannot be bypassed by wording it nicely.

## Long text: the cap is per call, not for you

The 2000 tokens are the input cap **per model call**, not a limit
on what you paste. A long text is split into paragraph/sentence
chunks that fit (~4200 chars each), each chunk is summarised with
one budgeted call (map), and the notes are synthesised into a final
answer (reduce). Every call is checked against the daily budget
and recorded in the ledger; the reply states chars, chunks and
tokens spent.

With no model, more than 10 chunks, or insufficient daily budget,
Chase produces a **deterministic extractive summary** of all chunks
at 0 tokens and says so. Nothing is silently truncated. Start with
"summarize this:", "explain this:", or paste the text as-is.

Author: Lucas Mateo Tabares Franco · MIT License

## Fix 2026-12-15: topic first, verb last

"lucas Mateo Tabares búscalo en laweb" is now recognised as a web search with cited synthesis, as is "búscalo en la web: <topic>". Before, it fell through to the model without searching, and the model claimed with no sources that there was no public figure. Also: malformed result URLs (no host) are dropped, when sources carry the exact name the synthesis never denies public presence, and an empty model reply falls back to the cited sources instead of blank.

## Adversarial audit 2026-12-15 (M-154)

Anticipating "topic first, verb last" failures, we closed: lowercase names and "tell me who is…", "on the internet search…", "please search…", typos ("buskalo", "enlaweb"), prices with "today" at the end and "how much is…". Negations ("don't search…") do not search. A pasted link is read however long the sentence. Daily hijacks closed: "work climate", "what do you know about coffee", "what tasks does…", "price list", thanks/help/time inside long questions, and "create task tomorrow at 7…" becomes a reminder. Cancelling a reminder without an ID asks which one instead of pretending. Web synthesis passes a deterministic gate: invented citations and denial of presence against exact-name sources are blocked and the sources are delivered; missing citations get sources appended. The general model never claims it searched/read/scheduled without a tool result, and an empty reply is declared, never delivered blank.
Audit second pass: a leading greeting/vocative no longer breaks intents ("hi, search…", "Chase, note…"); explicit prefixes beat heuristics; scheduling beats weather/rate/headline payloads; statements ("every day at 7 I get up") no longer create crons; "delete CRON-…" cancels; "check the weather" is not an assignment; lists require list/market; "store the tractor" is not a note; explanatory questions ("what is the TRM", "why does weather change") go to the model; "can you search the price?" searches instead of the capability canned reply.
