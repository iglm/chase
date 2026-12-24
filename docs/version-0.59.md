# Chase 0.59 — Endurecimiento tras la auditoría Gemini (M-393)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

La auditoría técnica independiente de Gemini del 2026-12-23 señaló
cinco hallazgos en Chase (C5, A3, A4, M1 y M2). Cada uno se verificó
en el código de la 0.58 antes de tocarlo, y los cinco eran reales.
Esta versión los cierra con regresiones nuevas, sin dependencias
nuevas y sin cambiar la forma de usar Chase.

## Qué quedó cerrado

- **C5, escape por enlaces simbólicos en la shell de lista blanca.**
  `ejecutarShell` solo limpiaba la ruta con `filepath.Clean`, así que
  un enlace dentro de la carpeta autorizada que apuntara fuera dejaba
  leer archivos externos con `cat`, `head` o `tail`, y una bandera
  con ruta embebida (`--files0-from=/ruta`) se saltaba la validación.
  Ahora toda ruta pasa por `seguridad.RutaEnAlcance`, que resuelve
  enlaces simbólicos, y las banderas con `=`, `/` o `..` quedan
  frenadas, igual que el `-` que lee de stdin.
- **A4, salida acotada durante la ejecución.** Shell y scripts Go
  leían toda la salida con `cmd.Output()` y recortaban después: un
  script que imprimiera cientos de megabytes tumbaba el proceso por
  RAM antes de vencer el plazo. Ahora un búfer limitado descarta el
  exceso al vuelo, con techo duro de 1 MiB por flujo, y declara el
  recorte en la salida.
- **A3, plugins WASM que mueren con el timeout.** Faltaba
  `WithCloseOnContextDone(true)`: un plugin en bucle infinito agotaba
  el plazo pero su goroutine seguía quemando un núcleo para siempre.
  Ahora wazero interrumpe la ejecución al cancelarse el contexto y
  el runtime se cierra con un contexto nuevo, no con el vencido.
- **M2, Hugging Face sin perder mayúsculas.** La frase del chat se
  buscaba sobre el texto en minúsculas, así que un repo o archivo
  GGUF con mayúsculas llegaba alterado y la comparación exacta de
  `ConsultarHF` lo rechazaba. Ahora la búsqueda corre sobre el texto
  original con palabra clave insensible, la comparación del archivo
  ignora mayúsculas y la URL usa el nombre canónico publicado.
- **M1, CI coherente con `go.mod`.** Los workflows fijaban Go 1.23
  mientras `go.mod` declara 1.25; ahora todos usan
  `go-version-file: go.mod`, y la compuerta `-race` de CI y de la
  release suma `agentico`, `desktop`, `fuentemodelo`, `localmodel`,
  `wasmplugin`, `budget` y `cmd/chase` a los paquetes concurrentes
  que ya cubría.

## Honesto

Quedan fuera de esta pasada, anotados para su propio frente, el
sandbox de sistema operativo para `ejecutarGo` (A2: hoy corre con
aprobación expresa del dueño y el mismo usuario del equipo) y la
condición de carrera de la descarga HF en segundo plano (A5). La
validación de rutas sigue siendo previa a la ejecución, así que un
enlace cambiado justo entre la comprobación y el arranque del
comando es un riesgo residual declarado, no cerrado.
