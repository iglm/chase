# Plásmidos Wasm en el núcleo de Chase

Autor: Lucas Mateo Tabares Franco · Licencia MIT (Chase) · wazero Apache-2.0

Chase incorpora WebAssembly en su núcleo con
[wazero](https://github.com/wazero/wazero) (Go puro, sin CGO,
Apache-2.0, compatible con monetización conservando avisos; fork
en `iglm/wazero`). No reemplaza contenedores en el servidor: es
para habilidades pequeñas, aisladas y portables dentro de Chase.

## Cómo funciona

- Un plásmido es un módulo `.wasm` más un manifiesto con nombre,
  versión, SHA-256 del módulo y capacidades pedidas.
- Restricción-modificación bacteriana: si el hash no coincide o
  una capacidad no está en la lista permitida del huésped
  (`calculations` hoy), el plásmido se corta entero, nunca se
  carga a medias. Declarar `shell`, red, archivos o secretos no
  los concede: lo rechaza.
- Sandbox real: sin sistema de archivos, sin red, sin variables
  de entorno y sin secretos; números entran, números salen, con
  tope de memoria de 16 MiB, tope de módulo de 5 MiB y timeout
  de 5 segundos por llamada. Local, 0 tokens. En celular
  (Termux automático, o `CHASE_WASM_PERFIL=celular`) el techo
  baja solo: 4 MiB, 2 s, 1 MiB de entrada y 64 KiB de salida;
  el manifiesto puede pedir menos, nunca más que el techo.
- Pruébalo diciendo «plásmido wasm»: corre el módulo demo
  embebido `suma-demo`, add(19, 23) = 42, verificado en vivo.

## Para qué sirve

Calculadoras, parsers, reglas de fertilización, diagnóstico y
herramientas offline que viajan como `.wasm` portable entre
Linux, Windows, macOS, Android y navegador, sin darle al módulo
todo el computador y sin convertir a Chase en un contenedor
pesado. Código: `internal/wasmplasmid/`.

## Plataforma Fase 0 (0.45.0)

- Manifiesto firmado opcional (ed25519): firma presente que no
  verifica se corta; el huésped puede exigirla.
- Límites declarados por plásmido (memoria, tiempo, entrada,
  salida): puede pedir menos que el techo del huésped, nunca más.
- ABI de bytes: `procesar(ptr,len) -> i64` empaquetado con
  memoria exportada y `alloc` opcional; entra el material crudo
  local y sale un resultado pequeño y estructurado, con tope.
- Caché de módulos compilados (wazero) y caché de resultados por
  hash `SHA-256(plásmido@versión ‖ export ‖ entrada)` con TTL.
- Auditoría local JSONL a 0 tokens: permisos, hashes de entrada
  y salida, duración y tokens evitados estimados (bytes/4,
  estimación declarada, no facturación medida).
- Registro local con índice `plasmids.json`, lockfile
  `chase.lock` (versión y hash exactos) y revocación: una versión
  revocada no corre y se declara.
- Descubrimiento en lenguaje natural: «plásmidos instalados»,
  «instala el plásmido de <carpeta>», «corre el plásmido <nombre>
  con <texto>». Sin red ni secretos en la caja, siempre.
