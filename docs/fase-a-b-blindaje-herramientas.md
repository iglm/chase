# Fase A (blindaje) + Fase B (herramientas locales) — 0 tokens

Todo lo de esta guía es Go biblioteca estándar, local y
determinístico: ninguna herramienta llama a un modelo ni manda
datos fuera del equipo. Ejemplos sintéticos («Proyecto Demo»).

## Fase A — blindaje y estabilidad

| Pieza | Qué hace | Estado |
|---|---|---|
| Índice incremental (`internal/memory/incremental.go`) | Manifiesto persistente con `mtime`+tamaño (vía rápida sin leer) y SHA-256 solo si cambió; detecta borrados; no sigue enlaces que escapen de la carpeta | Biblioteca probada; cableado al arranque en la consolidación |
| Reparador/caché de modelos pequeños (`internal/model/repair_cache.go`) | Estimador de tokens por familia (Qwen/Llama/Gemma), reparador determinista de JSON (fences, comas sobrantes, llaves sin cerrar) y caché por hash de micro-tarea con TTL: repetir la misma consulta cuesta 0 tokens | Biblioteca probada |
| Bóveda de secretos (`SealSecrets`) | AES-256-GCM + PBKDF2-HMAC-SHA256 (210 000 iteraciones): protege claves igual en Windows, donde `chmod 0600` no basta | Biblioteca probada |
| Respaldo cifrado portable (`EncryptedBackup`) | `.tar.gz.enc` de memoria/notas/estrategias/config para migrar de equipo o subir a cualquier nube sin exponer nada; restauración rechaza rutas que escapen | Biblioteca probada |
| Doctor + deriva de esquema | `DoctorReport`: carpeta, permisos, `strategies/*.json`, config de campo, RAM del proceso, reloj. `SchemaDrift`: columnas añadidas/retiradas/movidas en tus Excel antes de cruzar datos | Biblioteca probada |
| Cortafuegos de privacidad (`PrivacyScanText`) | Escaneo previo a commit/exportación: claves, tokens, rutas locales, correos y términos prohibidos, siempre redactado | Biblioteca probada |
| `/update` firmado con rollback y OCO/WebSocket/reconciliación de trading | Verificación de hash/firma, binario anterior `.bak`, órdenes protegidas | En curso en la tanda crítica paralela; no se afirma como hecho aquí |
| Sincronización PC/Android/servidor | El paquete cifrado de respaldo es el transporte: LAN, Git privado o carpeta compartida, sin servidor central ni datos en claro. No hay demonio de sync todavía | Parcial, declarado |

## Fase B — herramientas locales nuevas (`internal/localtools`)

| Herramienta | Qué resuelve |
|---|---|
| `sheet_diff` (`SheetDiff`) | Compara dos versiones de una tabla por clave: filas que entraron, salieron o cambiaron |
| `data_lint` (`DataLint`) | Duplicados, fechas `dd/mm` vs `mm/dd` mezcladas, decimal coma/punto mezclado |
| `file_dedup` (`FileDedup`) | Repetidos exactos por SHA-256 sin seguir enlaces fuera de la carpeta |
| `fmt_convert` (`ConvertTable`) | CSV/TSV/Markdown/JSON local, sin scripts externos |
| `photo_geo` (`PhotoGeoJPEG`) | Fecha y GPS desde el encabezado EXIF de fotos de campo, sin librerías |
| `quick_capture` (`QuickCapture`) | Bandeja offline etiquetada por proyecto/finca, archivada al indexar |
| `file_watch` (snapshot/diff) | Detecta archivos nuevos/cambiados por sondeo local para disparar validaciones a 0 tokens |
| `ledger_local` (`LedgerSummary`) | Ingresos/gastos/balance por mes desde CSV en texto plano |
| `net_watch` (`NetWatchCheck`) | Salud de URLs propias/IoT y días para que venza el certificado TLS |
| `doc_audit` (`DocAudit`) | Enlaces Markdown rotos y DOI mal formados antes de publicar |
| Vista previa + registro | `DryRunPlan` lista qué se tocaría sin ejecutar; `AuditLog` guarda cada acción en JSONL local |

## Límites honestos

- El respaldo cifrado sella en memoria con tope declarado de
  256 MB; cerebros más grandes se respaldan por carpetas.
- `file_watch` es sondeo determinístico, no un demonio del
  sistema operativo: lo dispara el programador de Chase.
- Nada de esto sustituye la prueba en dispositivos reales
  (Android/Windows/MetaTrader), que sigue en su propio frente.
