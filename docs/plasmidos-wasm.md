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
  de 5 segundos por llamada. Local, 0 tokens.
- Pruébalo diciendo «plásmido wasm»: corre el módulo demo
  embebido `suma-demo`, add(19, 23) = 42, verificado en vivo.

## Para qué sirve

Calculadoras, parsers, reglas de fertilización, diagnóstico y
herramientas offline que viajan como `.wasm` portable entre
Linux, Windows, macOS, Android y navegador, sin darle al módulo
todo el computador y sin convertir a Chase en un contenedor
pesado. Código: `internal/wasmplasmid/`.
