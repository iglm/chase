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

**Android: [⬇️ Descargar Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** — APK firmado con la clave estable de Chase; ábrelo en tu teléfono y permite instalar desde el navegador si Android lo pide.
· Todas las plataformas y versiones:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Descarga directa de instaladores (sin comandos)

| Tu equipo | Descargar | Qué haces |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Descomprime y ejecuta `chase.exe setup`; luego `chase.exe` |
| 🤖 Android (teléfono) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/latest/download/Chase.apk)** | Descarga, abre el archivo e instala; si tenías una APK vieja de Chase, desinstálala primero |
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
escritorio. Telegram es opcional, nunca requisito. Antes de la descarga grande del modelo local, la configuración guiada ofrece los modelos auxiliares según tu RAM.
Ya instalado, se actualiza solo con **`/update`**.

Detalle por plataforma: [docs/instalacion.md](docs/instalacion.md) · En Linux el instalador crea el acceso directo **Chase** en tu menú de aplicaciones y avisa si falta `~/.local/bin` en tu PATH; desinstalar: `sh ~/.local/share/chase/uninstall.sh` (conserva tu configuración y cerebro).

🎬 **¿Prefieres verlo en video?** Ruta tutorial interactiva de 30 videos, en orden de aprendizaje y con práctica después de cada uno: [Chase desde cero — playlist de videos tutoriales](docs/videos-tutoriales.md)

</div>

---


## 🧪 Benchmark adversarial: 1.000/1.000

El 2026-12-17 Chase pasó una batería adversarial real contra el binario compilado: **1.000/1.000 casos en modelo pago y 1.000/1.000 en modelo local** (Qwen2.5-1.5B con llama.cpp, sin Ollama), 10 categorías × 100, holdout oculto 100/100 en ambos motores y 30/30 tareas pesadas. Donde Go calcula, busca o agrega, el local iguala al pago. Estado honesto: Linux + Telegram probados por batería; ChaseOS validado en máquina virtual, pendiente hardware real.

## 🚀 Novedades 0.33 — herramientas locales fortalecidas
## 🚀 Novedades 0.36 — descubrimiento de herramientas sin modelo

«herramientas», «ayuda sha256» y «busca herramienta fertilizante» responden a 0 tokens con o sin modelo, antes de la búsqueda viva. Catálogo vivo: 128 entradas, 247 nombres, documentado en [docs/herramientas-catalogo.md](docs/herramientas-catalogo.md). Detalle: [docs/version-0.36.md](docs/version-0.36.md).

## 🚀 Novedades 0.34 — /status y /restart reales, set completo de comandos

Catálogo vivo documentado herramienta por herramienta (128 entradas, 247 nombres invocables) en [docs/herramientas-catalogo.md](docs/herramientas-catalogo.md), generado desde el código con compuerta de verificación. Batería adversaria de 317 casos que cazó y reparó 3 defectos (conversación secuestrada, signo negativo perdido, salida JSON sin tope). Descubrimiento a 0 tokens: «herramientas», «ayuda sha256», «busca herramienta fertilizante». Detalle: [docs/version-0.33.md](docs/version-0.33.md).

## 🚀 Novedades 0.32 — gestión general: contabilidad, notas y caficultores

Chase lleva la contabilidad de la finca o de cualquier negocio y gestiona notas y contactos/caficultores, en palabras ordinarias a 0 tokens: «vendí café por 2 millones en el lote 3», «me deben 500 mil», «balance de este mes», «mis caficultores». Ingresos/gastos por categoría y lote, cuentas por cobrar/pagar con abonos, balance y flujo, contactos con fincas, visitas y compromisos, respaldo con sha256 y restauración validada, datos locales por usuario. Detalle: [docs/version-0.32.md](docs/version-0.32.md).

## 🚀 Novedades 0.31 — /status y /restart reales, set completo de comandos

Registro central único de 23 comandos que genera ayuda, menú de Telegram, lista de WhatsApp y plantillas del desktop, todos también en palabras ordinarias («reiníciate», «¿cómo estás de salud?»). `/restart` se reinicia de verdad y avisa al volver al mismo chat; `/status` muestra salud probada con último fallo real, motor local sondeado y RAM; `/doctor` diagnostica con sondas reales. Detalle: [docs/comandos.md](docs/comandos.md) · [docs/version-0.31.md](docs/version-0.31.md).

## Novedades 0.30 — oleadas 2, 3 y 4: 117 capacidades nuevas

Cosecha de paquetes Python a Go nativo, sin portar paquetes enteros ni meter un intérprete Python: **117 capacidades** (102 evaluadas + 15 nuevas de campo y editorial) en 12 módulos internos, solo biblioteca estándar, sin cgo ni dependencias nuevas, cada una con paridad probada contra Python como oráculo.

