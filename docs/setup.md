# Instalador guiado de Chase (`chase setup`)

[Español](setup.md) · [English](setup.en.md)

Como en Hermes: quien instala Chase no tiene que saber qué variable
va dónde. El asistente va mostrando cada paso y pidiendo cada dato,
en 20 idiomas —español (Enter, por defecto), inglés, portugués, francés,
alemán, italiano, neerlandés, ruso, chino, japonés, camboyano (jemer),
coreano, hindi, árabe, vietnamita, tailandés, indonesio, turco, polaco y
ucraniano— o cualquier otro escribiendo su código ISO (queda guardado en
`CHASE_LANG`, Chase responde en ese idioma y el asistente sigue en inglés,
declarado en pantalla). El idioma elegido se guarda en `CHASE_LANG` y se
aplica después en el chat: saludo, ayuda, gracias, hora y demás mensajes
principales deterministas en ese idioma (0 tokens) y respuestas del modelo
en ese idioma por defecto; el estado detallado sigue en español/inglés
(inglés si el idioma elegido no es español). Al final escribe un solo archivo de entorno
con permisos 600.

```bash
go build -o chase ./cmd/chase
./chase setup                      # pregunta idioma y guía todo
./chase setup -setup-lang en       # directo en inglés
./chase setup -setup-lang km       # directo en camboyano (ru, zh, ja… igual)
./chase setup -setup-out /etc/chase/chase.env
```

## Los 4 pasos

1. **Modelo.** Pantalla corta: OpenRouter recomendado, **MODELO
   LOCAL RECOMENDADO POR CHASE** según tu RAM, 7API preconfigurado,
   Custom guiado, todos los proveedores detrás de «ver todos» o sin
   modelo por ahora. Si eliges el modelo local, antes de la descarga
   grande Chase ofrece los **modelos auxiliares** en lenguaje
   sencillo: texto auxiliar, decisiones y memoria por significado
   con el mismo motor local sin descarga extra, y reordenamiento
   solo si la RAM alcanza. En rutas API también ofrece auxiliares:
   especialistas reales del catálogo del proveedor cuando existen, o
   el modelo diario como texto auxiliar y decisiones, sin inventar
   embeddings ni reordenamiento a ciegas. La descarga local en
   Termux/Android usa DNS público de respaldo si el resolvedor del
   sistema apunta a un servidor local inexistente, reintenta,
   reanuda lo ya bajado y verifica tamaño y SHA-256. Tabla:
   [proveedores.md](proveedores.md).
2. **Telegram.** Explica crear el bot propio con @BotFather
   (`/newbot`, usuario terminado en `bot`, nunca reutilizar el token
   de Hermes ni de otro bot en marcha), pide el token oculto, el ID
   del dueño (aprueba usuarios con `/approve`, como Hermes) y IDs
   aprobados extra opcionales. Si no sabes tu ID, se deja vacío y
   Chase te lo dice al escribirle `/start`.
3. **GemBridge (opcional).** URL MCP, token oculto opcional y lista
   de herramientas opcional. Sin GemBridge, Chase trabaja 100 %
   local; con él, gana manos en el servidor sin depender de él.
4. **Memoria y registro.** Carpeta del cerebro y archivo ledger de
   tokens (`CHASE_CEREBRO` / `CHASE_LEDGER`, que el binario respeta
   como valores por defecto).

Enter acepta el valor entre `[corchetes]`. Todo valor se valida en
el momento (URL https —http solo en localhost—, formato de token de
Telegram e IDs numéricos) y si algo está mal
el asistente lo dice y vuelve a preguntar, sin abortar.

## Prueba de conexión y resumen

Antes de guardar, el asistente ofrece probar la API (`GET /models`
con la clave, sin gastar tokens de modelo) y Telegram (`getMe`,
muestra el usuario del bot). Si algo falla, avisa y pregunta si
guardar igual: se corrige después reejecutando el instalador.

El resumen final muestra cada variable con los secretos
**enmascarados** (solo la cantidad de caracteres). Ningún secreto
se imprime en pantalla, en errores ni en registros.

## El archivo que escribe

- Ruta por defecto `chase.env` (cambiable con `-setup-out`).
- Permisos **600**, escritura atómica (temporal + renombre).
- Si ya existía, pregunta antes de reconfigurar y guarda una copia
  `chase.env.bak-AAAAMMDDHHMMSS` también con 600
  (`-setup-force` omite la pregunta, no la copia).
- Formato `CLAVE='valor'`, listo para cargar en la shell o como
  `EnvironmentFile` de systemd:

```bash
set -a; . ./chase.env; set +a
./chase "¿qué hora es?"     # determinista, 0 tokens
./chase -telegram           # si conectaste Telegram
```

En servidor: `./chase setup -setup-out /etc/chase/chase.env` y
reiniciar el servicio. El archivo nunca va al repo: `.env.example`
trae solo los nombres de variables.

**Respaldo automático:** en el paso 1 también puedes dejar modelos
de respaldo en la misma API (`CHASE_FALLBACK_MODELS`) y otras APIs
compatibles (`CHASE_FALLBACKS`, formato `base|modelo|clave`
separadas por `;`). Si la principal falla, Chase prueba la cadena
en orden, como Hermes, con tope de 5 intentos.

**API de Google (opción de compatibilidad):** el recomendado es **OpenRouter** (o una API oficial/local).
La API de Google (tier gratis oficial, clave de AI Studio) solo entra
si tú la eliges en el paso 1 o la agregas como respaldo
(`GEMINI_API_KEY`, modelo `CHASE_GEMINI_MODEL`, por defecto
`gemini-3.1-flash-lite`, endpoint oficial compatible con OpenAI).
Respeta los límites del tier gratis: una sola clave/cuenta, sin
rotación ni evasión de cuotas; un 429 activa el circuit breaker.

Con OpenRouter, el instalador muestra un selector de modelos (diario y fuerte opcional); Enter acepta el automático y la última opción permite escribir otro ID exacto.
