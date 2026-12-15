# Chase on the internet, X/Facebook, and safe cron

[Español](internet-social-cron.md) · [English](internet-social-cron.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

## How Chase browses (no browser, no token burn)

Chase never opens a browser or stuffs whole pages into the model.
It searches, brings back only the useful summary, and cites sources.

| Command | What it does | Model tokens |
|---|---|---|
| `web: <query>` | Search; title + URL + short snippet | 0 |
| `fetch: <url>` or a bare URL | Read a public page, extract readable text | 0 |
| `research: <query>` | Search, read top 2 pages, synthesize with citations | 1 cheap call, budgeted |
| Ordinary question | Never touches the internet | Memory/model only |

Search providers, in chain order (first configured wins): **your own
SearXNG** (no key, ideal on the owner's server), **Brave Search
API**, or **Tavily**. Fetching public pages needs no key. With no
provider, `web:` says so honestly and `fetch:` still works: Chase is
capable alone, with no server, as it should be.

Fetch safety: http/https only, no URL credentials, private/local
targets rejected (SSRF guard, including redirects and at dial time),
size and time caps, no cookies, no JavaScript. A login wall stays a
wall.

### Why not Agent Reach / browser-use / Firecrawl?

Checked on GitHub on 2026-12-15:

- **Agent Reach** (`Panniantong/Agent-Reach`, MIT, Python, ~120k★):
  a layer that installs and routes third-party tools (Jina Reader,
  Exa, yt-dlp, social CLIs). Useful reference, but for Chase it drags
  in Python + Node + external tools, and its logged-in channels reuse
  session cookies: ban risk, and exactly what Chase never does.
- **browser-use** (MIT, Python, ~124k★): drives a real browser with
  the model watching the page. Powerful for forms, very expensive in
  tokens for reading. Optional hands via GemBridge/server, never the
  default route.
- **Firecrawl** (AGPL-3.0) and **SearXNG** (AGPL-3.0): good as your
  own server service; not embedded in Chase (license and weight).
  Chase talks to SearXNG over HTTP when the owner runs one.
- **ketch** (MIT, Go): single-binary search/scrape CLI; confirms the
  lightweight Go route. Chase implements its own, standard library
  only, zero dependencies.

## Shared X/Facebook links, no account (house companions)

Harvested 2026-12-15 from Lucas's own MIT repos
`iglm/muse-xkit-companion` and `iglm/facebook-companion`
(muse-xkit by Jonnyhlkw, MIT; FxEmbed public metadata service),
reimplemented in Go with no dependencies:

- Paste an X link (`x.com/<author>/status/<id>`) or a Facebook
  link, alone or inside a sentence: Chase reads it at 0 model
  tokens. X via FxEmbed public metadata; Facebook via anonymous
  OpenGraph. No account, no cookies, no credentials, no credits.
- Only the link you share: no search, trends, profile crawling or
  systematic collection (those muse-xkit legs stay off, as in the
  companion).
- Canonical URL without tracking (`?s=`, `fbclid`, …); external
  links listed separately as untrusted data, without credentials
  or sensitive parameters; internal network never listed.
- Login wall = declared unread, ask for a screenshot; never evade
  a check or simulate a human.
- Disable with `CHASE_SOCIAL_LINKS=off`.

Natural language too: "can you browse?" answers truthfully (yes,
with `web:`/`lee:`/`investiga:`) and "busca en internet <topic>"
searches without a prefix.

## X and Facebook: search and own Page via official APIs

Chase enters the way we do: through the official door, with the
owner's credentials, no session cookies, no burner accounts, no
policy evasion.

- **X** (`x: <query>`): official API v2 with a bearer token from
  console.x.com. It is pay-per-use credits today (no free tier for
  new developers; ~US$0.005 per post read), so Chase asks for few
  results. Searches recent public posts.
- **Facebook** (`facebook:`): official Graph API. It only reads the
  Page the owner administers, with a Page token
  (`pages_read_engagement`; App Review for other people's Pages).
  There is no official public search or arbitrary Page/profile
  reading: Chase says so instead of scraping. Page Public Content
  Access is restricted and review-gated.

Chase never publishes to social networks: writing stays a human
decision outside the agent.

## Built-in safe cron

`chase -scheduler` runs scheduled jobs with no shell:

```
schedule: daily 07:00 :: web: coffee price
schedule: every 2h :: what time is it?
schedule: cron 0 7 * * 1-5 :: status
crons
cancel cron CRON-XXXXXX
```

- Allowlisted actions only: message to Chase, `web:`, `fetch:`,
  `status`, `big task:`. Arbitrary commands are impossible by
  construction.
- Minimum interval 5 minutes, max 50 jobs, one run at a time, missed
  runs are skipped (no bursts after downtime).
- Spend goes through the same hard budget and ledger as chat.
- Every run lands in a JSONL log; jobs live in `schedule.json` (0600).
- Timezone `CHASE_TZ` (default America/Bogota).

On a server: `deploy/chase-scheduler.service`, in parallel with
Telegram/WhatsApp, without touching Hermes or Raquel.
