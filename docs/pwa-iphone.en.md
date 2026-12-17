# Chase on iPhone as a PWA (home screen, no store)

[Español](pwa-iphone.md) · [English](pwa-iphone.en.md)

Chase Desktop is a **PWA**: it installs on the iPhone home
screen from Safari, with no App Store, no account and no
APK/IPA. The manifest, service worker and icon ship inside the
Chase binary itself; there is no CDN and no third-party server.

## How to install

1. Keep Chase running where it lives (your PC or server),
   reachable from the iPhone. The recommended route is HTTPS on
   your private network, e.g. Tailscale Serve pointing at
   Chase's port, or your own HTTPS proxy. Listening beyond
   loopback requires an API token:

   ```bash
   CHASE_AGENT_API_TOKEN=<your-token> CHASE_API_ADDR=0.0.0.0:8765 \
   CHASE_DESKTOP_ALLOW_HOSTS=<your-tailnet-or-proxy-host> chase api
   ```

   When starting beyond loopback, Chase prints the
   `Desktop/PWA (iPhone)` URL with its token in your terminal.
   **That URL is a key: do not share it** or paste it in chats.

2. Open that URL in **Safari** on the iPhone (it must be
   Safari; other iOS browsers cannot install PWAs).
3. Tap **Share → Add to Home Screen → Add**.
4. The **Chase** icon sits like any other app: it opens
   straight into the chat, full screen, no Safari bar.

## What the service worker does and does not do

- It caches **only the icon**. The page embeds your token and
  the chat is live: none of that is ever cached.
- If Chase is off or unreachable, the PWA shows an honest
  notice ("Chase no responde…") instead of a fake chat. Your
  cerebro lives on the PC/server and is not lost.
- iOS only registers service workers in a **secure context**
  (HTTPS or localhost). Over plain HTTP on your LAN the home
  screen shortcut still works, but without cache or the
  offline notice: that is why HTTPS is recommended (Tailscale
  Serve or your own proxy).

## Security

- The manifest is only served to whoever already holds the
  desktop token, because its `start_url` carries that token to
  open straight into the chat. No token: 403, same as the page.
- A foreign site cannot ride your PWA: the anti DNS-rebinding
  guard still rejects non-local Hosts **even with the token**.
  The only exception is the host you declare yours in
  `CHASE_DESKTOP_ALLOW_HOSTS` (your HTTPS proxy or tailnet
  name) and only with a valid token; undeclared means closed.
- If you lose the iPhone or shared the URL by mistake, restart
  Chase: the desktop token changes on every start and the old
  URL stops working.
