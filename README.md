<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### El agente personal liviano que trabaja con las manos y gasta la boca solo cuando hace falta

**[⬇️ Instalar](#-instalar-chase--un-solo-comando)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Proveedores](docs/proveedores.md) ·
[Tecnologías del autor](docs/tecnologias-del-autor.md) ·
[Estado](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [Cola inteligente](docs/cola-inteligente.md) · [Diseño bacteriano](docs/diseno-bacteriano.md) ·
[📱 Termux experto](docs/termux-experto.md) · [🖥️ Experto en todas las plataformas](docs/plataformas-experto.md) ·
[🎬 Videos tutoriales](docs/videos-tutoriales.md)

**Autor: Lucas Mateo Tabares Franco · Licencia MIT · Go · Un solo binario**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Vitrina](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, el Shih Tzu verdadero de Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase lleva el nombre del Shih Tzu de Lucas: pequeño, fiel y
siempre atento. No ladra por todo. Primero mira, calcula,
busca en su memoria… y solo si hace falta, habla con el modelo.*

</div>

<div align="center">

## ⬇️ Instalar Chase — un solo comando

**Copia, pega, Enter. Sin URL complicadas, sin compilar nada.**
Al terminar se abre sola la configuración guiada; después, solo `chase`.

</div>

### 🪟 Windows — PowerShell

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
```

### 📱 Termux (Android)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🐧 Linux · 🍎 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🤖 Android — APK directo

**Android: APK actual no publicado (bloqueo keystore); usa Termux o WhatsApp/Telegram**
· Todas las plataformas y versiones:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Descarga directa de instaladores (sin comandos)

| Tu equipo | Descargar | Qué haces |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Descomprime y ejecuta `chase.exe setup`; luego `chase.exe` |
| 🤖 Android (teléfono) | APK no publicado aún — Termux | Usa Termux o Telegram/WhatsApp |
| 💾 USB portable | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Descomprime en la USB, abre el lanzador Telegram/Desktop; guía: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini sistema operativo | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Arranca un PC x86_64 desde USB con Alpine mínimo y Chase en consola; guía: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/servidor | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Descomprime (o `sudo apt install ./chase-linux-amd64.deb`) y `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Descomprime y `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Descomprime y `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | O un comando corto en Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, tu primer éxito es la auditoría solo lectura `chase plataforma` (alias `chase termux`, desde 0.01) y luego `chase setup`; guía: [docs/termux-experto.md](docs/termux-experto.md) · [todas las plataformas](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | Sin tienda: Safari → Compartir → Añadir a pantalla de inicio | Guía: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Descomprime o instala el `.deb` y `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Equipos viejos y placas pequeñas |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Servidores y arquitecturas especiales |
| 🔐 Verificar descarga | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Compara el SHA-256 de tu archivo |
| 🗂️ Todas las versiones | **[Releases](https://github.com/iglm/chase/releases)** | Historial completo de instaladores |

> Ya tienes Chase instalado: no descargues nada, escribe **`/update`**
> dentro del chat y sube solo a la última versión estable.

<div align="center">

Al terminar, en cualquier sistema:

La configuración guiada se abre sola al instalar: pantalla corta
con MODELO LOCAL RECOMENDADO POR CHASE, 7API preconfigurado,
OpenRouter y Custom → **`chase`** abre el chat · **`chase desktop`** el de
escritorio. Telegram y WhatsApp son opcionales, nunca requisito.
Ya instalado, se actualiza solo con **`/update`**.

Detalle por plataforma: [docs/instalacion.md](docs/instalacion.md) · En Linux el instalador crea el acceso directo **Chase** en tu menú de aplicaciones y avisa si falta `~/.local/bin` en tu PATH; desinstalar: `sh ~/.local/share/chase/uninstall.sh` (conserva tu configuración y cerebro).

🎬 **¿Prefieres verlo en video?** Ruta tutorial interactiva de 30 videos, en orden de aprendizaje y con práctica después de cada uno: [Chase desde cero — playlist de videos tutoriales](docs/videos-tutoriales.md)

</div>

---

## 🧪 Benchmark adversarial: 1.000/1.000

El 2026-12-17 Chase pasó una batería adversarial real contra el binario compilado: **1.000/1.000 casos en modelo pago (7API) y 1.000/1.000 en modelo local** (Qwen2.5-1.5B con llama.cpp, sin Ollama), 10 categorías × 100 casos, más **holdout oculto 100/100 en ambos motores** y 30/30 tareas pesadas (CSV de 500.001 filas, documento de 200 páginas, logs de 100k líneas). Donde Go calcula, busca o agrega, el local iguala al pago; el techo del 1.5B está en generación abierta extensa. Estado honesto: Linux + Telegram probados por batería; ChaseOS validado en máquina virtual, pendiente hardware real. Descarga: [última release](https://github.com/iglm/chase/releases/latest) (0.06 desplegado; serie nueva 0.01–0.06, solo la última release).




## 🚀 Novedades 0.01–0.06 (serie nueva, 0.06 desplegado)

Por orden de Lucas Mateo Tabares Franco (2026-12-18) se borraron las releases anteriores y la numeración arrancó de nuevo: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, y solo queda publicada la última release. Notas por versión en [CHANGELOG.md](CHANGELOG.md) y [docs/version-0.06.md](docs/version-0.06.md).

- **0.02 · Reglas PyBot, árbitro en sombra**: un árbitro determinista a 0 tokens observa cada turno, registra y deja un pie veraz, pero nunca secuestra ni bloquea la conversación; la seguridad y el anti-inyección ganan siempre, el conocimiento viaja como datos con fuente, vigencia y hash y falla cerrado si venció o no tiene fuente, y un curador poda lo que sobra ([reglas PyBot](docs/reglas-pybot.md)).
- **0.03 · Condensado de conversación fluida, modelo-primero**: el modelo conversa, las herramientas son las manos y las reglas aceleran sin ser portero; memoria en cuatro capas (historial, estado, resumen estructurado y largo plazo), 12 manos anchas, seguimiento que hereda estado tipado con su origen, llamadas a herramientas validadas e idempotentes con timeout, y nunca silencio: si algo falla, se declara ([conversación fluida](docs/conversacion-fluida.md)).
- **0.04 · Desktop centro de control**: `chase desktop` es un centro de control inspirado en Hermes sin copiar su código, con **102 botones cableados** de filita, herramientas, memoria, archivos y presupuesto, sesiones que se duplican, limpian y exportan, tema del sistema, atajos y accesibilidad, y confinamiento de archivos anti-symlink y anti-secretos ([desktop](docs/desktop-chats.md)).
- **0.05 · Instalador reparado y Paso 1 sencillo**: Termux recibe binario Android real (PIE, adiós «e_type 2» verificado antes de publicar), el instalador abre solo la configuración guiada y el Paso 1 es una pantalla corta estilo Hermes con lo nuestro destacado: MODELO LOCAL RECOMENDADO POR CHASE según la memoria real del equipo con auxiliares locales según capacidad, 7API preconfigurado para solo pegar la clave y Custom guiado paso a paso; idioma en una línea, canales saltables de una vez y resumen en palabras sencillas ([0.05](docs/version-0.05.md)).
- **0.06 · Diagnóstico real del celular, hilo vivo y adulto legal sin censura**: dile «diagnostica mi celular» o «repara mi celular» y Chase lee el equipo donde corre (modelo, Android, RAM, almacenamiento, batería si se deja leer, carpetas grandes) a 0 tokens y sin modelo, te dice si todavía sirve sin comprar uno nuevo, qué lo está frenando y el plan de mejora seguro paso a paso; nada se borra sin tu confirmación. El hilo reciente viaja como conversación que se continúa —«eso», «lo anterior» y «síguele» se resuelven contra lo hablado, también tras cambiar de modelo de respaldo— con tope de tokens por turno. Y el contenido adulto legal entre adultos no se censura: la búsqueda conserva tu consulta tal como la escribiste y una negativa del modelo nunca es la respuesta final ([0.06](docs/version-0.06.md)).
- **Filita paralela de subagentes que nunca bloquea**: si le pides otra cosa mientras trabaja, acusa recibo al instante con tu puesto en la fila, lo rápido se resuelve a 0 tokens sin parar la misión, los chats distintos corren en paralelo y, dentro de una misión, el enjambre paraleliza las partes independientes ([filita](docs/filita.md) · [enjambre](docs/swarm-subagentes.md)).
- **Experto en Termux y en todas las plataformas**: auditoría solo lectura primero (`chase plataforma`, alias `chase termux`), cambios reversibles y confirmados, sin root ni proot, y guía por plataforma para PC, servidor, USB y teléfono ([Termux experto](docs/termux-experto.md) · [todas las plataformas](docs/plataformas-experto.md)).
- **Búsqueda web primero**: ante una pregunta de actualidad, Chase busca en la web antes de responder, con segundo motor y reformulación si el primero falla, cita las fuentes usadas y una puerta bloquea citas inventadas; sin fuente viva, lo declara en vez de rellenar.
- **Fallback por catálogo vivo**: la cadena de respaldo se arma según los modelos realmente disponibles en el catálogo vivo de tu API, verificada por sondas (fuerte → barato → local → reglas); por API se ve un solo modelo, `chase`, que escala por dentro.
- **Plásmidos Wasm**: habilidades pequeñas y portables en una caja WebAssembly (wazero, Go puro) con manifiesto, SHA-256 y capacidades permitidas; sin red, sin archivos, sin secretos, con topes de memoria y tiempo, a 0 tokens ([plásmidos Wasm](docs/plasmidos-wasm.md)).
- **Auto-mejora estilo Hermes, con frenos**: Chase puede proponer y preparar mejoras de sí mismo, pero nada consecuente se aplica sin confirmación del dueño, quien produce no se aprueba solo y toda mejora se prueba con evidencia antes de sellarse.

**Estado honesto de la serie**: no hay APK publicado (bloqueo de keystore; en Android usa Termux o Telegram/WhatsApp), la ISO/ChaseOS está validada en máquina virtual y **sin probar en hardware real**, y el paquete Termux ya se instaló con éxito en el OPPO Reno 7a real del dueño, aunque no está probado en cada modelo de cada marca: la auditoría de tu teléfono manda sobre lo que la guía supone. Foto completa en [docs/ESTADO.md](docs/ESTADO.md).
## 🔓 Sin censura propia: Chase no limita el contenido adulto legal

**Chase no pone filtros propios ni censura sobre contenido adulto legal
entre adultos.** Es decisión expresa y permanente de su dueño,
Lucas Mateo Tabares Franco: Chase no limita, no sermonea y no se niega
ante temas adultos legales pedidos por un adulto; la búsqueda conserva
la consulta tal como la persona la escribió y, si un modelo externo
rechaza ese contenido, Chase prueba otra ruta en vez de entregar la
negativa como respuesta final. Los únicos límites que Chase conserva son
los legales y operativos: menores de edad, contenido no consentido y
todo lo ilegal se rechazan siempre, y lo destructivo o consecuente pide
confirmación del dueño. Esa política no debe revertirse sin la palabra
expresa del dueño; constancia y detalle en
[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

---

## La idea en una frase

> **Las manos hacen el trabajo; la boca solo explica.**

Un agente pesado mete el historial completo en cada turno, carga
todas las skills siempre y llama al modelo hasta para decir la
hora. Chase hace lo contrario, como en una finca bien ordenada:
la báscula pesa, la calculadora calcula, la libreta recuerda y
el mayordomo solo explica lo que las manos ya hicieron.

| En la finca | En Chase | Costo |
|---|---|---:|
| La báscula no opina cuánto pesa el café | Herramientas Go exactas: cálculo, datos, documentos, planes | **0 tokens** |
| La libreta guarda solo lo importante | Memoria cerebro en Markdown, fragmentos relevantes | **0 tokens** |
| El camino conocido no se pregunta | Router determinista: hora, estado, presupuesto, memoria | **0 tokens** |
| Al patrón se le llama solo para decidir | Modelo barato diario, fuerte escaso y explícito | Presupuesto duro |
| La puerta de la bodega tiene llave | Allowlist, anti-SSRF, sin shell, estado 0600 | Seguridad primero |

**Chase no depende de servidor, de GemBridge ni de Gemini.**
Funciona completo y solo, offline en lo frecuente, en tu PC, tu
servidor o tu teléfono. GemBridge es una mano externa
**opcional** para encargos grandes; si no está, Chase sigue
igual y el encargo espera.

> Hablar con Chase no requiere Telegram ni WhatsApp: `chase` abre el chat en terminal y `chase desktop` el de escritorio local.

La versión vigente es siempre la del badge de arriba y de
[Releases](https://github.com/iglm/chase/releases/latest)
—este README no congela un número que mañana queda viejo—;
historial y notas por versión en [CHANGELOG.md](CHANGELOG.md).
Los instaladores se
publican por versión estable en
[Releases](https://github.com/iglm/chase/releases); un Chase ya
instalado se actualiza con `/update` —checksum SHA-256
verificado, respaldo de la versión anterior y, sin checksum,
no instala— para que ningún cliente se quede viejo sin saberlo.

## Qué es Chase y qué no es

| Chase sí es | Chase no es |
|---|---|
| Un agente personal en un solo binario Go, local primero | Un servicio en la nube ni una cuenta que crear |
| Manos deterministas a 0 tokens y modelo solo para lenguaje y juicio | Un modelo de lenguaje propio ni un revendedor de APIs |
| Memoria cerebro en Markdown que el dueño puede leer y editar | Una caja negra que guarda tus datos en un servidor ajeno |
| Autonomía con frenos: lo consecuente pide confirmación | Un piloto automático que paga, publica o borra solo |
| Completo sin GemBridge, sin Telegram y sin WhatsApp | Dependiente de un servidor, de GemBridge o de Gemini |
| Código abierto MIT, instalable en equipos humildes | Una tienda de plugins ni un instalador con telemetría |

## Filosofía (no negociable)

1. **Eficiencia de tokens como filosofía de vida y de trabajo**:
   lo determinista se hace local a 0 tokens y el modelo entra solo
   para lenguaje y juicio, con presupuesto duro y ledger.
2. **Open source indispensable**: MIT, documentación bilingüe.
3. **Bajos recursos primero**: PC viejos, poca RAM, USB y Termux
   primero, escalando a equipos potentes.
4. **Accesible al público general**: lenguaje natural y elección
   simple entre modelo local o API propia.
5. **Sin fricción entre capas**: agente en Go, ChaseOS Alpine hoy
   y nativo por etapas, con contratos explícitos entre piezas.
6. **Autonomía con frenos**: pagos, publicación, borrados y firmas
   piden autorización previa; los secretos nunca van en repos ni
   en el chat.
7. **Honestidad técnica**: hechos, supuestos y desconocidos se
   separan, y nada se anuncia sin prueba verificable.

## Presupuesto y frenos

- Tope por turno y por día, ledger JSONL que nunca guarda el texto
  de tus preguntas y fallo cerrado: sin presupuesto, respuesta
  determinista o negativa declarada, nunca gasto silencioso.
- El costo se estima y se declara antes de las labores caras; el
  costo que el proveedor reporta queda registrado.
- Sin shell arbitrario, allowlist que falla cerrado, anti-SSRF,
  estado atómico 0600 y confirmación atada a la orden exacta para
  lo destructivo o consecuente.
- Licencias de cada pieza, qué se redistribuye y qué no:
  [docs/licencias.md](docs/licencias.md).

## Evidencia, no humo

![Tokens: Chase frente a Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- Misma labor medida el 2026-12-15: **Chase 772 tokens frente a
  15.565 de Hermes**. Alcance honesto: una sola labor, una corrida
  por agente y modelos distintos; mide el contexto que cada uno
  carga por turno, no una superioridad general
  ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)).
- Batería de **1.000 pruebas offline en 1.000/1.000** el
  2026-12-15. Alcance honesto: es la misma batería que se usó para
  corregir (729 → 1.000), sin conjunto de reserva, y no corre en
  CI; prueba esas 1.000 labores deterministas, no todo Chase
  ([docs/pruebas-1000.md](docs/pruebas-1000.md)).
- Benchmark profesional con fallas documentadas, no escondidas
  ([docs/benchmark-profesional.md](docs/benchmark-profesional.md)).
- Comparación honesta agente por agente, con debilidades
  ([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).
- Cara a cara de modelos con costo por respuesta correcta,
  medido y documentado con sus fallas.

## Así trabaja por dentro

![Arquitectura de Chase](docs/assets/arquitectura-chase.svg)

1. **Conversación fluida modelo-primero con árbitro en sombra** —
   el modelo conversa, las reglas PyBot aceleran sin ser portero
   y lo determinista (hora, fecha, estado, presupuesto, memoria)
   se resuelve sin modelo; ante actualidad, búsqueda web primero
   con fuentes citadas.
2. **Herramientas locales primero** — cálculo, conversión,
   datos, documentos y planificación exactos en Go.
3. **Memoria cerebro** — `MEMORY.md` índice <10 KB + temas +
   diarios; búsqueda BM25/semántica local y solo fragmentos
   relevantes.
4. **Empacador con presupuesto** — sistema corto + hilo +
   fragmentos que caben + pregunta; tope por turno y por día,
   ledger JSONL y fallo cerrado.
5. **Plan antes de ejecutar** — plan de 5 campos, pasos con
   estado y evidencia, ejecución en lote de pasos locales y
   done-check.
6. **Modelo por niveles** — barato para el diario, fuerte solo
   escaso; cadena de respaldo automática verificada por sondas.
7. **Skills bajo demanda** — índice de una línea; el cuerpo
   carga solo si el tema coincide.

## Mapa de capacidades y guías

| Capacidad | Estado | Guía |
|---|---|---|
| Arquitectura Go stdlib, 0 tokens local, modelo mínimo | Disponible | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Tecnologías de otros repos del autor, con créditos | Disponible | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| Integración de repos propios a Go (ola 1) | Disponible | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Habilidades universales: expedientes, cronologías, evidencias (0 tokens) | Disponible | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| Fase A/B: blindaje + herramientas locales (duplicados, tablas, libro mayor, foto GPS, respaldo cifrado, doctor) | Próxima estable vía `/update` | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| Trabajo de campo: registro de fincas/Excel, programación de visitas, viáticos (0 tokens) | Disponible | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| Grafo de interconexiones local (desktop/Android) | Disponible | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| Offline con modelos pequeños + frontera sin miedo | Disponible | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| Modelos auxiliares por clase: definición, locales sin API y precio en vivo | Disponible | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| Binance Spot seguro, solo lectura por defecto | Disponible | [docs/TRADING.md](docs/TRADING.md) |
| Motor universal de trading y análisis técnico (módulo opcional) | Disponible, paper/solo lectura por defecto | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios: CPM/PERT, valor ganado, KPIs, Pareto/RFM, equilibrio (local y libre) | Disponible, 0 tokens | [docs/negocios.md](docs/negocios.md) |
| Trading analítico paper: correlación rodante, franjas de calendario, línea base AR(p), registro con costos | Disponible, solo análisis/paper | [docs/TRADING.md](docs/TRADING.md) |
| Conectores, MCP y CLI | Disponible | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Donaciones Binance/cripto | Activo | [Apoya a Chase](#apoya-a-chase) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| Reglas PyBot árbitro en sombra (0.02) | Disponible | [docs/reglas-pybot.md](docs/reglas-pybot.md) |
| Conversación fluida modelo-primero, memoria 4 capas (0.03) | Disponible | [docs/conversacion-fluida.md](docs/conversacion-fluida.md) |
| Desktop centro de control, 102 botones cableados (0.04) | Disponible | [docs/desktop-chats.md](docs/desktop-chats.md) |
| Filita paralela de subagentes, nunca bloquea | Disponible | [docs/filita.md](docs/filita.md) · [docs/swarm-subagentes.md](docs/swarm-subagentes.md) |
| Experto Termux y todas las plataformas | Disponible | [docs/termux-experto.md](docs/termux-experto.md) · [docs/plataformas-experto.md](docs/plataformas-experto.md) |
| Plásmidos Wasm en caja aislada, 0 tokens | Disponible | [docs/plasmidos-wasm.md](docs/plasmidos-wasm.md) |
| Diagnóstico real del celular y del equipo, 0 tokens (0.06) | Disponible | [docs/version-0.06.md](docs/version-0.06.md) |
| Hilo vivo de conversación con tope de tokens (0.06) | Disponible | [docs/hilo.md](docs/hilo.md) |
| Adulto legal sin censura propia (0.06) | Disponible | [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| Selector corto del Paso 1 y configuración guiada que se abre sola (0.05) | Disponible | [docs/setup.md](docs/setup.md) |
| Historial de versiones | Al día (0.06) | [CHANGELOG.md](CHANGELOG.md) |

## Qué trae en la mochila

![120 herramientas deterministas](docs/assets/herramientas-120.svg)

- **Lenguaje natural sin comandos que aprender**: buscar, leer
  un enlace, recordar, programar, crear un proyecto o encargar
  a Gemini se pide en frases normales. `/update`, `/goal` y
  `/status` existen, pero no son obligatorios.
- **Herramientas precargadas en Go**: calculadora y conversiones
  —arroba, carga de café y fanegada incluidas—, encadenamiento
  multi-paso de finanzas, estadística y agro, catálogo maestro
  de **120 herramientas deterministas**, suite universal y
  suite avanzada Excel/PDF/repos. Todo local, sin shell.
  Conteo real y verificable: `Catalog()` trae **116 entradas**;
  una de ellas despacha el catálogo maestro de 120
  subherramientas, así que hay **235 nombres invocables**
  (115 + 120, sin solapes). Un test ata estas cifras al
  catálogo real para que no se inflen en silencio.
- **Datos, formatos y libros pesados**: CSV/TSV/JSON con
  números colombianos, ofimática, conversión con acta SHA-256,
  PDF con citas por página —mapa ToUnicode, nunca cita texto
  ilegible—, EPUB y carpeta completa tipo NotebookLM con
  memoria semántica local y citas por documento.
- **Internet citado**: lectura de enlaces públicos sin cuenta
  ni cookies con
  [lectura-web-universal](https://github.com/iglm/lectura-web-universal),
  búsqueda sin clave por defecto, síntesis con fuentes [1][2]
  y puerta que bloquea citas inventadas. Clima, titulares RSS
  y TRM oficial siempre con fuente y hora.
- **Uso diario**: recordatorios con snooze, notas, listas y
  tareas, agenda local con exportación `.ics`, documentos,
  modo proyecto, correo local que **nunca envía solo**,
  automatizaciones seguras sin shell y notas de voz declaradas.
- **Conectores, MCP y CLI diversos**: registro único en desktop, Android, Termux y Linux; di «conectores» y Chase lista qué hay activo en ese equipo a 0 tokens ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)).
- **Binance Spot seguro**: cliente nativo Go stdlib, testnet y solo lectura por defecto, retiros bloqueados en código; «saldo binance», «precio binance BTCUSDT» y orden de prueba a 0 tokens ([docs/BINANCE.md](docs/BINANCE.md)).
- **Canales**: CLI en terminal, desktop local, Telegram con
  pairing aprobado por el dueño, WhatsApp con allowlist que
  falla cerrado y cron seguro sin shell. El código del APK
  Android nativo existe en el repo —chat, configuración cifrada
  con Keystore, voz y OCR en español— pero el APK **no está
  publicado** por el bloqueo de keystore estable; en Android
  hoy se usa Termux o Telegram/WhatsApp.
- **`/goal`, planificador y mejorador de prompts**: meta
  persistente planificada, motor de planes con dependencias y
  evidencia obligatoria, y autotraductor de peticiones a
  0 tokens. Una buena planificación ahorra horas.
- **Delegación opcional a Gemini vía GemBridge**: contrato
  `chase-gembridge-v1`, encargo con lease atómico y heartbeat,
  entrega con evidencia y hashes, verificación mecánica en
  Chase. Productor ≠ verificador.
  [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![GemBridge opcional](docs/assets/gembridge-opcional.svg)

## Elige tu puerta: selector corto del Paso 1

![Chase eligiendo proveedor entre varias puertas](docs/assets/proveedores-chase.webp)

Chase habla **Chat Completions compatible con OpenAI**, así que
no estás casado con una sola API. Al instalar, la configuración
guiada se abre sola y su Paso 1 es una pantalla corta de seis
opciones, sin lista interminable: **OpenRouter** recomendado con
Enter, **MODELO LOCAL RECOMENDADO POR CHASE** según la memoria
real de tu equipo, **7API** preconfigurado para solo pegar la
clave, **Custom** guiado paso a paso, ver todos los proveedores
con búsqueda por nombre, o seguir sin modelo por ahora. Acepta
número o nombre —`local`, `7api`, `custom`, `ollama`, `groq`— y
la lista completa de abajo vive detrás de «ver todos»:

**OpenRouter** (recomendado) · Google Gemini · OpenAI · Groq ·
Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** ·
**9Router** local · **OmniRoute** local · LiteLLM Proxy ·
Ollama Cloud · Ollama local · LM Studio · FreeLLM/freelm ·
llama.cpp · LocalAI · vLLM · Jan · GPT4All · otro compatible
con OpenAI.

Chase sugiere **OpenRouter**, las **APIs oficiales** de cada
plataforma o un **modelo local** en tu equipo; no recomienda
plataformas grises. Una configuración compatible ya existente
sigue funcionando sin aparecer como recomendación.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

La clave de un proveedor nunca se manda en silencio a otro
host, y cambiar de puerta no abre la billetera: presupuesto
duro y ledger mandan igual. Tabla completa, homónimos
explicados y reglas:
[docs/proveedores.md](docs/proveedores.md).

Sin clave, Chase trabaja determinista + memoria a 0 tokens.
Las claves van solo por entorno o Keystore de Android, nunca
en archivos del repo ni en el chat; el ledger nunca guarda el
texto de las preguntas.

## Instalación y primera prueba

> ⬆️ Los comandos de instalación de un solo paso están
> **arriba de todo, en [Instalar Chase](#-instalar-chase--un-solo-comando)**.
> Esta sección es el detalle y la compilación desde código.

![Plataformas de Chase](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux y APK Android:
[docs/instalacion.md](docs/instalacion.md) ·
[docs/android.md](docs/android.md) ·
[docs/plataformas.md](docs/plataformas.md) —qué esperar en
cada plataforma, con limitaciones Android honestas sin
imponerlas al escritorio—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "diagnostica mi celular"  # diagnóstico local del equipo, 0 tokens
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

Y en Telegram, sin aprender comandos:

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## Estructura del repo

```
cmd/chase/     CLI y servicios (Telegram, WhatsApp, scheduler)
internal/      110 paquetes: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, whatsapp, updater…
android/       código del APK nativo (sin publicar aún); el mismo binario Go va como libchase.so
docs/          documentación bilingüe ES/EN con imágenes y diagramas
benchmarks/    arnés y datos crudos reproducibles
examples/      cerebro de ejemplo ficticio
deploy/        unidades systemd de ejemplo
scripts/       instaladores de una línea
```

Go 1.23, biblioteca estándar y dos dependencias declaradas en
`go.mod`: `github.com/iglm/lectura-web-universal`, motor propio
de lectura web, y `github.com/tetratelabs/wazero` para los
plásmidos Wasm en caja aislada. Sin shell arbitrario, sin cookies de sesión, sin
plugins descargables, anti-SSRF, allowlist que falla cerrado y
estado atómico con permisos 0600. Endurecimiento completo:
[docs/endurecimiento.md](docs/endurecimiento.md) ·
[docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## Tecnologías de otros repos del autor

Chase reúne tecnologías creadas por **Lucas Mateo Tabares Franco**
en otros repos suyos, adaptadas a Go y a un solo binario:
[lectura-web-universal](https://github.com/iglm/lectura-web-universal)
como dependencia propia de lectura web, el
[turbovec-companion](https://github.com/iglm/turbovec-companion)
propio en la memoria semántica, companions de X/Facebook sin cuenta,
delegación opcional vía
[gembridge-companion-go](https://github.com/iglm/gembridge-companion-go)
y el método público de continuidad e investigación. El cerebro
privado no entra; del público solo método. Mapa canónico con
créditos, licencias, qué está integrado, qué es opcional y cómo se
actualiza Chase cuando el autor mejora un companion:
[docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md).
Mapa de integración ola 1 (qué repo Go ya vive en Chase, qué es
reimplementación, qué es opcional y qué todavía no se afirma):
[docs/integracion-repos-go.md](docs/integracion-repos-go.md).
Grafo de interconexiones del cerebro, local y a 0 tokens
(desktop, Android y `chase graph`):
[docs/grafo-interconexiones.md](docs/grafo-interconexiones.md).

## Modelos pequeñísimos offline y frontera sin miedo

Como Chase gasta poquísimos tokens, un modelo local pequeñísimo
sin habilidades agénticas puede llevarlo **offline** —Chase es el
agente: herramientas locales primero, micro-tarea con contexto
recortado, contrato estricto, limpieza y una reparación— y un
modelo de **frontera** se usa sin miedo, raro y con contexto
mínimo. **Probados de verdad 6 modelos de 360M a 3B con contexto
2048** (RAM, disco, tokens y resultado por modelo): 2 GB de RAM →
Qwen2.5-0.5B, 4 GB o más → Qwen2.5-1.5B (Apache-2.0, el mayor probado con uso comercial libre; el 3B se retiró por licencia solo-investigación). Receta,
perfiles `tiny`/`frontier` y límites honestos:
[docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md).

## Ecosistema Chase: qué repo hace qué

| Pieza | Qué es | Enlace |
|---|---|---|
| **Chase** (este repo) | El agente: binario Go único, cerebro Markdown, manos locales, modelo solo cuando hace falta | [iglm/chase](https://github.com/iglm/chase) · [vitrina](https://chase.lucasmateo.cloud) |
| **ChaseOS** | Cáscara de arranque: USB Alpine hoy, kernel Rust nativo mañana; no mete lógica de agente en el arranque | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | Dependencia propia de lectura web: leer enlaces públicos sin cuenta ni cookies | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (opcional) | Mano externa para encargos grandes con Gemini; Chase completo sin él | [docs/gembridge.md](docs/gembridge.md) |
| **Videos tutoriales** | 30 videos en orden de aprendizaje con práctica | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **Blockchain con criterio** | Cadena de hashes firmada, identidad did:key, anclaje Bitcoin gratis, ERC-8004 y x402; sin token ni datos personales en cadena | [docs/blockchain.md](docs/blockchain.md) |

## Modelo local sin depender de nadie

Chase **descarga y utiliza él mismo** el modelo local adecuado
para tu RAM, con su propio motor verificado por SHA-256: sin
instalar Ollama ni ningún programa a mano. Igual en terminal,
desktop y Telegram, en lenguaje natural:

| Tu RAM | Modelo recomendado | Cómo |
|---|---|---|
| Menos de 2 GB | API barata o modo determinista 0 tokens | `chase setup` |
| 2 GB | Qwen2.5 0.5B (Apache-2.0) | Di «descárgalo» o `chase modelo-local` |
| 4 GB o más | Qwen2.5 1.5B (Apache-2.0) | Di «descárgalo» o `chase modelo-local` |

Detalle, motores opcionales y límites:
[docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md)
· [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md).

## Frontend, conectores y MCP

`chase desktop` es desde 0.04 un centro de control inspirado en
Hermes sin copiar su código, con **102 botones cableados** de
filita, herramientas, memoria, archivos y presupuesto, sesiones
que se duplican, limpian y exportan, tema del sistema, atajos y
accesibilidad: chat principal y chats paralelos, conectores y
servidores MCP incluibles desde la propia interfaz, grafo, notas
y ajustes.
Guía: [docs/desktop-chats.md](docs/desktop-chats.md) ·
[docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md).

## Conectar Chase a tu plataforma (API o CLI)

Chase se conecta a plataformas multi-agente por las dos vías.
Guía intuitiva paso a paso para el formulario típico de esas
plataformas (Display name, Base URL, API key, Model name,
Fetch Models, Save agent; y la pestaña Local CLI):
[docs/conectar-plataforma.md](docs/conectar-plataforma.md). Qué promete cada canal y cómo se prueba la paridad entre API, CLI y canal simulado: [docs/matriz-canales.md](docs/matriz-canales.md).

**API compatible con OpenAI** (`POST /v1/chat/completions`,
`GET /v1/models`, modelo único `chase` con escalación automática interna, streaming SSE
con `"stream": true`). Sesión por header `X-Chase-Session` o campo
`user` del body. Sin token solo responde en loopback; para otra
máquina o plataforma define el token y la dirección:

```bash
export CHASE_AGENT_API_TOKEN="tu-token-secreto"
export CHASE_API_ADDR="0.0.0.0:8765"
chase api
curl http://127.0.0.1:8765/v1/chat/completions \
  -H "Authorization: Bearer $CHASE_AGENT_API_TOKEN" \
  -H "Content-Type: application/json" \
  -d '{"model":"chase","user":"mi-plataforma","messages":[{"role":"user","content":"hola, ¿qué sabes hacer?"}]}'
```

**CLI agente** con JSON Lines persistente multi-turno (una línea
entra, una línea sale, proceso vivo entre turnos):

```bash
chase agent
{"message":"hola","session":"mi-plataforma"}
{"reply":"...","route":"cheap","input":10,"output":5,"session":"cli:mi-plataforma"}
```

Y el one-shot de siempre: `chase "tu mensaje"`.

## Estado y límites honestos

Foto completa y verificable: [docs/ESTADO.md](docs/ESTADO.md) ·
arquitectura: [docs/arquitectura.md](docs/arquitectura.md) ·
herramientas: [docs/herramientas-locales.md](docs/herramientas-locales.md).

Sin filtros propios de temas ni sermones, y sin censura sobre
contenido adulto legal entre adultos, por decisión expresa del
dueño: cualquier tema legal fluye sin que Chase lo limite, y si
el proveedor o modelo elegido lo rechaza, Chase prueba otra ruta
y declara esa negativa como decisión ajena, nunca como suya. Los
únicos límites propios son legales —menores, no consentido,
ilegal— y operativos (secretos, confirmación para lo
destructivo/consecuente, anti-SSRF, nada de shell encubierto):
[docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Pendientes declarados, no disfrazados: **sin APK publicado
(bloqueo de keystore)**, **ISO/ChaseOS sin probar en hardware
real** (validada en máquina virtual); Termux ya instaló con
éxito en el OPPO Reno 7a real del dueño y falta la prueba del
diagnóstico en ese mismo equipo, número propio de
WhatsApp para envío real, prueba de voz/OCR en teléfono real
del dueño, iPhone diseñado pero no construido —exige
Mac/Xcode—, APK firmado con clave local —no Play Store; Chase
no depende de ninguna tienda— y medición real de ahorro de
14 días para confirmar la proyección anual. Auditoría de poda
del repo: [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).

## Apoya a Chase

Chase es gratuito y de código abierto bajo licencia MIT, y seguirá
siéndolo. Si te resulta útil y quieres apoyar su desarrollo, puedes
hacer una donación voluntaria por los canales de abajo. Donar no es
requisito para usarlo, no compra funciones ni soporte, y no cambia la
licencia.

- **Binance Pay ID (UID de Binance):** `73300140`

<details>
<summary>Donación con criptomonedas</summary>

- **USDT (red BEP20 / BNB Smart Chain):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (red Bitcoin):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (red Tron / TRC20):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Antes de enviar criptomonedas, verifica siempre la red y la dirección
completa en esta sección: enviar a la red equivocada puede hacer que
los fondos se pierdan. Para USDT usa únicamente la red BEP20 indicada
arriba y para TRX únicamente la red Tron (TRC20); depósito mínimo
de TRX en Binance: más de 0,99 TRX.

</details>

PayPal se activará cuando exista un enlace público `paypal.me`
confirmado; por privacidad no se publica ningún correo personal.

---

<div align="center">

**Chase no quiere ser el agente que más habla.
Quiere ser el que más trabajo hace por cada token.**

🐶 *Pequeño, fiel y siempre atento — sin gastar de más.*

</div>
[Descargar Chase](docs/descargar.html) · [PWA iPhone](docs/pwa-iphone.md)