- **Documentos:** PDF extraer/unir/dividir/generar, Excel xlsx, Word docx, PowerPoint pptx, parseo OCR.
- **Texto y web:** Markdown→HTML, frontmatter, artículo limpio, RSS/Atom, detección de idioma, TF-IDF, TextRank, entidades, legibilidad Fernández-Huerta, DOI/ISBN/ORCID/BibTeX.
- **Red y formatos:** HTTP con reintentos, sitemaps, robots, DNS, subredes IP, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, YAML seguro, TOML, XML/XPath, CSV colombiano, protobuf, MessagePack, plantillas, monitoreo.
- **Campo:** unidades, finanzas VPN/TIR, festivos de Colombia, recurrencias, grados-día, ET0 Penman-Monteith, balance hídrico, NPK, enmiendas, riego, suelo USDA, calidad de agua FAO 29, fenología BBCH.
- **Media y utilidades:** imágenes, EXIF, WAV, QR y códigos de barras propios, cripto/TOTP, compresión anti zip-slip, MIME, ICS, vCard, formato es-CO.
- **Aprendizaje y optimización:** k-medias, kNN, CART, bosque, logística, Naive Bayes, PCA/SVD, DBSCAN, validación cruzada; Holt-Winters, simplex, húngaro, TSP, Monte Carlo, Dijkstra/A*, PageRank, mochila.
- **Nuevas, no contempladas:** cosecha cereza→excelso, ventana de labores, diario de campo por lote, incidencia de roya/broca con intervalos de Wilson, muestreo, linderos, registro de lluvias, costos y punto de equilibrio cafetero, comparador de insumos, poscosecha, almácigo, almacén FEFO, inconsistencias de manuscrito, referencias cruzadas y ficha Zenodo validada.

Todo cableado: herramientas del modelo en palabras ordinarias (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), despacho explícito por familia (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) y catálogo actualizado. Wasm con wazero solo donde sea pertinente con motor maduro firmado; en esta oleada Go nativo fue objetivamente mejor y así se declara. Detalle: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** el respaldo determinista de ciencia de datos reclama también sin modelo. **0.28:** ciencia de datos local (prueba t, ANOVA, regresión con p, series, geo IDW, gráficos). **0.27:** «descárgalo» determinista antes del modelo. **0.26:** Excel real con fórmulas vivas y `/api` selector. Historia completa en [CHANGELOG.md](CHANGELOG.md).

## 🔓 Sin censura propia

Chase no pone filtros propios sobre contenido adulto legal entre adultos, por decisión expresa de su dueño. Los únicos límites son los legales y operativos: menores, no consentido e ilegal se rechazan siempre; lo destructivo pide confirmación. Detalle en [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## La idea en una frase

Chase es un agente personal en un solo binario Go: el modelo piensa y conversa; Go ejecuta local, determinista y a 0 tokens todo lo que el código hace mejor —calcular, buscar, agregar, convertir, validar— y solo gasta tokens cuando hace falta juicio o lenguaje.

## Qué es y qué no es

Es un agente con manos reales: memoria, notas, agenda, documentos, datos, web, canales (Telegram, WhatsApp), desktop, API y CLI para conectarlo a plataformas, modelo local sin depender de nadie y herramientas deterministas. No es un chatbot con disfraz, no es un buscador de resultados y no inventa cifras ni citas: si no tiene evidencia, lo declara.

## Filosofía

Eficiencia de tokens como forma de vida; hardware humilde primero (PC viejo, Termux, USB) escalando a gama alta; código abierto MIT y documentación multilingüe; autonomía con frenos (pagos, publicación, borrados y firmas piden confirmación; secretos nunca en repos ni en chat); honestidad técnica con prueba nombrada.

## Capacidades y conteo honesto

Conteo real y verificable: `Catalog()` trae **128 entradas**; una despacha el maestro de 120 subherramientas, así que hay **247 nombres invocables** locales a 0 tokens, más las herramientas del modelo descubribles. Guías: [proveedores](docs/proveedores.md) · [instalación](docs/instalacion.md) · [Termux experto](docs/termux-experto.md) · [plataformas](docs/plataformas-experto.md) · [estado](docs/ESTADO.md).

## Conectar Chase a tu plataforma (API o CLI)

Dentro de Chase escribe `/api` y te genera el bloque completo listo para copiar (Display name, Base URL pública HTTPS, API key y un solo modelo `chase` que escala por dentro); `/cli` genera el comando con sus argumentos en campos separados. Guía: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Modelo local sin depender de nadie

Chase detecta tu RAM, recomienda el modelo local adecuado y lo descarga con orden cerrada del dueño («descárgalo») ejecutada por runtime antes que el modelo. Sin API y sin nube, las herramientas deterministas siguen trabajando a 0 tokens.

## Estado y límites honestos

Chase 0.33 desplegado en el servidor del dueño y publicado en main. Límites declarados: ISO/ChaseOS sin probar en hardware real; Termux probado en el OPPO Reno 7a del dueño, no en cada marca; OCR completo sigue siendo interfaz sin motor firmado; la prueba real del dueño en Linux y Telegram es la compuerta. Instaladores e ISO de la 0.33 quedan en espera de la palabra del dueño. Foto completa en [docs/ESTADO.md](docs/ESTADO.md).

## Ecosistema

[iglm/chase](https://github.com/iglm/chase) el agente · [iglm/chase-os](https://github.com/iglm/chase-os) el sistema operativo USB/ISO · [lucasmateo.cloud](https://lucasmateo.cloud) la vitrina editorial del autor.

## Licencia

MIT. Autor: **Lucas Mateo Tabares Franco**.
