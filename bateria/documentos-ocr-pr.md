# Chase 0.46.0 — release instaladores + ISO ChaseOS 0.46.0 verificadas

Fecha: 2026-12-18. Log con el nombre pedido (`documentos-ocr-pr.md`);
**sin PR**: el cierre va directo, como se encargó.

## Punto de partida verificado por API

- `iglm/chase` main = `af32944d618dda956d7224d1cb3f90ff3e5f7ab6`
  («Chase 0.46.0 documentos sin bucle OCR declarado»), sin tag ni
  release v0.46.0 previos (404 en ambos) y sin runs activos.
- CI de push sobre `af32944d` en verde: ci `50264780044`,
  android `50264780200` y sbom `50264780069`, los tres
  completed/success.

## Release instaladores (dispatch, verificada en destino)

- Dispatch `release-linux.yml` tag=v0.46.0 sobre main: run
  `50265395820` completed/success. Creó el tag v0.46.0 en
  `af32944d618dda956d7224d1cb3f90ff3e5f7ab6` (verificado por API,
  mismo sha que main) y la release solo-Linux intermedia con
  9 assets (Linux tar.gz x8 + SHA256SUMS.txt).
- Dispatch `release.yml` tag=v0.46.0: run `50266049453`. Job test
  success (vet + test sobre el árbol exacto del tag), 12 builds
  success (Linux x8, Windows, macOS amd64/arm64, Termux arm64) y
  publish success. **El run cierra en failure solo por el job
  android**, que falla en el paso «Keystore de release
  (obligatorio, sin clave debug)»: no hay keystore estable cargado
  como secreto, así que **no hay APK** en esta release (bloqueo
  conocido, declarado, no maquillado).
- Release final verificada por API: «Chase v0.46.0»
  https://github.com/iglm/chase/releases/tag/v0.46.0 — no draft,
  publicada 2026-12-18T09:24:47Z, **19 assets uploaded con digest
  sha256**: Windows zip (6.970.703), macOS amd64 (6.922.731) /
  arm64 (6.501.638), Termux arm64 (6.278.187), Linux tar.gz x8
  (amd64 6.826.280, sha256
  `c8f3a3992754ce69d2ae8cb03fa0f715b879d312616759cb25abd62586e13ac3`),
  .deb x4 (amd64, arm64, armv7, 386), chase-usb-portable.zip
  (33.216.283), chaseusb.apkovl.tar.gz (6.885.580) y
  SHA256SUMS.txt (1.630).

## ISO ChaseOS 0.46.0 (pin, dispatch, verificada)

- Pin en `iglm/chase-os`: manifiesto.env `CHASE_VERSION`
  0.45.0 → 0.46.0 e `ISO_PUBLICADA_CHASE_VERSION` 0.45.0 → 0.46.0,
  `MANIFIESTO_FECHA` 2026-12-18, `MANIFIESTO_CADUCA` 2026-12-25,
  commit `331af28f802c1d98a6e00bb8ce507e2d890f0427`. La CI de ese
  commit intermedio (`50266526759`) falló por la desincronización
  docs/latest propia del tren; quedó resuelta en el commit final.
- Dispatch `release-iso.yml` tag=v0.46.0: run `50266532939`
  completed/success sobre el commit pin.
- Release verificada por API: «ChaseOS v0.46.0»
  https://github.com/iglm/chase-os/releases/tag/v0.46.0 — no
  draft, publicada 2026-12-18T09:29:24Z, tag en `331af28f`, 5
  assets uploaded: desktop `chaseos-0.46.0-x86_64.iso`
  (448.790.528 bytes, sha256
  `b28a4276bc5a4c080b672fd899e6dd5a57d45ace2697a1614e69e763bddfb153`),
  terminal `chaseos-0.46.0-terminal-x86_64.iso` (405.798.912
  bytes, sha256
  `3a5b436da15f091cc0f22803fdecb8f8ccc29d78d3f9794c19546acb2efaf111`),
  cada una con su `.sha256`, y `latest.json` (1.775 bytes).
- Sincronización final tras publicar, commit
  `576373440199aa216f82a752a7e935ec36dab0aa`: manifiesto.env con
  sha/bytes reales de ambas ISO, `site/latest.json` regenerado con
  `scripts/generar-latest.sh` (estado vigente; su sha256
  `ffcb8a6fd99903992aa44c32ed4d779fb0735d2502748a1face4cd4abd308ccf`
  coincide con el digest del latest.json de la release) y
  README/docs/página/tarjeta USB sincronizados a 0.46.0 con fechas
  2026-12-18 / caduca 2026-12-25.
- CI ChaseOS sobre el commit final: run `50267069242`
  completed/success (test + kernel-rust).

## go test

- Local (go1.23.12, árbol de trabajo 0.46.0):
  `go test ./... -count=1` → **exit 0, 103 paquetes ok, 0 FAIL**,
  53,1 s. Corrido dos veces en la sesión con el mismo resultado.
- En CI, el job test de `release.yml` (vet + test sobre el tag
  exacto) y la CI de push sobre `af32944d` también en verde.

## Honesto

- Sin APK: Android bloqueado por keystore estable ausente; el run
  de release cierra en failure por ese único job y se declara así.
- ISO construida y publicada por CI, no probada en hardware real
  ni USB física cifrada.
- El despliegue al servidor no formaba parte de esta tarea.
- Ningún PR abierto: pin, sincronización y este log van directos.
