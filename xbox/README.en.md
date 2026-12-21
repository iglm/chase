# Chase Xbox

Chase on your Xbox, in a corner of its own: a UWP app for **Developer Mode**
with a TV interface and full gamepad navigation, connected to the Chase
brain on your server (`https://chase.lucasmateo.cloud/v1`, single model
`chase`). Your games and Retail mode are untouched: the app lives only in
the separate Dev Mode space.

## What it is and what it is not (honest)

- **It is** Chase's native screen on the console: conversation with
  continuity, shortcuts (status, tools, balance, what do I do today), and
  server/token settings stored only on the console.
- **It is not ChaseOS** nor an installed operating system: Xbox does not
  allow booting another OS or installing Linux through any supported path.
- The Chase Go binary **does not run inside** the Xbox UWP sandbox (desktop
  full-trust does not exist on the console); the brain stays on your server
  and the app talks to it through its API. With no internet or the server
  down, the app says so and never invents answers.
- Platform limits: ~1 GB app memory (plenty for this app), files ≤ 2 GB,
  x64 only, and the app exists only in Developer Mode: back in Retail to
  play, Chase sleeps; return to Dev Mode and it wakes.
- The package is signed with a self-signed development certificate
  (`CN=LucasMateoTabaresFranco`, expires 2027-12-21). The console must trust
  the `.cer` before installing, as sideloading requires.

## One-step install

See [INSTALACION.md](INSTALACION.md). In short: put the console in Developer
Mode, open the Device Portal (`https://<Dev-Home-IP>:11443`), upload
`ChaseXbox-dev.cer` first and then `ChaseXbox-0.38.0.0-x64.msix`, and open
**Chase Xbox** in Dev Home. On first run, paste in Settings the token that
`/api` gives you in Telegram.

## Build from Linux

```bash
pip install 'openappx[sign]'
bash scripts/build-xbox.sh
```

The script packs `layout/`, signs with the certificate in `private/`
(minted once; the private key is never uploaded) and verifies the package.

## Status

Package 0.38.0.0 x64 built and signed on Linux; signature and blockmap
verified with `openappx inspect`. **Real-console testing is still pending**:
Device Portal install and a conversation from the TV.
