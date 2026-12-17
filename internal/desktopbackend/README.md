# Tramo desktop-backend — tanda 2 Chase (Productor A)

Paquete Go autocontenido, solo biblioteca estándar: `desktopbackend`
(module `github.com/iglm/chase/internal/desktopbackend`, listo para copiar a
`integracion/chase/internal/desktopbackend/` y montar `Backend.Handler()` en
el mux de `internal/desktop`). Sin push: integra el coordinador.

Pruebas: `go vet` limpio, `go test ./...` 11/11 PASS y `go test -race` PASS
(Go 1.23.4 descargado a /tmp; no había Go local en la máquina).

## Estado por idea

| Idea | Estado | Qué hay / qué falta |
|---|---|---|
| D14 guardar notas con diff | aplicada-núcleo | `Documentos.Guardar/Proponer/Aceptar`: propuesta como hunks aceptables por partes, rechazo si la base cambió (no pisa edición manual). Falta cablear UI/comentarios. |
| D18 preview PDF/Excel/GPX | parcial | `Previsualizar`: PDF (páginas + texto Tj de streams Flate, cita página), XLSX (zip/XML propio, cita hoja/fila, filas acotadas a 200), GPX (puntos/elevación), CSV/texto. Falta render visual de página/imagen/audio y hojas >1. |
| D20 fuente/certeza por afirmación | aplicada-núcleo | `Afirmacion.Validar/Auditar/EtiquetaUI`: externa exige fuente+fecha, calculada exige fórmula, incierta etiquetada; auditoría de respuesta completa. Falta que el agente emita afirmaciones estructuradas. |
| D22 proyecto/contexto por carpeta | aplicada-núcleo | `Proyectos.ContextoPara` (prefijo más largo), `Declaracion()`, permisos e instrucciones por proyecto, claves de memoria namespaceadas. Falta inyectar contexto en el chat. |
| D24 versiones documentos | aplicada-núcleo | Historial completo con autor/hora, `DiffEntre`, `Restaurar` crea versión nueva sin perder intermedias. Persistencia a disco queda al integrador. |
| D26 adjuntos grandes streaming/pausa/reanudación | aplicada-núcleo | `Adjuntos/Subida`: trozos con offset idempotentes, pausa/reanudación, estado en disco (meta JSON + .part preasignado) reanudable tras reinicio, faltantes, SHA-256 en streaming al completar, `AnalizarPorPartes`. Falta endpoint HTTP de trozos y UI de progreso. |
| D27 colecciones/etiquetas/favoritos | aplicada-núcleo | `Biblioteca` persistida en JSON: colecciones, etiquetas, favoritos, estado de revisión, búsqueda. Falta UI. |
| D30 sync local conflictos visibles | aplicada-núcleo | `ManifiestoDeCarpeta` (SHA-256 streaming), `PlanSync` contra base común, conflicto cuando ambos cambiaron, `AplicarSync` conserva ambas versiones (`.conflicto-<equipo>`). Falta transporte LAN/USB y guardado de la base. |
| D41 memoria corregir/fijar/borrar | aplicada-núcleo | `Memoria`: origen/fecha/confianza/ámbito, corregir, fijar, pausar, olvidar con tumba (no resucita). Falta UI del panel. |
| D43 perfiles personal/finca/trabajo | aplicada-núcleo | `Perfiles`: tono/modelo/presupuesto/conectores/permisos por perfil, datos aislados por perfil, indicador visible. Falta aplicar modelo/permisos en el agente. |
| D46 incógnito backend sin guardar sesión | aplicada-núcleo | `SesionIncognito`: solo memoria volátil, `GuardarSesion`/`GuardarMemoriaPermanente` siempre error, caducidad al cerrar/al día/en fecha, `DecidirPersistencia` como compuerta. Falta rutear el chat real por esta compuerta (AnswerInSession no debe usarse en incógnito). |
| D47 corrección/olvido propagación | aplicada-núcleo | Derivados registrados (resumen/índice/rutina) se actualizan al corregir/olvidar/restaurar, con constancia; `BuscarValor` verifica que el valor viejo no queda. Falta registrar los derivados reales del cerebro. |
| D48 historial/diff memoria | aplicada-núcleo | Historial por recuerdo (quién/cuándo/qué reemplazó), `DiffHistorial`, restauración exacta con propagación. Falta UI. |

Conteo del tramo: 13 ideas — 12 aplicada-núcleo, 1 parcial (D18), 0 bloqueadas.

## Archivos

- `diff.go` diff por líneas LCS + hunks + aceptación por partes (base D14/D24/D48)
- `documentos.go` D14+D24 · `preview.go` D18 · `afirmaciones.go` D20
- `proyectos.go` D22 · `adjuntos.go` D26 · `biblioteca.go` D27 · `sync.go` D30
- `memoria.go` D41+D47+D48 · `perfiles.go` D43 · `incognito.go` D46
- `handlers.go` rutas HTTP/JSON para el desktop
- `desktopbackend_test.go`, `memoria_test.go` — 11 pruebas, una por idea + handlers
