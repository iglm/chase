# Integración documentos/OCR/filita en Chase 0.45 — log

Fecha: 2026-12-18. Repo local `~/workspace/auditoria-chase-2026-12-16/chase`
(module `github.com/iglm/chase`). Origen:
`/tmp/chase-ocr/chase-arreglo-documentos-ocr-wasm/internal`.
Sin commit ni push; los cambios previos ya staged del repo quedaron intactos
(lo de esta integración va sin stagear: `MM` en dos archivos del agente y
`??` en los paquetes nuevos y los archivos nuevos del agente).

## Paquetes integrados

Copiados a `internal/`: `campo`, `datos`, `documentos`, `filita`, `fuentes`,
`ocr`, `parsers`, `regresion`, `seguridad` (código + tests), con imports
ajustados `chase/` → `github.com/iglm/chase/` (solo `documentos` importaba
`filita`) y `gofmt` aplicado.

Colisiones revisadas contra `internal/` existente: ningún nombre de paquete
nuevo existía. Cercanos pero distintos y sin tocar: `internal/documents`
(store de documentos generados), `internal/docdata`, y la filita por chat del
agente en `internal/agent/filita.go` (cola de misiones por chat; la nueva
`internal/filita` es la cola de documentos por hash, otro paquete).

De los nueve, se cablearon al agente `documentos` y `filita`, como pedía la
tarea. Los otros siete (`campo`, `datos`, `fuentes`, `ocr`, `parsers`,
`regresion`, `seguridad`) quedan integrados como paquetes con sus tests en
verde, sin inventarles una conexión a rutas del agente que la tarea no pidió.
`internal/ocr` sigue siendo contrato + preproceso: **no hay OCR real** en esta
integración (sin motor Tesseract/Wasm instalado).

## Conexión en el agente

- Entrada: `AnswerDocumentInSession` (`internal/agent/document.go`) pasa ahora
  por `documentos.Recibir` vía el holder nuevo
  `internal/agent/documentos_filita.go`. El holder es compartido entre clones
  (campo `docsFilita` inicializado en `ensureShared`), así el hash de
  idempotencia y el estado final se ven igual en cada chat.
- Worker: el documento ya corre dentro del worker de la filita por chat
  (Telegram `SubmitJob` → `handleDocument` → `AnswerDocumentInSession`); ahí
  mismo se drena con `filita.Drenar` antes de responder. La respuesta sale con
  estado final en el mismo turno: nada queda «analizando».
- Ejecutor genérico por misión (nombre + ruta + contenido viajan en la
  misión), nunca una clausura con los bytes del chat que drena: drenar la
  misión de otro chat no puede cruzar documentos. El resultado de la misión es
  la ficha; el texto leído se guarda acotado (16 documentos, 200 000 runas
  cabeza+cola) para que un reenvío restaure el hilo sin reprocesar.
- La extracción respeta la ruta del preflight (magic bytes): un PDF renombrado
  se lee como PDF; un ZIP de oficina no se parsea como CSV por la extensión.

## Garantías y endurecimiento mínimo aplicado

- **Preflight antes de encolar**: lo no soportado, el vacío, la extensión
  mentirosa (`.xlsx` que no es ZIP, `.jpg` que no es imagen) y la imagen sin
  OCR se rechazan de una vez con el motivo y nunca tocan la cola. El preflight
  se ajustó a lo que el lector real abre: entran `.ods`, `.json`, `.html`,
  `.gpx`/`.kml`; salen `.pptx` y el ZIP genérico (el lector office no los abre;
  prometerlos era encolar para fallar).
- **Estado final siempre**: `Drenar` cierra cada pendiente en completada o
  fallida (permanente al primer intento, transitorio acotado, error repetido
  cortado, pánico del ejecutor = fallida con motivo, drenares concurrentes
  serializados). La extracción local es determinista: su fallo es permanente,
  sin reintentos inútiles.
- **Idempotencia por hash**: `IDDe(ruta, contenido)` con separador nulo entre
  tarea y contenido. Reenviar el mismo archivo no reprocesa (1 intento),
  devuelve lo ya leído y restaura el texto en el hilo nuevo; reenviar un
  fallido declara «ya lo intenté y falló: motivo» sin resucitarlo. Verificado
  también con 8 chats concurrentes sobre el mismo hash (`-race` en verde).
- **Nunca «ya lo leí» sin texto**: resultado vacío en la cola = fallida, no
  completada; `Recibir` sobre una completada sin resultado lo declara en vez
  de citar un vacío; el PDF escaneado sin texto extraíble se declara escaneado
  (antes la ficha sola sostenía un «ya lo leí»); el office sin texto también
  cierra fallido declarado.
- Concurrencia: la cola nueva es segura para uso concurrente (mutex +
  `Buscar` que devuelve copia sin contenido); los bytes de la misión se
  liberan al llegar a estado final.

## Límites honestos

- Sin OCR real: `MotorOCR` queda `nil`; toda imagen se declara en el
  preflight («el OCR no está instalado en este equipo; no lo dejo
  analizando») y no se encola. El PDF escaneado igual: declarado, no leído.
- `filita.Cola.Plazo` (10 min) sigue sin imponerse: el ejecutor es síncrono y
  no hay preempción ni latido en esta integración mínima; el estado final lo
  garantiza el drenado en el mismo turno, no un watchdog.
- Ventana de idempotencia acotada: la cola poda misiones finales viejas al
  pasar de 256 y la caché de textos guarda 16; reenviar algo ya podado de la
  cola reprocesa, y si solo se podó el texto se reextrae de los bytes en mano
  sin reencolar la misión.
- Mismo contenido con otro nombre = misma misión: la ficha citada es la del
  primer nombre. La primera pregunta (caption) gana para la respuesta de
  tabla calculada al extraer; un reenvío con otra pregunta responde desde el
  texto guardado.
- Sin tope de tamaño nuevo en el flujo (`MaxBytes` 0): el canal que descarga
  ya acota (Telegram 20 MiB).

## Verificación (toolchain local go1.23.12)

- `go test` de los 9 paquetes nuevos: **9/9 ok** (incluye tests añadidos de
  vacío-no-completa, pánico, contenido que viaja y se libera, compatibilidad
  del preflight y completada-sin-texto).
- `go test ./internal/agent/ -run 'TestDocumento|TestDocument'`: **8/8 ok**
  (no soportado no se encola, imagen sin OCR declara, reenvío idempotente
  entre sesiones, fallido final sin resucitar, PDF escaneado nunca «ya lo
  leí», concurrencia mismo hash, más los dos preexistentes de hilo).
- `go test -race` en concurrencia de documento y en `documentos`/`filita`: ok.
- `go vet ./...`: limpio (exit 0).
- `go test ./internal/agent/ -count=1` completo: ok (25,9 s).

Sin commit/push, como se pidió.
