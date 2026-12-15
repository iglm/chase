# Chase WhatsApp channel: evaluation and use

[Español](whatsapp.md) · [English](whatsapp.en.md)

WhatsApp does open a big door: it is where daily conversation already
lives. But there are three routes and only two are healthy.

## Route evaluation

| Route | How it works | Risk | Verdict |
|---|---|---|---|
| **Official Cloud API (Meta)** | Meta app + own number + HTTPS webhook; sending via Graph API | Low: the official path. Needs a dedicated number and, to start conversations outside the 24 h window, approved templates | **Recommended** if a number exists for Chase |
| **Evolution API, separate instance** | New instance with a new number, QR-paired like WhatsApp Web | Medium: unofficial, number-ban risk; the owner scans the QR | Valid for testing, with a sacrificial number |
| Reuse Raquel's instance/number | Two agents on the same chats | High: duplicate replies, session fights, breaks what already works | **Forbidden in this house** |

The underlying rule matches Telegram: one channel, one owner.
Hermes/Raquel keep theirs untouched; Chase enters in parallel with
its own number and instance, and only what proves cheaper without
losing quality ever migrates.

## Already implemented

- `POST /webhook` understanding both formats: official Cloud API
  and Evolution `messages.upsert`.
- `GET /webhook` with Meta's verification handshake and optional
  `X-Hub-Signature-256` signature check.
- Phone-number allowlist that **fails closed**: a number off the
  list means silence and 0 tokens. Groups, statuses and own
  messages are ignored. Duplicate webhook deliveries never answer
  twice.
- Sending via Cloud API or Evolution, chosen by environment. With
  no send credentials the channel still receives, routes and logs:
  that is how it is tested before a number exists.
- Binds `127.0.0.1:18123` by default. Exposing it to the internet
  is a deliberate HTTPS reverse-proxy step, never the default.

## Environment variables

```bash
CHASE_WHATSAPP_ALLOWED_NUMBERS=<numbers with country code, comma-separated>
# Official route:
CHASE_WHATSAPP_VERIFY_TOKEN=<you invent it; goes in Meta and on the server>
CHASE_WHATSAPP_APP_SECRET=<Meta app secret>
CHASE_WHATSAPP_ACCESS_TOKEN=<access token, server only>
CHASE_WHATSAPP_PHONE_NUMBER_ID=<number id in Meta>
# Or separate Evolution route:
CHASE_WHATSAPP_EVOLUTION_URL=http://127.0.0.1:8080
CHASE_WHATSAPP_EVOLUTION_INSTANCE=chase
CHASE_WHATSAPP_EVOLUTION_APIKEY=<key, server only>
```

## What remains to use it for real

1. Pick a route and number: official with a dedicated number, or
   Evolution with a sacrificial number and owner QR scan.
2. Put the variables in `/etc/chase/chase.env` (600) and the allowed
   numbers on the allowlist.
3. For Cloud API: publish the webhook over HTTPS (reverse proxy)
   and register it in the Meta app with the same verify token.
4. Test with a real message and check the ledger: frequent asks
   must cost 0 tokens.
