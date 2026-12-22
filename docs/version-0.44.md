# Chase 0.44 — Fortalecimiento: los plazos cancelan de verdad y ningún efecto incierto se repite a ciegas

[Español](version-0.44.md) · [English](version-0.44.en.md)

Plan de fortalecimiento validado y autorizado por Lucas Mateo
Tabares Franco el 2026-12-21, ejecutado en tres frentes e integrado
en un solo árbol. Ataca los dos diagnósticos que quedaban abiertos
tras la 0.43: las goroutines (los plazos dejaban de esperar pero no
cancelaban) y los efectos externos inciertos (un SMS, un mensaje o
una orden despachados sin confirmación podían repetirse a ciegas al
reintentar o al reiniciar).

## Frente A — Goroutines P0: el contexto del turno manda

- El contexto del turno viaja punta a punta
  (`AnswerContext`/`AnswerInSessionContext`; las firmas de siempre
  quedan como envoltorios) y de él derivan modelo, herramientas,
  enjambre y filita. `context.Background` en `internal/agent` bajó
  de 46 a 4 raíces legítimas declaradas.
- La filita cancela de verdad al vencer el plazo: cierre declarado
  entregado una sola vez, resultado tardío descartado sin doble
  entrega y **el cupo no se recicla hasta que la goroutine sale de
  verdad**. Si algo ignora la cancelación queda huérfano contado,
  con cota dura y rechazo declarado al alcanzarla, en vez de
  huérfanos sin cota gastando tokens tras el cierre. `/stop` cancela
  lo que corre. El `Plazo` de `internal/filita`, antes muerto, ahora
  manda por intento.
- El enjambre corre con el contexto del turno y plazo global con
  cierre declarado: un trabajo que ignora su contexto ya no cuelga
  la respuesta. La herramienta `paralelo` usa un clon propio por
  sub-herramienta (antes el mismo agente en carrera), con contexto,
  recuperación de pánico por sub-herramienta y guarda de
  anidamiento. Con el turno cerrado ninguna herramienta se ejecuta.
- `boundedModelCall` recibe el contexto padre, recupera pánicos y
  tiene plazo por defecto; el cliente de modelo tiene un dueño
  único verificado acceso por acceso (instantáneas sin clave).

## Frente B — Registro durable de efectos inciertos

- Paquete nuevo `internal/efectos`: WAL append-only con fsync por
  transición, llave entre procesos, permisos 0700/0600, secretos
  redactados antes de tocar disco y fallo cerrado ante corrupción
  intermedia. Estados:
  `prepared → dispatched → confirmed | absent | unknown →
  quarantine` (más `compensated`). La clave de idempotencia se
  persiste **antes** de despachar; un `dispatched` sin confirmar
  jamás vuelve a `prepared`: ese era el reintento ciego.
- `absent` solo con negativo autoritativo de la sonda tras la
  ventana de consistencia, o rechazo definitivo del destino.
  Timeout, red caída o 5xx es incierto, no ausencia. Lo irreversible
  sin sonda no corre en automático: exige la confirmación exacta
  del dueño ya obtenida y su desenlace incierto va a cuarentena
  visible. La cuarentena bloquea a sus dependientes y las ramas
  independientes avanzan. La poda solo toca terminales viejos;
  `unknown`/`quarantine` nunca se podan.
- Cableado en las rutas vivas: SMS y llamada de Termux:API (con la
  identidad de la aprobación anti-replay), NFC/USB con freno,
  scriptlets de termuxbridge con clave estable, envíos y documentos
  de Telegram y WhatsApp (un error ambiguo ya no se reenvía ni en
  la llamada ni en el replay tras reinicio), MCP HTTP/stdio, CLI
  catalogado, Binance (clave nativa `newClientOrderId` persistida
  antes de despachar y sonda autoritativa), broker genérico y
  mtbridge. El punto de estrangulamiento `ExecuteTool` y el registro
  de herramientas declaran la ficha de efecto externo.
- `Store.Resume()` corregido: un paso externo `en_curso` ya no
  vuelve a `pendiente` a ciegas; se consulta el registro y lo
  incierto queda bloqueado en cuarentena.
- Superficie para el dueño: `chase efectos list|cuarentena|resolver
  <id> confirmado|ausente --confirmo "RESOLVER <id>
  CONFIRMADO|AUSENTE"|poda`, con confirmación exacta literal, y
  aviso al arrancar Telegram/WhatsApp si hay cuarentena. Detalle:
  [efectos-inciertos.md](efectos-inciertos.md).

## Frente C — Goroutines P1: canales, subprocesos, HTTP

- Telegram y WhatsApp: backpressure antes de encolar (saturado, el
  sondeo se frena o el webhook responde 503 para que el transporte
  reintente), poda de carriles, recuperación de pánico por mensaje,
  `Run` espera a lo que está en curso y contexto real del canal en
  API, descargas, documentos y voz.
- Subprocesos restantes a `CommandContext` con grupo de procesos:
  `exec.Command` sin contexto bajó de 15 a 0 (tres desprendidos a
  propósito —hijo `api`, re-ejecución de Windows y ayudante de
  actualización— quedan declarados: deben sobrevivir al padre). El
  motor local tiene `Stop` concurrente seguro y registro acotado
  sin carrera.
- HTTP con timeouts de cabecera/idle y semáforo de concurrencia en
  desktop/API, webui, webhook de WhatsApp y mtbridge; descargas con
  contexto cancelable, timeout por estancamiento y llave de destino
  entre goroutines y procesos.
- Scheduler con reclamo atómico por lease (otro proceso no duplica
  el job mientras el lease viva), inbox WAL con poda automática y
  sin crecimiento cuadrático, y fugas sueltas cerradas
  (`Telemetria.Close`, `memory.LoadContext`, fastfind con
  backpressure, compuertas web acotadas).

## Cableados cruzados del integrador

- Voz y documento de Telegram y voz de WhatsApp corren ahora por
  `SubmitJobContext` componiendo el contexto de la misión con el
  del canal: el plazo de la filita o el cierre del canal cortan la
  descarga, la transcripción y la respuesta. Desktop y la API
  compatible pasan el contexto de la petición HTTP al turno.
- Un pánico en el transporte de un motor de búsqueda web
  (`searchHedged`) se contiene como intento fallido declarado y ya
  no tumba el proceso.

## Evidencia

`go vet ./...` limpio; suite completa `go test ./...` en verde y
`-race` en los paquetes tocados por los tres frentes, todo sobre el
árbol integrado (conteos exactos en el acta de cierre de la misión).
Caso exacto probado: una misión de filita que vence no llama modelo
ni herramienta tras el cierre, con servidor de modelo falso que
cuenta llamadas. Destino falso que cuenta efectos: un solo efecto
por paso en timeout, reintento y muerte simulada en cada frontera.

## Límites honestos

- La cancelación en Go es cooperativa: código que ignora su
  contexto no muere al instante; queda huérfano contado, con cupo
  retenido y cota dura, y su resultado se descarta. No hay forma
  honesta de matar una goroutine ajena.
- Telegram, WhatsApp, MCP, CLI y el broker genérico no ofrecen
  sonda ni clave nativa: lo ambiguo no se duplica, pero queda en
  cuarentena hasta que el dueño lo resuelva con la frase exacta.
  La sonda de SMS/llamada confirma positivos; su negativo no prueba
  ausencia. Binance sí tiene sonda autoritativa.
- Nada de esto está validado en equipo real: falta la prueba de
  Lucas en el Reno7 sin señal, en la consola Xbox y en Linux con
  Telegram. ChaseOS sigue en 0.39, declarado, sin tocar en esta
  versión.
