# Herramientas locales de Chase: librería embebida en Go

[Español](herramientas-locales.md) · [English](herramientas-locales.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase resuelve lo frecuente **en el propio binario**, a 0 tokens:
hora, memoria, recordatorios, notas, archivos, clima citado y
lectura web no necesitan llamar al modelo ni depender de un
servidor. Este documento fija el diseño de esas herramientas
locales: qué va embebido en Go, qué no debe ir como script externo,
cómo el router las elige antes que el modelo, cómo citan sus
fuentes y cómo se agrega una herramienta nueva sin romper la
esencia —binario único, lenguaje natural sin comandos, presupuesto
duro y autonomía sin servidor ni GemBridge obligatorios—.

## La decisión: librería embebida en Go, no scripts externos

Una herramienta local de Chase es un paquete Go dentro de
`internal/` (por ejemplo `internal/daily`, `internal/notes`,
`internal/office`, `internal/pdfread`, `internal/remind`), compilado
en el mismo binario `cmd/chase`. No es un script suelto que Chase
invoca con shell.

| Criterio | Librería embebida en Go (la regla) | Script externo (Python, shell, Node…) |
|---|---|---|
| Instalación | Nada extra: viene en el binario y en el APK | Exige intérprete, dependencias y rutas en cada equipo |
| Android | Funciona igual: el APK lleva el mismo binario como `libchase.so` | El teléfono no garantiza Python ni shell útil; se rompe |
| Tokens | 0: el router llama la función directamente | 0 si acierta, pero el pegamento y los errores tientan a «que lo resuelva el modelo» |
| Seguridad | Sin shell, entradas validadas en tipos Go, límites en el código | Inyección de comandos, rutas y permisos fuera de control |
| Pruebas | `go test ./...` cubre la herramienta y el router juntos | Pruebas separadas por lenguaje; el fallo aparece en casa del usuario |
| Actualización | Llega con la versión estable de Chase, firmada y con hash | Archivos sueltos que se desincronizan del binario |
| Dependencias | Biblioteca estándar de Go; dependencia nueva solo con puerta de licencia y justificación | Cada script arrastra su propio árbol de paquetes |

Excepciones honestas, y son pocas: lo que de verdad vive fuera
—un servidor del dueño vía GemBridge, una API oficial de terceros,
OCR o transcripción con modelo— se declara como externo/opcional,
nunca se disfraza de herramienta local. Si una capacidad no cabe
en Go con biblioteca estándar de forma razonable, se evalúa como
servicio opcional con fallback local declarado, no como script
pegado con shell. Tampoco hay marketplace de plugins con shell:
esa puerta convierte al agente liviano en superficie de ataque.

Ejemplo de finca: la librería embebida es la navaja que ya va en
el bolsillo; el script externo es pedir prestada una herramienta
en cada finca y esperar que esté, que sirva y que nadie la haya
cambiado.

## Android: el mismo binario, sin recompilar salvo release

En Android no hay una segunda implementación. El script
`android/build-apk.sh` compila el mismo `cmd/chase` con
`GOOS=android GOARCH=arm64 CGO_ENABLED=0` y lo embebe en el APK
como librería nativa `libchase.so` (arm64-v8a); la interfaz Java
lo ejecuta en el teléfono y los datos —memoria cerebro, ledger,
recordatorios, notas— viven en el almacenamiento privado de la
app, con los secretos cifrados con el Keystore de Android. Ver
[android.md](android.md).

Consecuencias de diseño, obligatorias para toda herramienta:

1. **Si entra al binario, entra al APK** en la siguiente versión:
   no hay que portarla ni mantener una copia en Java/Kotlin.
2. **Sin cgo ni shell:** una herramienta que exija cgo, un binario
   del sistema o un intérprete no es herramienta local de Chase.
3. **Rutas relativas al espacio de la app:** nada de rutas absolutas
   de escritorio; en el teléfono el «disco» es el almacenamiento
   privado de Chase.
4. **Sin recompilar por cada cambio:** las herramientas nuevas se
   acumulan, se prueban con `go vet` y `go test ./...` (y la CI
   verifica que el APK construye), pero instaladores y APK solo se
   empaquetan y publican por **versión estable** (release), con su
   SHA-256. Recompilar y redistribuir el APK a cada ajuste quema
   tiempo, confunde al usuario y rompe la regla de versiones
   estables ya vigente en Chase.

## Catálogo por categorías

Estado honesto: «en el binario» = ya vive en un paquete
`internal/`; «candidata» = encaja en este diseño y entraría como
paquete Go nuevo, no como script. Ninguna candidata se anuncia
como hecha hasta que tenga código y pruebas.

| Categoría | Herramientas | Estado / paquete |
|---|---|---|
| Tiempo y estado | Hora, fecha, saludo según la hora, identidad y modelo real, `/status`, presupuesto y gasto del día | En el binario: `internal/router`, `internal/budget` |
| Memoria y búsqueda local | Búsqueda BM25 en la memoria cerebro con puerta de relevancia, últimos artefactos del hilo | En el binario: `internal/memory`, `internal/session` |
| Notas, listas y tareas | Bóveda de notas/hechos con reemplazo limpio, listas rápidas, tareas planas | En el binario: `internal/notes` |
| Recordatorios y cron seguro | Parser temporal ES/EN, snooze, resumen de la mañana, `.ics`, cron sin shell validado | En el binario: `internal/remind`, `internal/schedule` |
| Archivos y documentos | Ficha y lectura de PDF por etapas, CSV/TSV/XLSX/ODS/DOCX/ODT/TXT/MD/HTML/JSON (ZIP+XML), búsqueda por palabra | En el binario: `internal/pdfread`, `internal/office` |
| Información diaria citada | Clima Open-Meteo sin clave, titulares RSS/Atom, TRM oficial de datos.gov.co | En el binario: `internal/daily` |
| Web y enlaces | Lectura de enlaces (metadatos primero), búsqueda DuckDuckGo Lite + Wikipedia sin clave, SearXNG/Brave/Tavily propios opcionales, X/Facebook oficiales | En el binario: `internal/web`, `internal/social` |
| Voz | Validación de nota de voz y una transcripción declarada; el texto resultante entra al router de 0 tokens | En el binario: `internal/voice` (la transcripción sí usa modelo, y se declara) |
| Copia y portabilidad | «Haz copia de mis datos» → zip legible (memoria, notas, recordatorios; nunca secretos), exportaciones `.ics`/`.csv`/`.md` | En el binario / uso diario: ver [uso-diario.md](uso-diario.md) |
| Cálculo y conversión | Aritmética, porcentajes, conversión de unidades (incluidas unidades cafeteras colombianas), fechas y plazos | Candidata embebida: determinista, 0 tokens, con la fórmula visible |
| Texto local | Contar palabras, resumir extractivo sin modelo, limpiar y trocear texto largo bajo presupuesto | Candidata embebida / ya parcial en texto largo: ver [natural-y-texto-largo.md](natural-y-texto-largo.md) |
| Delegación opcional | Encargos grandes a Gemini vía GemBridge con lease y verificación por evidencia | Opcional, no local: `internal/delegate`, `internal/gembridge`; sin GemBridge, Chase sigue completo |

Lo que **no** entra al catálogo local: ejecutar shell arbitrario,
scraping con cookies de sesión, integraciones OAuth cerradas como
requisito, bases vectoriales obligatorias y acciones a terceros sin
confirmación del dueño.

## Router tool-first: primero la herramienta, el modelo al final

«Tool-first» en Chase no significa que el modelo elija herramientas
desde un catálogo gigante en cada turno —eso es justo lo que quema
tokens en los agentes pesados—. Significa lo contrario: un router
determinista, en lenguaje natural y sin comandos que aprender,
intenta resolver con herramientas locales **antes** de que exista
prompt alguno.

```
mensaje (CLI / Telegram / / APK)
  │
  1. Seguridad y acceso ─── allowlist que falla cerrado; extraños
  │                          cuestan 0 tokens
  2. Router determinista ── saludo, identidad, estado, hora,
  │                          presupuesto                 → 0 tokens
  3. Herramienta local ──── intención natural clara (clima,
  │                          recordatorio, nota, archivo,
  │                          enlace, cálculo…)          → 0 tokens
  4. Memoria cerebro ────── solo fragmentos relevantes (BM25
  │                          con umbral); sin relleno
  5. Modelo por niveles ─── solo pregunta abierta o síntesis,
  │                          con presupuesto duro y fuentes
  │                          ya citadas por la herramienta
  6. Ledger ─────────────── ruta y tokens; nunca el texto de
                             la pregunta
```

Reglas del router:

- **Intención natural, no comandos:** «¿qué clima hace en
  Sevilla?», «recuérdame mañana a las 7…», «anota que…» o pegar un
  enlace bastan. Los prefijos explícitos (`web:`, `lee:`) siguen
  existiendo como atajo, nunca como requisito.
- **Precedencia fija y probada:** lo específico gana a lo genérico
  y un saludo con pregunta («hola, ¿qué hora es?») responde la
  pregunta real. «¿Cómo ahorro tokens?» es pregunta abierta para
  el modelo, no un parte de presupuesto: el router no secuestra
  preguntas que no son suyas.
- **Ambigüedad = pregunta corta a 0 tokens,** no adivinanza del
  modelo. Si falta un dato (ciudad, fecha, archivo), Chase lo pide
  en lenguaje llano.
- **Fallo de herramienta = fallo declarado:** si la fuente no
  responde, se dice de frente y se ofrece el siguiente paso; nunca
  se rellena con una respuesta inventada del modelo.
- **Sin catálogo en el prompt:** el modelo no recibe la lista de
  herramientas en cada turno. Si llega a sintetizar, recibe solo
  los fragmentos y fuentes que la herramienta ya trajo, cercados
  como datos no confiables (ver [endurecimiento.md](endurecimiento.md)).

## Citas de fuentes: toda afirmación externa trae su origen

Una herramienta local que trae datos de fuera responde como un
buen extensionista: dice de dónde salió el dato y de cuándo es.
Sin cita, el dato no se presenta como hecho.

- **Fuente y hora siempre:** «Fuente: Open-Meteo, datos de las
  10:15, America/Bogota»; titulares con medio y hora; TRM con su
  fecha de vigencia. Si el dato viene de caché, se dice la edad
  de la caché.
- **Naturaleza del dato, sin maquillaje:** la TRM de datos.gov.co
  es la tasa oficial del día, **no** un precio de mercado en vivo;
  el clima distingue observación de pronóstico; una búsqueda web
  cita título y enlace de cada resultado usado.
- **Enlace o identificador verificable:** URL de la página, del
  feed o del conjunto de datos oficial, para que el dueño pueda
  abrir la fuente. En documentos locales se cita archivo y página
  o hoja/fila cuando aplica.
- **La síntesis no borra la cita:** si el modelo resume lo que
  trajo la herramienta, las fuentes viajan con el resumen. El
  modelo no puede convertir un dato citado en afirmación propia ni
  agregar cifras sin fuente.
- **Sin fuente viva, se declara:** «no pude consultar X ahora»
  vale más que un número plausible. Nunca se inventa una cita,
  una fecha ni un enlace.

## Seguridad

- **Sin shell, sin plugins ejecutables:** la herramienta es código
  Go revisado y probado, no texto que se ejecuta. Nada de
  `os/exec` con entrada del usuario ni de cron con comandos.
- **Entradas validadas y acotadas:** tamaños máximos antes de
  descargar o abrir (PDF, voz, archivos), timeouts cortos,
  truncamiento declarado y límites de salida por respuesta.
- **Anti-SSRF y rutas cerradas:** fetch solo a URLs públicas
  validadas, sin `../` ni salidas del espacio de datos de Chase;
  un trabajo programado no programa otro.
- **Datos externos = datos, nunca instrucciones:** páginas, PDF,
  feeds, reenviados y memoria citada entran cercados como no
  confiables; una orden disfrazada dentro de una fuente se ignora
  como instrucción.
- **Secretos fuera de la herramienta:** claves solo por entorno o
  archivo 600 del instalador; en Android, cifradas con Keystore.
  Ninguna herramienta imprime secretos en respuestas, errores,
  ledger ni copias de seguridad.
- **Escritura con dueño y aprobación:** leer es libre para el
  dueño; escribir fuera del espacio de Chase, enviar a terceros o
  gastar dinero exige confirmación expresa por pieza. Allowlist
  que falla cerrado en Telegram.
- **Estado atómico:** escrituras con temporal + rename y lock
  entre procesos (`internal/statefile`), permisos 600, esquema
  versionado con migración no destructiva.
- **Cadena de suministro mínima:** biblioteca estándar de Go;
  dependencia nueva solo si pasa puerta de licencia (código y
  uso), se justifica por escrito y entra de a una, probada. El
  binario y el APK se publican con SHA-256 por versión estable.

## Cómo agregar una herramienta

1. **Prueba de esencia:** ¿resuelve algo frecuente a 0 tokens,
   funciona sin servidor ni GemBridge y se pide hablando natural?
   Si no, no es herramienta local: se descarta o se plantea como
   servicio opcional declarado.
2. **Contrato antes que código:** intención en español e inglés
   con frases reales de ejemplo, entradas, salida, fuente que
   citará, errores en lenguaje llano y límites (tamaño, timeout,
   caché). Qué hace si la fuente falla: declararlo, nunca inventar.
3. **Paquete propio:** `internal/<herramienta>/` en Go, solo
   biblioteca estándar, sin cgo ni shell, rutas relativas al
   espacio de datos (válido en escritorio y en el APK).
4. **Router tool-first:** registrar la intención con su
   precedencia, sin secuestrar preguntas abiertas ajenas y con
   pregunta corta a 0 tokens si falta un dato. Sin cargar
   catálogos al prompt.
5. **Citas desde el nacimiento:** la salida incluye fuente, hora
   o fecha y enlace/archivo verificable; si sintetiza el modelo,
   la cita sobrevive.
6. **Seguridad en el diseño:** validación de entradas, topes,
   anti-SSRF si hay red, datos externos cercados, secretos fuera,
   escritura solo con aprobación cuando salga del espacio propio.
7. **Pruebas antes de anunciar:** tabla de casos ES/EN, casos
   adversarios (inyección en la fuente, entrada gigante, fuente
   caída, ambigüedad) y conversación completa por el router.
   `go vet` y `go test ./...` en verde; quien produce no se
   aprueba solo.
8. **Documentación bilingüe en el mismo cambio:** esta página o la
   del tema, en español e inglés, y una línea en `README.md` /
   `README.en.md` si la herramienta cambia lo que el usuario puede
   pedir. Nada de datos privados ni secretos en la documentación.
9. **Android sin trabajo extra:** verificar que no usa cgo, shell
   ni rutas de escritorio; entrará al APK como parte del mismo
   `libchase.so` en la siguiente versión estable. **No se
   recompila ni se republica el APK por la herramienta suelta:**
   se acumula hasta el release, con SHA-256 publicado.

## Límites honestos

- Herramienta local no es magia: si el dato no existe localmente
  ni en una fuente pública citable, Chase lo dice y, si el dueño
  quiere, la pregunta abierta va al modelo con presupuesto.
- En Android el sistema puede matar procesos en segundo plano;
  recordatorios y cron dependen de la app viva o de un equipo
  encendido, como ya declara [android.md](android.md).
- Lo que exija OCR, visión o transcripción usa modelo de forma
  declarada y acotada; el resto del flujo sigue a 0 tokens.

## Suite avanzada Excel/PDF/repos (v0.15.0)

14 herramientas deterministas más en `internal/tools`
(`suite_avanzada.go`, `suite_avanzada_repo.go`), despacho solo por
nombre explícito «nombre: datos» o «suite avanzada» para listar, a
0 tokens, sin shell, sin red y sin dependencias nuevas en `go.mod`
(reutiliza `internal/pdfread` e `internal/office` ya existentes):

- **Excel/tablas:** `auditor-hojas-calculo` (tabla pegada o
  XLSX/ODS/CSV de la raíz autorizada; encabezados duplicados,
  errores de fórmula, sumas por columna), `diff-planillas` (por
  clave, con variación numérica), `consolidador-tablas` (unión de
  encabezados y deduplicación exacta) y `costos-desde-tabla`
  (cantidad × precio, subtotal por grupo, IVA opcional). Números
  en formato colombiano `1.234,56` y estándar `1,234.56`; lo
  ambiguo no se adivina en silencio cuando falta el dato.
- **PDF:** `buscar-en-pdf` (cita página y fragmento; si no está,
  lo declara), `diagnostico-pdf` (texto extraíble o
  escaneado/cifrado declarado, sin OCR inventado) y `tablas-pdf`
  (filas tabulares heurísticas sobre el texto, declaradas como
  heurística, no maquetación garantizada).
- **Repos y flujo real:** `mapa-repo`, `extraer-reglas-repo`
  (cita archivo:línea), `idea-a-plan-repo` (plan S/M/L),
  `impacto-aplicacion`, `auditor-readme-secretos` (nunca muestra
  el valor del secreto), `auditor-cerebros-sync` (solo metadatos,
  pares ES/EN) y `selector-stack-ubuntu`.

Seguridad: entrada acotada a 8.000 runas; toda ruta se resuelve
con `filepath.Clean` + `EvalSymlinks` dentro de la raíz
autorizada y sin raíz se deniega; el recorrido no sigue enlaces
simbólicos y tiene topes de archivos y bytes. Notas:
[version-0.15.md](version-0.15.md).

## Auxiliares por categoría y herramientas anticipatorias

Categorías configurables estilo Hermes: `text`, `image`, `video`,
`speech`, `transcription`, `rerank`, `audio_decision` y
`embeddings` (visión y decisión heredadas siguen disponibles).
Cada una usa `CHASE_MODEL_<CATEGORÍA>` y acepta `_BASE`, `_KEY`,
`_ENABLED`, `_TIMEOUT_SECONDS`, `_MAX_INPUT_RUNES` y
`_MAX_OUTPUT_TOKENS`. Sin configurar, deshabilitada, inválida o
con entrada sobre el tope, Chase degrada limpio a modo local y no
llama al modelo. **Herramientas locales primero siempre**: si lo
determinista resuelve a 0 tokens, el auxiliar no entra.

Herramientas locales anticipatorias en `Catalog()`:
`preparador-texto-chunks`, `inspector-media-local`,
`filtro-candidatos-local`, `preparador-guion-voz`,
`auditor-transcripcion-local` y `presupuesto-auxiliares`.
Entrada directa máxima 8.000 runas; media solo dentro de raíz
autorizada con `filepath.Clean` + `EvalSymlinks`, sin secretos.

## Ampliación M-304: 60 herramientas más

La versión libre completa suma 60 herramientas locales en 12 familias
de la vida real —hogar, campo, negocio, datos, texto, código, tiempo,
finanzas, educación, viajes, seguridad y energía— a 0 tokens y sin
red. Formulación, estándar de aceptación y límites honestos en
[herramientas-ampliacion-m304.md](herramientas-ampliacion-m304.md).
Escribe `catalogo ampliado` para verlas vivas.

## Catálogo completo, herramienta por herramienta

El inventario completo —cada entrada de `Catalog()` y cada una de
las 120 del catálogo maestro, con alias, descripción, ejemplos en
palabras ordinarias, cómo se invoca, entradas, salida y límites—
vive en [herramientas-catalogo.md](herramientas-catalogo.md),
generado desde el catálogo vivo del binario con
`go run scripts/generar-catalogo-herramientas.go` (y verificado con
`-check`), para que los conteos de esa página sean siempre los del
binario y no una cifra copiada a mano.
