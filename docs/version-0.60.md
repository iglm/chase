# Chase 0.60 — Cierre del delta de la auditoría (M-398)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Sobre la 0.59 (M-393), esta versión cierra el delta que la
auditoría independiente dejó abierto en los parches B1–B4, con
regresiones por hallazgo y sin dependencias nuevas.

## Qué quedó cerrado

- **B2, CSRF en el panel web local.** Escuchar en loopback no
  bastaba: cualquier página abierta en el navegador podía hacer
  POST a `127.0.0.1:8080/profile`, `/chat` o `/maintenance`.
  Guard reutilizable nuevo `httpx.LoopbackCSRFGuard`: Host y
  remoto loopback, `Sec-Fetch-Site` cross-site/same-site y
  `Origin` no local rechazados en métodos que cambian estado, y
  cuerpo acotado a 20 MiB con `http.MaxBytesReader` (413 al
  pasarse; los handlers ya no ignoran el error de `ParseForm`).
- **B4, entorno limpio para llama.cpp.** El motor local heredaba
  `os.Environ()` entero, incluidas las claves API de nube, hacia
  el binario externo. Ahora solo pasa una lista blanca (rutas,
  temporales, GPU visible y las librerías del propio motor).
- **B4, Bearer estricto y sin fugas en la API del desktop.** El
  token sin el prefijo exacto `Bearer ` ya no autentica aunque
  coincida; si `StartAgentAPI` no logra sondear la API que
  arrancó, cierra el listener y se desregistra en vez de dejar
  goroutine y puerto huérfanos; el stream SSE se corta cuando el
  cliente se desconecta en vez de escribir a un socket muerto.
- **Huella obligatoria en modelos de Hugging Face.** Sin
  SHA-256 válido declarado por la fuente, el GGUF no se descarga
  ni se usa (falla cerrado); antes la verificación devolvía
  "bien" cuando la huella venía vacía. El texto de licencia lo
  declara antes de descargar.
- **B1, scripts Go sin descargar toolchain.** `ejecutarGo` corre
  con `GOTOOLCHAIN=local`, `GOPROXY=off`, `GOWORK=off` y
  `GOENV=off`: usa el compilador del equipo o falla declarado,
  nunca baja otra versión de Go por la red. La salida ya iba
  acotada durante la ejecución desde la 0.59.
- **B3, firma Ed25519 del actualizador: diseño y verificador.**
  `internal/updater/firma.go` trae el verificador probado y el
  plan de activación en
  [diseno-firma-ed25519-updater.md](diseno-firma-ed25519-updater.md).
  Sin clave privada en el repo y sin exigencia activa todavía:
  imponerla sin clave pública embebida ni `.sig` publicado
  rompería las actualizaciones legítimas.

## Honesto

El sandbox de sistema operativo para `ejecutarGo` sigue fuera
(corre con aprobación expresa del dueño y su mismo usuario), y la
firma Ed25519 se activa cuando el dueño genere el par fuera del
repo y embeba la pública. Nada de esto cambia la forma de usar
Chase.
