# Chase vs Hermes: ordered token, cost and thesis test

[Español](chase-vs-hermes.md)

Date: 2026-12-15. Author: Lucas Mateo Tabares Franco.
Reproducible data and harness: `benchmarks/chase-vs-hermes-2026-12-15/`.

> The provider used in this historical measurement is referred
> to generically ("measured route") and is not recommended:
> for new installs Chase suggests **OpenRouter** (recommended),
> **official APIs**, or local runtimes. The numbers below are
> the record of that probe.

## Thesis

Chase is an operating system inside operating systems: local tools first,
offline when the task needs no network, and a model —even a frontier one—
only at the decisive moment, with minimal context and cited evidence.
Spending very few tokens makes frontier quality feel cheap. The thesis is
falsifiable: over 14 comparable days Chase must cost at least 10× less per
turn than Hermes in billed USD; it is refuted if the measured ratio is lower,
if under half its turns cost 0 tokens, or if the effective price exceeds 3×
the declared proxy.

## Test A: same model task, measured and cross-checked against balance

Identical task, no tools, identical correct answer: classify rust,
sigatoka, coffee borer, avocado and rust. Cap: 1 call per agent, minimal
reasoning in Hermes, 90 s timeout, measured-provider balance before/after.

| Agent | Model (measured route) | Input | Output | Total | USD/M | Cost USD |
|---|---|---:|---:|---:|---:|---:|
| Hermes | glm-5.3-flash | 15,501 | 64 | 15,565 | 0.025 | 0.000389 |
| Chase | deepseek-v4.1-flash | 650 | 122 | 772 | 0.02 | 0.0000154 |

Hermes burned **20.2× the tokens and 25.2× the cost**. Price barely explains
the gap: it is the context loaded every fresh turn (system prompt, tools and
skills) versus the ~650 tokens Chase packs. Cross-check: the measured provider's 1-hour
window delta was US$0.000389125, exactly the Hermes usage calculation, with
no concurrent traffic. The whole probe cost ~US$0.0004.

## Test B: offline tool-first battery

8 identical tasks (carga conversion, arithmetic, cited identity from memory,
factual identity without web, folder search, CSV sum by village, PDF search
and an open question), 3 repetitions, truly empty network (`unshare -rn`),
no model keys and web search off. Result: **25 runs, 0 tokens, 0 network
calls**, median times 0.018–0.029 s and exact answers. The open question
without a model refused to invent; its dry packed prompt estimates ~384
input tokens, under the 2,000/500 per-turn and 50,000/day caps. Honest
limit: Chase returns cited snippets, not written synthesis; a model may
write better by paying tokens.

## Prices: measured route of the time vs official APIs (historical)

The measured route published no web prices. Rates used: support list 2026-11-02,
corroborated 2026-12-01/08 and live rates returned by `/v1/balance` on
2026-12-15 (input = output per million): DeepSeek V4.1 Flash 0.02;
GLM 5.3 Flash 0.025; GPT-6.3 Astra 0.65; Claude Fable 5.2 1.00.
Opus is not used by owner rule.

Official rates verified 2026-12-15 (USD/M input/output): DeepSeek V4.1 Flash
0.15/0.60 off-peak and 0.30/1.20 peak; GLM-5.3-Flash 0.15/0.50;
GPT-6.3 Astra 8/40; Claude Fable 5.2 8/40; Gemini 3.1 Flash-Lite 0.25/1.50.
At the same model name the measured route charged 3.6×–28.8× less than the maker; the same
name does not guarantee the same weights or quality, so only charged price
is claimed, not model equivalence.

## Same task at frontier and official prices (projected from measured tokens)

Frontier was not executed to avoid needless spend; it is projected from the
real Test A tokens, assuming the same input context:

| Route | Hermes USD/task | Chase USD/task | Ratio |
|---|---:|---:|---:|
| Measured route, cheap | 0.000389 | 0.0000154 | 25.2× |
| Measured route, frontier Astra 0.65/M | 0.01012 | 0.000502 | 20.2× |
| Official cheap (GLM / DeepSeek off-peak) | 0.00236 | 0.000171 | 13.8× |
| Official frontier Astra 8/40 | 0.12665 | 0.01008 | 12.6× |

Even paying official frontier prices, a Chase task costs ~1 cent because it
packs 650 tokens, not 15,501. Architecture first, price second; both
multiply and must be declared separately.

## One-year projection

Reproducible model in `benchmarks/.../modelo.py`, assumptions in
`supuestos.csv`. Declared 50 turns/day scenario: cheap base Chase
US$3.94/year; official-frontier Chase US$118.26; Hermes on the same cheap
model US$209.09; mid Hermes US$1,508.36; frontier Hermes US$5,929.43;
light-Hermes target US$24.91. These are scenarios, not invoices:
confirmation requires 14 days of Chase ledger + Hermes usage and balance
delta.

Real context: in 24 h the measured provider's account recorded 394 requests, 10.74M tokens
and US$0.111, with GLM flash = 95.4% of cost; the silent spend is the Hermes
cron every ~30 min. That account's key was shared, so balance delta only attributes
in a quiet window.

## Verdict

The thesis is **supported by probe and battery, pending 14-day
confirmation**: frequent offline work costs 0, the same model task cost
25.2× less, and frontier becomes affordable through token scarcity. Go
remains the right language for Chase: one universal binary for
Linux/Mac/Windows/Android/Termux and future iPhone; Rust only if a concrete
piece demands it.
