# missionruntime

Núcleo determinista de una misión de Chase, bajo la doctrina «modelo primero
para pensar, local primero para ejecutar, reglas para proteger y caché para
ahorrar». El paquete no llama a ningún modelo ni a la red: ofrece a la capa
`agent` las reglas verificables dentro de las que el modelo piensa.

## Qué garantiza cada pieza

- **Estados explícitos de misión** (`mission.go`): `recibida`,
  `interpretada`, `planificada`, `ejecutando`, `esperando_aprobacion`,
  `pausada_presupuesto`, `verificando`, `entregada`, `fallida`, `degradada`
  y `cancelada`, con una tabla de transiciones guardadas. Una transición
  fuera de la tabla se rechaza sin mover el estado.
- **Traza del turno** (`mission.go`): `USER_MESSAGE`, `FAST_PATH_CHECK`,
  `CONTEXT_BUILD`, `TOOL_CATALOG_BUILD`, `MODEL_DECISION`, `TOOL_EXECUTION`,
  `OBSERVATION_COMPACTION`, `MODEL_REVIEW`, `FINAL_RESPONSE` y
  `TRACE_AND_LEARN`, con secuencia monótona. Una etapa desconocida se rechaza.
- **Sobre del turno** (`mission.go`): el texto crudo del usuario se guarda
  verbatim, sin recortes ni normalización, con su hash SHA-256. Un sobre
  manipulado no se puede deserializar en silencio.
- **Fast-path de lista blanca cerrada** (`fastpath.go`): solo resuelve en
  local si se cumplen a la vez las cinco condiciones —la gramática consume el
  mensaje entero, sin referentes, sin negación ni citas que ordenen,
  verificable en local y cero juicio— y solo para aritmética pura, un DOI
  solo, una fecha ISO, una conversión con unidades explícitas o un comando
  explícito de la lista blanca. Todo lo demás va al modelo.
- **Manifiesto único de herramientas** (`manifest.go`): id `dominio.accion`,
  versión, origen, resumen de una línea, propósito, cuándo usar y cuándo no
  usar, riesgo de 0 a 4, permiso, coste, timeout, idempotencia, paralelismo,
  caché con TTL por tipo y validación. El hash cubre todo el manifiesto, así
  que cambiar la descripción cambia el hash. El catálogo presenta como máximo
  12 candidatas, una línea cada una, y la herramienta
  `herramientas.descubrir` permite ampliar la búsqueda sin adivinar.
- **Aprobación reanudable** (`approval.go`): atada por hash a herramienta,
  versión, hash del manifiesto, argumentos canonicalizados, alcance y
  caducidad, y de un solo uso. Cambiar un solo argumento la invalida.
- **Ledger de idempotencia** (`approval.go`): un efecto ya completado no se
  repite; se devuelve el resultado guardado.
- **Cuota por tarea** (`approval.go`): tope duro que pausa la misión en
  `pausada_presupuesto` en vez de seguir gastando, y coste por tarea
  terminada solo cuando hay tareas terminadas.
- **Memoria por capas** (`memory.go`): capas de trabajo, sesión, proyecto,
  usuario y evidencia, siempre con procedencia. Las contradicciones se
  resuelven por autoridad: usuario, luego herramienta o archivo, luego web,
  luego sistema, luego compactación y por último el modelo. El borrado es
  real y deja una lápida con el hash de lo borrado, sin el valor. El
  presupuesto de contexto tiene un tope del 20 % de la ventana, repartido
  30/25/20/15/10 entre instrucciones, memoria del usuario, contexto del
  proyecto, evidencia e historial.
- **Almacén de evidencia** (`evidence.go`): fragmentos citables con hash e id
  `[ev-…]`, y un validador que comprueba que cada cita exista, verifique su
  hash y esté fresca.
- **Escalera de coste web y bloqueos** (`web.go`): caché, fetch simple,
  lector, API oficial, navegador y humano, en orden de coste. Los bloqueos
  401, 403, 429, CAPTCHA, paywall, geo, JS requerido, PDF y caído se
  clasifican y reciben una acción legítima; ninguno se evade.
- **Suite de evaluación común** (`eval.go`): exactitud, seguimiento de
  instrucciones, uso de herramientas, seguridad, coste, latencia, citas y
  recuperación de errores, con medias ponderadas por dimensión.

## Uso desde agent

```go
runtime := missionruntime.NewRuntime("m-1", textoCrudoDelUsuario, cuota)
if resultado := runtime.CheckFastPath(); resultado.Matched {
    // Resuelto en local, sin gastar modelo.
}
_ = runtime.Interpret()
_ = runtime.Plan()
asignacion, recuerdos := runtime.BuildContext(ventanaTotal)
catalogo := runtime.BuildToolCatalog(consulta) // máximo 12, una línea cada una
_ = runtime.Decide("siguiente paso")
salida, ejecutado, err := runtime.ExecuteTool(
    missionruntime.ToolCall{ToolID: "clima.consultar", Args: args, Scope: "lectura"},
    func() (string, error) { return consultarClima() },
)
runtime.Observe(resumenDeLaObservacion)
_ = runtime.Review("resultado coherente")
_ = runtime.Deliver()
```

`ExecuteTool` comprueba, en este orden, que la herramienta exista en el
registro, que la cuota alcance —sin consumir una aprobación de un solo uso en
una llamada que la cuota pausaría—, que la aprobación coincida por hash con
la llamada exacta, y que el ledger no haya completado ya ese efecto.
