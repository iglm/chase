# Chase para Android (APK nativo)

[Español](android.md) · [English](android.en.md)

Chase también vive en el teléfono como **app Android**, sin
Termux, sin servidor y sin comandos que aprender. El binario Go
real de Chase va embebido en el APK (`libchase.so`, arm64-v8a: los
teléfonos reales) y la app muestra **la misma interfaz desktop de
Windows adaptada a pantalla de celular**: mismo diseño, mismas
secciones y capacidades visibles, con una sección «En este
teléfono» dentro de la misma barra lateral para configurar, estado,
Telegram/cron, hablar, escuchar, leer foto, ahorro de 14 días y
grafo nativo. No hay una interfaz paralela. La memoria cerebro, el
ledger de tokens, los encargos y el cron viven en el almacenamiento
privado de la app.

## Instalar

Descarga `Chase.apk` desde
[Releases](https://github.com/iglm/chase/releases) y ábrelo en el
teléfono (Android pedirá permitir instalar desde esa fuente la
primera vez). Requiere Android 8.0+ (API 26). Verifica el SHA-256
publicado junto al APK. Para actualizar, instala el APK nuevo
encima del anterior: con la clave estable tus datos y tu
configuración se conservan, sin desinstalar nada.

## Usar

1. Abre Chase; verás la misma interfaz desktop adaptada al celular. Si ya tienes Chase configurado en Termux en ese teléfono, la APK lo detecta sola: pide el permiso de comandos de Termux al abrir y, al concederlo, importa tu configuración (cualquier proveedor del catálogo, cifrada en el Keystore, sin pisar una configuración propia) y entra con modelo, sin configurar nada otra vez; el botón «Importar configuración de Termux» lo repite cuando quieras. Sin Termux, en la barra lateral, sección **En este teléfono**, toca **Configurar**: clave OpenRouter (recomendado) u oficial/local, token de tu bot
   propio de Telegram (BotFather) y tu ID numérico de dueño. Las
   claves se guardan **cifradas con el Keystore de Android** y solo
   entran al proceso de Chase; sin clave de modelo responde determinista
   y desde la memoria, 0 tokens.
2. Escríbele natural: «busca quién es…», pégale un enlace,
   «recuérdame mañana a las 7…», «encárgale a Gemini que…» o un
   texto largo (se parte en trozos bajo presupuesto).
3. **Telegram/cron** enciende el servicio en primer plano
   (notificación visible, como exige Android): el bot atiende por
   Telegram y los cronjobs corren solos desde el teléfono. Tócalo
   otra vez para detenerlo.

Búsqueda web en el teléfono: configura tu SearXNG propio o una
clave Brave/Tavily en Configurar; leer enlaces funciona sin eso.

## Compilar desde el código

Sin Gradle: Go + JDK 17+ + Android SDK (platform 35, build-tools
35).

```bash
bash android/build-apk.sh   # -> android/dist/Chase.apk + .sha256
```

El script compila Chase para `android/arm64`, lo
embebe como librería nativa, compila la UI Java con `javac`, dexea
con `d8`, empaqueta con `aapt2`, alinea y firma con `apksigner`.
Sin `CHASE_KEYSTORE` genera una clave local de depuración; para
publicar en Play se firma con la clave del dueño
(`CHASE_KEYSTORE`, `CHASE_KEYSTORE_PASS`, `CHASE_KEY_ALIAS`) y se
genera el AAB con la ficha completa. La CI
(`.github/workflows/android.yml`) construye y verifica el APK en
cada cambio de `android/`, `cmd/` o `internal/`.

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## API, modelo y respaldo automático

En **Configurar** eliges el proveedor en una **lista desplegable**:
**OpenRouter viene recomendado**, y también están las APIs oficiales, 9Router
local, OmniRouter.app, Google, OpenAI, Groq, Together, DeepSeek,
Mistral, xAI, OmniRoute local, LiteLLM, Ollama Cloud/local,
LM Studio y otro compatible con OpenAI. Al elegir se rellenan URL
base y modelo inicial, editables. Los locales deben estar corriendo
y alcanzables desde el teléfono. Tabla: [proveedores.md](proveedores.md). Puedes agregar **modelos de respaldo** en la misma
API (separados por coma) y **otras APIs de respaldo**
(`https://api.ejemplo.com/v1|modelo|clave`, separadas por `;`): si
la principal falla (red, clave, límite, 5xx), Chase prueba la
cadena solo, en orden, como Hermes. En Android el DNS también va
corregido: si el resolver del sistema no existe o apunta a
loopback (`[::1]:53`), Chase usa DNS público (o `CHASE_DNS`).

La búsqueda web viene **encendida por defecto** en el APK (DuckDuckGo Lite + Wikipedia, sin clave); SearXNG/Brave/Tavily propios solo la mejoran.

En **Configurar** también puedes agregar la **API de Google** (tier
gratis oficial) como respaldo con su clave de AI Studio y modelo
(`gemini-3.1-flash-lite` por defecto). Es solo una opción de
compatibilidad: **OpenRouter sigue siendo el recomendado**. Una sola
clave/cuenta, sin rotar ni evadir cuotas.

## Voz, OCR y ahorro en el teléfono

En la misma interfaz, sección **En este teléfono**: **🎙 Hablar** (dictado del sistema, en el dispositivo cuando el teléfono lo ofrece), **🔊 Escuchar** (lectura local), **📷 Leer foto** (OCR Tesseract en el teléfono cuando su payload viene empaquetado en la versión estable; sin motor se declara y la foto no sale del teléfono) y **Ahorro 14 días** (medición real del ledger). Diseño, límites honestos y por qué no ML Kit en este build: [voz-ocr-android.md](voz-ocr-android.md) · [medicion-ahorro.md](medicion-ahorro.md).

## Cableada a Termux

La APK también usa Termux:API por el puente oficial RUN_COMMAND (panel 📱 Termux con semáforos, frenos y modo pánico) y agarra tu configuración de Termux automáticamente al conceder el permiso, probado en el OPPO Reno7 del dueño (0.43, 2026-12-21: «sirvió»): [apk-termux.md](apk-termux.md).
