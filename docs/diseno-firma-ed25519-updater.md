# Diseño: firma Ed25519 de releases (updater) — M-398

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Problema

`internal/updater.Apply` verifica el SHA-256 del asset contra el
`SHA256SUMS.txt` de la misma release. Eso caza descargas corruptas,
pero quien comprometa la release (cuenta, CI o espejo) puede
cambiar el asset y el archivo de sumas a la vez, y el cliente
aceptaría el binario falso con el checksum "correcto".

## Diseño

- Par de claves Ed25519 generado **fuera del repositorio** por el
  dueño. La clave privada nunca entra al código, a un commit ni a
  un documento: vive como secreto de CI
  (`CHASE_RELEASE_SIGNING_KEY`) con respaldo offline del dueño.
- La clave pública (32 bytes, 64 caracteres hex) se embebe en el
  binario en `internal/updater/firma.go` (`releasePubKeyHex`),
  junto a una segunda clave de respaldo para rotación.
- `release.yml` firma el `SHA256SUMS.txt` final y publica el asset
  `SHA256SUMS.txt.sig`: una línea base64 con la firma Ed25519 de
  los bytes exactos del archivo de sumas, precedida por el
  identificador de clave (`key_id`, p. ej. `chase-root-2026`) para
  poder rotar sin ambigüedad.
- El verificador `verificarFirmaSums` (biblioteca estándar,
  `crypto/ed25519`, sin dependencias nuevas) ya está implementado
  y probado con claves de prueba generadas en el test. Falla
  cerrado ante clave o firma mal formadas y ante firma que no
  corresponde a los bytes descargados.

## Activación sin romper actualizaciones

1. Generar el par fuera del repo y guardar la privada como secreto
   de CI con respaldo offline.
2. Embeber la pública en `releasePubKeyHex` (commit normal) y
   firmar en `release.yml`: una release firmada convive con
   clientes viejos, que ignoran el `.sig`.
3. En la versión siguiente, `Apply` exige la firma: descarga el
   `.sig`, verifica antes de bajar el asset y aborta sin instalar
   si falta o no valida. `knownAssetNames` suma
   `SHA256SUMS.txt.sig` para la ruta sin API.
4. Rotación: publicar una release firmada con la clave de respaldo
   embebiendo la nueva activa; la vieja se retira una versión
   después. Revocación: release firmada con la de respaldo que
   declara la activa comprometida y deja de aceptarla.

## Estado en 0.60

Solo diseño y verificador probado, **sin clave privada y sin
exigencia activa**: imponer la firma sin clave pública embebida ni
`.sig` publicado rompería toda actualización legítima. El test
`TestVerificarFirmaSums` obliga a quien rellene la clave a activar
la exigencia en el mismo cambio.
