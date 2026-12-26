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
[📱 Termux experto](docs/termux-experto.md) · [📱 Termux al máximo](docs/termux-api-maximo.md) · [🧬 Arnés recursivo](docs/arnes-recursivo.md) · [🖥️ Experto en todas las plataformas](docs/plataformas-experto.md) ·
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

> **Novedad 0.70 — diez frentes Go puro a 0 tokens y módulos cableados:** automejora reforzada, RAG persistente, `fuzzy-match`, `simhash-dup`, `extraer-claves`, `json-patch`, `grafico-svg` con dispersión, `walkforward-paper`, `cola-mmc` y `html-a-md`, sobre los 115 módulos alcanzables con allowlist segura de la 0.69. Conteo real: **156 entradas / 275 nombres invocables** locales. Instaladores publicados: v0.69 (21 archivos) e ISO ChaseOS v0.69-debian; la v0.70 está en cierre con el mismo estándar. Detalle al final de este README y en [docs/version-0.70.md](docs/version-0.70.md).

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

**Android: [⬇️ Descargar Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** — APK firmado con la clave estable de Chase; ábrelo en tu teléfono y permite instalar desde el navegador si Android lo pide.
· Todas las plataformas y versiones:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Descarga directa de instaladores (sin comandos)

| Tu equipo | Descargar | Qué haces |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip)** | Descomprime y ejecuta `chase.exe setup`; luego `chase.exe` |
| 🤖 Android (teléfono) | **[⬇️ Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk)** | Descarga, abre el archivo e instala encima de la anterior: conserva tus datos y tu configuración |
| 💾 USB portable | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip)** | Descomprime en la USB, abre el lanzador Telegram/Desktop; guía: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB mini sistema operativo | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz)** | Arranca un PC x86_64 desde USB con Alpine mínimo y Chase en consola; guía: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/servidor | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb)** | Descomprime (o `sudo apt install ./chase-linux-amd64.deb`) y `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz)** | Descomprime y `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz)** | Descomprime y `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz)** | O un comando corto en Termux: `curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh \| sh`, tu primer éxito es la auditoría solo lectura `chase plataforma` (alias `chase termux`, desde 0.01) y luego `chase setup`; guía: [docs/termux-experto.md](docs/termux-experto.md) · [todas las plataformas](docs/plataformas-experto.md) |
| 📱 iPhone (PWA) | Sin tienda: Safari → Compartir → Añadir a pantalla de inicio | Guía: [docs/pwa-iphone.md](docs/pwa-iphone.md) |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb)** | Descomprime o instala el `.deb` y `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz)** | Equipos viejos y placas pequeñas |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz)** | Servidores y arquitecturas especiales |
| 🔐 Verificar descarga | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt)** | Compara el SHA-256 de tu archivo |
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

## 📊 Chase v0.70 y ChaseOS v0.69-debian: versiones, plataformas e instaladores reales

Datos verificados contra las releases reales el 2026-12-25: [Chase v0.70](https://github.com/iglm/chase/releases/tag/v0.70) (2026-12-25, 21 archivos) es el agente suelto; [ChaseOS v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) (2026-12-25, 2 archivos) es el sistema operativo booteable y trae Chase v0.69 precargado. Son versiones distintas y no se mezclan. Todos los enlaces son directos y versionados, con el tamaño real en bytes de cada archivo.

### Comparativa de versiones vigentes

| Pieza | Versión y fecha | Qué es | Dónde |
|---|---|---|---|
| **Chase** | v0.70 · 2026-12-26 | El agente personal liviano (binario Go único) para tu sistema de siempre | [iglm/chase](https://github.com/iglm/chase) · [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) |
| **ChaseOS** | v0.69-debian · 2026-12-25 | Sistema operativo booteable Debian con Chase v0.69 precargado | [iglm/chase-os](https://github.com/iglm/chase-os) · [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) |
| **Vitrina / Showcase** | 2026-12-26 | chase.lucasmateo.cloud | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) · [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Todos los instaladores de Chase v0.70 (21 archivos, tamaños reales)

| Plataforma | Archivo (descarga directa) | Tamaño real |
|---|---|---|
| Windows 10/11 amd64 | [chase-windows-amd64.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-windows-amd64.zip) | 10 844 862 B |
| Android APK | [Chase.apk](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk) | 14 386 864 B |
| Android APK SHA-256 | [Chase.apk.sha256](https://github.com/iglm/chase/releases/download/v0.70/Chase.apk.sha256) | 76 B |
| Termux arm64 | [chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-termux-android-arm64.tar.gz) | 10 049 417 B |
| macOS arm64 | [chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-arm64.tar.gz) | 9 964 915 B |
| macOS amd64 | [chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-macos-amd64.tar.gz) | 10 762 085 B |
| Linux amd64 .deb | [chase-linux-amd64.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.deb) | 8 554 210 B |
| Linux amd64 .tar.gz | [chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-amd64.tar.gz) | 10 604 078 B |
| Linux arm64 .deb | [chase-linux-arm64.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.deb) | 7 657 622 B |
| Linux arm64 .tar.gz | [chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-arm64.tar.gz) | 9 617 283 B |
| Linux armv7 .deb | [chase-linux-armv7.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.deb) | 7 565 292 B |
| Linux armv7 .tar.gz | [chase-linux-armv7.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv7.tar.gz) | 9 734 852 B |
| Linux armv6 .tar.gz | [chase-linux-armv6.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-armv6.tar.gz) | 9 752 134 B |
| Linux 386 .deb | [chase-linux-386.deb](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.deb) | 7 732 338 B |
| Linux 386 .tar.gz | [chase-linux-386.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-386.tar.gz) | 9 749 821 B |
| Linux ppc64le | [chase-linux-ppc64le.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-ppc64le.tar.gz) | 9 240 575 B |
| Linux riscv64 | [chase-linux-riscv64.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-riscv64.tar.gz) | 9 614 068 B |
| Linux s390x | [chase-linux-s390x.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chase-linux-s390x.tar.gz) | 9 936 247 B |
| USB portable | [chase-usb-portable.zip](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip) | 51 321 190 B |
| USB overlay Alpine | [chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz) | 10 625 834 B |
| SHA256SUMS | [SHA256SUMS.txt](https://github.com/iglm/chase/releases/download/v0.70/SHA256SUMS.txt) | 1 706 B |

### ¿Qué quieres? ¿Dónde está? ¿Cómo se usa?

| Qué quieres | Dónde | Cómo |
|---|---|---|
| Chase v0.70 (Windows/Linux/macOS/Android/Termux) | [release v0.70](https://github.com/iglm/chase/releases/tag/v0.70) | `chase setup` → `chase` |
| ISO ChaseOS v0.69-debian | [release v0.69-debian](https://github.com/iglm/chase-os/releases/tag/v0.69-debian) | USB → live → `chase-semaforo` 🟢🟡🔴 → `chase-install` |
| `chaseusb.apkovl.tar.gz` | [Chase v0.70](https://github.com/iglm/chase/releases/download/v0.70/chaseusb.apkovl.tar.gz) | Alpine diskless + overlay + `CHASEDATA` · [guía USB](https://github.com/iglm/chase-os/blob/main/docs/guia-usb.md) |
| `chase-usb-portable.zip` | [Chase v0.70](https://github.com/iglm/chase/releases/download/v0.70/chase-usb-portable.zip) | Windows/Linux/macOS · [guía](https://github.com/iglm/chase/blob/main/docs/usb-portable.md) |
| Vitrina / Showcase | [chase.lucasmateo.cloud](https://chase.lucasmateo.cloud/) | [site/](https://github.com/iglm/chase-os/tree/main/site) |

### Arquitectura y flujo de Chase

```mermaid
flowchart TD
    U["Usuario / User"] --> C["Chase v0.70 · binario Go único"]
    C --> H{"¿Manos locales? / Local tools?"}
    H -->|"sí / yes · 0 tokens"| T["Herramientas locales exactas"]
    H -->|"no"| M["Modelo elegido / Chosen model"]
    T --> V["Verificación con evidencia"]
    M --> V
    V --> U
    C --- MEM["Memoria Markdown tuya"]
    C --- CH["Terminal · Desktop · Telegram · WhatsApp · Android"]
    C -.->|"opcional / optional"| GB["GemBridge"]
```

---

## 🧪 Benchmark adversarial: 1.000/1.000

El 2026-12-17 Chase pasó una batería adversarial real contra el binario compilado: **1.000/1.000 casos en modelo pago y 1.000/1.000 en modelo local** (Qwen2.5-1.5B con llama.cpp, sin Ollama), 10 categorías × 100, holdout oculto 100/100 en ambos motores y 30/30 tareas pesadas. Donde Go calcula, busca o agrega, el local iguala al pago. Estado honesto: Linux + Telegram probados por batería; ChaseOS validado en máquina virtual, pendiente hardware real.

## 🚀 Novedades 0.54 — Seguridad defensiva: plan aprobado con alcance

Patrones cosechados de Decepticon (Apache-2.0) e invertidos a defensa, sin ninguna capacidad ofensiva: plan aprobado por el operador con objetivo, carpetas en lista blanca, acciones permitidas y vencimiento, con rechazo de escapes `../` y enlaces simbólicos que salen del alcance, más auditoría encadenada por hashes SHA-256 que detecta alteraciones. Superficie de solo lectura a 0 tokens: `chase seguridad plan <plan.json> <accion> [ruta]` y `chase seguridad auditoria <auditoria.json>`. Detalle: [docs/version-0.54.md](docs/version-0.54.md).

## 🚀 Novedades 0.53 — Emparejamiento seguro con GemBridge

`chase emparejar conectar <url-de-tu-GemBridge>`: registro dinámico OAuth2 con PKCE S256, aprobación del dueño en su propio GemBridge y recurso `/mcp/ro` de solo lectura por defecto; nadie copia ni pega tokens. Estado local `0600`, pausa y revocación locales, categorías protegidas (banca, pagos, salud, gobierno, correo y mensajería principales, autenticadores y contraseñas se niegan) y auditoría JSONL `0600` sin tokens. Límite honesto: falta la primera conexión contra un GemBridge real. Detalle: [docs/version-0.53.md](docs/version-0.53.md).

## 🚀 Novedades 0.52 — Explorador seguro de archivos

`chase archivos listar|previa|archivo|buscar|copiar|mover|cuarentena|restaurar`: enumeración paginada sin seguir enlaces, vista previa acotada con hash, listado de zip/tar/tar.gz de solo lectura con defensas contra rutas que escapan y bombas, copia/movimiento con plan y recibo sin sobrescribir por defecto, y borrado reversible con manifiesto. Reimplementado en Go (solo biblioteca estándar) desde patrones auditados de RustyFiles (MIT); no se ejecuta ningún archivo. Detalle: [docs/version-0.52.md](docs/version-0.52.md).

## 🚀 Novedades 0.51 — Reparación: el modelo escogido manda en todos los canales

Del reporte en vivo de Lucas (escribió «gpt-6.3-astra», Chase lo anunció guardado y activo, pero la respuesta siguiente llamó el modelo viejo del entorno): cada canal guardaba la elección en su propio chase.env relativo y al reiniciar mandaba el entorno de systemd. Ahora la elección vive en un estado compartido que todos los canales leen antes de cada turno y al arrancar, así el cambio en un canal manda en la llamada siguiente de todos sin reiniciar y sobrevive al reinicio; /model y /status muestran el modelo efectivo y su fuente, y el aviso de respaldo nombra el principal real escogido. Honesto: ChaseOS quedó en 0.49 y esta corrección entra en su siguiente pasada, sin probar aún en el Reno7 real. Detalle: [docs/version-0.51.md](docs/version-0.51.md).

## 🚀 Novedades 0.50 — Reparación: ya no gira en silencio

Del reporte en vivo de Lucas («chase no está respondiendo»): un turno pidió la misma herramienta 19 veces variando argumentos en silencio. Ahora la misma herramienta corre máximo cuatro veces por turno en las de estado, tres errores duros seguidos cortan el bucle y Chase responde sintetizando la evidencia con el hueco declarado; ningún corte entrega JSON crudo y Telegram renueva «escribiendo…» mientras trabaja. Honesto: ChaseOS quedó en 0.49 y esta corrección entra en su siguiente pasada, sin probar aún en el Reno7 real. Detalle: [docs/version-0.50.md](docs/version-0.50.md).

## 🚀 Novedades 0.49 — TOON, Rustyard y cosecha de rendimiento

Chase gasta menos tokens y gana manos Rust: los datos tabulares que pasan al modelo van en TOON solo si miden menos que el JSON compacto (medido en casa: tabla de precios 539→288 bytes), las salidas grandes de herramientas se comprimen por familia conservando fallos y evidencia con el original recuperable, el tablero «gain» suma solo mediciones propias y la concisión es solo interna, porque contigo siempre oraciones completas. Con Rustyard busca y compara alternativas Rust en lectura libre («busca alternativa rust para grep») e instala solo con tu frase exacta y la app nombrada («confirmo instalar ripgrep con rustyard»), con checksum verificado. Prueba `/toon`, `/rustyard`, `/gain` o en terminal `chase toon`, `chase rustyard`, `chase gain`. Honesto: sin probar aún en el Reno7 real, Rustyard exige su CLI instalada, ChaseOS sigue en 0.39 hasta su frente. Detalle: [docs/version-0.49.md](docs/version-0.49.md).

## 🚀 Novedades 0.48 — aprendizaje autónomo programado

Chase aprende solo, a largo plazo: busca a las 08:00 y a las 20:00 contenido de calidad sobre Muse en X y su espejo web (español, inglés, chino y japonés, ventana de 12 horas), filtra duplicados, publicidad y lo ya dominado, lee las fuentes en destino, guarda su base de conocimientos por categorías con enlaces reales, propone skills en cuarentena sin instalar nada y te entrega el informe a las 22:00 con lo no verificado aparte. Actívalo con «activa el aprendizaje autonomo», páusalo con «pausa aprendizaje» y cambia los temas con «aprendizaje temas: …». Honesto: sin API de X el X directo puede no verse y parte son espejos web; sin probar aún en el Reno7 real, ChaseOS sigue en 0.39. Detalle: [docs/version-0.48.md](docs/version-0.48.md).

## 🚀 Novedades 0.47 — poda de botones: seis controles y menú único

De la captura del dueño: la app estaba llena de botones duplicados (139 + 15 tarjetas, la misma acción hasta seis veces). Ahora la pantalla principal tiene seis controles (☰, Nuevo chat, Panel, Dictar, Foto/Adjuntar, Enviar) y todo lo demás vive en una sola lista dentro de ☰, con paleta Ctrl+K en desktop; fuera los engañosos (📊 Estado que abría Presupuesto, Reiniciar como tarjeta sin confirmación) y ninguna capacidad se pierde. La bienvenida «Empieza ya, sin clave» ya no reaparece con proveedor configurado (el «ya visto» vive en el servidor) y un fallo de red muestra «Chase se está reiniciando…» con reintento, nunca el error crudo «Failed to fetch». Honesto: sin probar aún en el Reno7 real, ChaseOS sigue en 0.39. Detalle: [docs/version-0.47.md](docs/version-0.47.md).

## 🚀 Novedades 0.46 — verificador independiente

Chase produce, otro proceso verifica como adversario y ninguna entrega sometida a la puerta sale como terminada si no pasa criterios deterministas con evidencia: productor distinto del verificador, capa local a 0 tokens que manda sobre cualquier modelo (puede bloquear, nunca aprobar solo), afirmación sin evidencia y efecto externo sin recibo bloquean, secreto bloqueado sin mostrar el valor, veredictos `pass`/`fail`/`needs_human` y máximo dos rondas automáticas. Activación: `chase verificar ejemplo`, `chase verificar <caso.json>`, `/verificar` y `herramienta_verificador`. Honesto: páginas PDF aproximadas, adversarial con modelo apagado por defecto, ChaseOS sigue en 0.39. Detalle: [docs/version-0.46.md](docs/version-0.46.md) · [docs/verificador-independiente.md](docs/verificador-independiente.md).

## 🚀 Novedades 0.45 — potenciar el celular quitándole carga

Tu celular se vuelve rápido pidiéndole menos: lo pesado —transcribir, OCR, video, PDF largo, Excel de precios, modelo grande— se descarga a tu servidor propio y el teléfono solo captura y muestra; sin señal o sin servidor va a la cola offline en vez de ahogar el equipo. «Desahoga mi celular» muestra con vista previa lo que más pesa y solo mueve a la papelera de Chase lo que confirmes con frase exacta, nunca borrado definitivo; «guía coloros» ajusta animaciones 0,5×, 90 Hz fijos y batería sin restricción con verificación. Honesto: sin permiso especial Chase no duerme aplicaciones de otros, y falta tu prueba en el Reno7 real; ChaseOS sigue en 0.39. Detalle: [docs/version-0.45.md](docs/version-0.45.md) · [docs/potencia-celular.md](docs/potencia-celular.md).

## 🚀 Novedades 0.44 — los plazos cancelan de verdad y ningún efecto incierto se repite a ciegas

Fortalecimiento interno en lenguaje llano: cuando una misión vence su plazo, Chase ahora cancela de verdad el trabajo (antes solo dejaba de esperar y lo huérfano seguía gastando), el enjambre de subagentes tiene plazo global y no se cuelga, y los canales aguantan ráfagas sin acumular trabajo sin cota. Además, cada efecto hacia afuera —un SMS, una llamada, un mensaje de Telegram o WhatsApp, una orden— se asienta en un registro durable antes de salir: si la red cae sin confirmación, Chase no lo repite a ciegas; lo deja en cuarentena visible para que el dueño lo resuelva con una frase exacta (`chase efectos`), y donde hay sonda (Binance) verifica solo. Honesto: la cancelación es cooperativa, sin sonda lo ambiguo espera tu frase, y esta versión aún no está validada en equipo real (Reno7 sin señal, Xbox, Linux+Telegram); ChaseOS sigue en 0.39. Detalle: [docs/version-0.44.md](docs/version-0.44.md) · [docs/efectos-inciertos.md](docs/efectos-inciertos.md).

## 🚀 Novedades 0.43 — conceder el permiso de Termux importa, probado en teléfono real

Probado por el dueño en su OPPO Reno7 el 2026-12-21 y confirmado por él: **sirvió**. La APK agarra Termux sola e importa la configuración que ya tenías en Termux —cualquier proveedor del catálogo, guardada cifrada en el Keystore y sin pisar tu configuración propia— y sirve con y sin Termux. Conceder el permiso de comandos de Termux (RUN_COMMAND) importa y reinicia el binario en ese momento; cada apertura sin configuración propia y con el permiso ya concedido importa sola declarando el resultado; el botón «Importar configuración de Termux» del panel Termux, de «Configurar Chase» y de la pantalla de arranque dice qué importó o qué eslabón faltó, sin mostrar secretos. Gemini sola manda como proveedor google. Detalle: [docs/version-0.43.md](docs/version-0.43.md) · guía [docs/apk-termux.md](docs/apk-termux.md).

## 🚀 Novedades 0.42 — la APK agarra Termux sola y sirve con y sin Termux

El instalador y Chase en Termux activan el puente (`allow-external-apps=true`) solos, de forma idempotente y reversible; la APK pide el permiso de comandos al abrir si Termux está instalado y no tiene configuración propia; la importación trae todas las claves del catálogo de proveedores con su cadena de fallback, cifradas y sin pisar la configuración propia, y el proveedor importado no se pisa con valores de otro. Sin Termux la interfaz abre igual, lo determinista funciona a cero tokens y la configuración se hace adentro; la pantalla de error tiene scroll con botones siempre visibles. «/uodate» y «update» sin barra se reconocen como `/update`. Detalle: [docs/version-0.42.md](docs/version-0.42.md).

## 🚀 Novedades 0.41 — la APK abre y comparte la configuración de Termux

La APK lanzaba el binario embebido con el modo tras las banderas y «desktop» caía como mensaje de chat: ahora un subcomando conocido tras banderas conocidas se reordena al frente y la interfaz abre. Como la APK y Termux viven en sandboxes distintos, la APK importa la configuración de Termux por un comando fijo del puente oficial y la guarda cifrada en el Keystore; la pantalla de error trae botones para importar o configurar y nunca te atrapa. «Mejor celular» y variantes entran al diagnóstico determinista a cero tokens. Detalle: [docs/version-0.41.md](docs/version-0.41.md).

## 🚀 Novedades 0.40 — actualización en Termux reparada y cuidado del celular

`/update` en Termux resolvía el ejecutable como el linker del sistema e intentaba respaldar en una ruta de solo lectura: ahora instala en la ruta escribible de Termux, jamás en rutas del sistema, y el mensaje no inventa systemd ni sudo. «Mejor mi celular» y «hazte cargo del celular» entran al diagnóstico determinista del teléfono a cero tokens, con activación del cuidado diario. Botón «⬇ Buscar y aplicar actualizaciones» en el panel: en la APK descarga `Chase.apk`, verifica su SHA-256 contra `SHA256SUMS.txt` y lanza el instalador de Android para que tú confirmes; en computador deja `/update` listo. Detalle: [docs/version-0.40.md](docs/version-0.40.md).

## 🚀 Novedades 0.39 — campo híbrido offline y puerta visual única

Chase trabaja sin señal y escala cuando vuelve la cobertura: modo campo híbrido local primero en todas las superficies, Termux al máximo con la APK cableada sin destruir la app, aprobaciones atómicas de un solo uso, 25 skills embebidas, arnés recursivo gobernado en cuarentena y panel local con onboarding de tres pasos y vistas sin JSON crudo. Router genérico sobre todo el catálogo vivo de proveedores. Detalle: [docs/version-0.39.md](docs/version-0.39.md) · empieza en [START_HERE.md](START_HERE.md).

## 🚀 Novedades 0.38 — daemon único y RAM que vuelve

La adopción RAM de jcode, reconciliada sobre la 0.37 sin perder ningún frente: `chase daemon` corre telegram, scheduler, WhatsApp y API/desktop en **un solo proceso** con un agente y un cerebro compartidos (los modos de siempre siguen igual; el daemon no se activa en producción en esta versión). Límite blando de memoria generoso también en servidor, heap devuelto al sistema tras tablas pesadas e inactividad, hibernación idle de cachés, skills y motor local bajo demanda, y techos de entrada declarados. Medido: PSS post tabla 200k×8 de 351.092 a 36.516 KiB (−89,6 %); el pico no baja, por diseño. Detalle: [docs/version-0.38.md](docs/version-0.38.md).

## 🚀 Novedades 0.37 — árbol reconciliado, ningún frente perdido

Reparación coordinada única: oleadas 5-9, comandos 0.34, gestión, herramientas locales con descubrimiento sin modelo, /model con número pelado y Excel de precios con HTTP 400 reparado conviven en un solo main, con las reparaciones del CI rojo 0.33 (race de gestión, memoria que secuestraba el enjambre, ayuda sin swarm, batería contra red viva). Detalle: [docs/version-0.37.md](docs/version-0.37.md).

## 🚀 Novedades 0.34 — /status y /restart reales, set completo de comandos

Registro central único de 25 comandos que genera ayuda, menú de Telegram, lista de WhatsApp y plantillas del desktop. `/restart` se reinicia de verdad y avisa al volver al mismo chat; `/status` muestra salud probada con último fallo real, motor local sondeado y RAM; `/doctor` diagnostica con sondas reales. Detalle: [docs/comandos.md](docs/comandos.md) · [docs/version-0.34.md](docs/version-0.34.md).

## 🚀 Novedades 0.31 — oleadas 5 a 9: núcleo, ciencia, campo vivo, datos/GIS y autonomía con compuertas

Cierre conjunto declarado de las oleadas 5 a 9, integradas en secuencia y verificadas por oleada (vet, pruebas y race): **49 paquetes Go nuevos** en `internal/nucleo`, `internal/cienciageneral`, `internal/campovivo`, `internal/datosgis` e `internal/autonomia`, solo biblioteca estándar, sin cgo ni dependencias, todo en el binario único. Chase es para el planeta: herramientas generales de todo dominio y la agricultura es un caso de uso más; Wasm solo como plásmido firmado declarado.

- **Oleada 5, núcleo y memoria:** RAG general multiusuario (cada usuario construye su colección desde sus documentos, con permisos, cita fuente/DOI/página/fragmento y abstención sin evidencia), almacén BM25 en disco con índice perezoso y presupuesto RAM medido (arranque sin crecimiento, primera consulta +0,78 MiB, +926 B por sesión extra 1 vs 10, caché 27 KiB; techos 1/16 MiB, 256 KiB/sesión, 8 MiB), vectores, BPE, DAG reversible, permisos con auditoría, firma de plásmidos, sincronía offline, respaldo probado, MCP gobernado.
- **Oleada 6, ciencia general:** diseño experimental, Tukey/LSD/Duncan, potencia, AMMI/GGE, mixto REML, GLM, GAM, supervivencia, kriging, Moran/LISA, ETS, PELT/CUSUM, diversidad/ordenación, metaanálisis, boosting, ODE/SDE/DDE, MCMC, NSGA-II, Louvain. MILP fuera declarado (plásmido firmado).
- **Oleada 7, campo vivo:** gemelo de lotes, SIG offline, visitas/rutas, mercado solo con datos dados, trazabilidad con QR, visión clásica, gobernados, Termux:API, MQTT, etiquetas QR/ESC-POS/IPP, tablero HTML. Condicionales solo puerta firmada.
- **Oleada 8, datos/GIS/editorial:** Parquet/Arrow, GeoTIFF/NDVI/DEM, SQL espacial propio, tablas PDF, plásmidos Typst/Graphviz/qpdf, pipeline editorial con compuertas, bibliografía con contradicciones, finanzas por centro libre, plugins Wasm revocables, espacios multiusuario, Vega-Lite/Mermaid.
- **Oleada 9, autonomía con compuertas:** auto-mejora gobernada, GLMM, ARIMA/SARIMA, overlay GIS exacto, escenarios Monte Carlo con procedencia, puerta ONNX y contratos dron/sandbox/modelo local/riego solo simulación e interlocks: la actuación real es imposible por construcción.

Todo cableado: herramientas del modelo en palabras ordinarias (`herramienta_nucleo`, `herramienta_ciencia`, `herramienta_campovivo`, `herramienta_datosgis`, `herramienta_autonomia`), despacho explícito por familia (`nucleo: rag: … ?? …`, `ciencia: diversidad: …`, `campovivo: mercado neto …`, `datosgis: area POLYGON(…)`, `autonomia: arima: …`) también sin modelo, y catálogo actualizado. La conversación abierta no se secuestra. Detalle: [docs/version-0.31.md](docs/version-0.31.md). En su momento los instaladores quedaron en espera; hoy la release vigente es la 0.67 con instaladores para todas las plataformas.

## 🚀 Novedades 0.30 — oleadas 2, 3 y 4: 117 capacidades nuevas

Cosecha de paquetes Python a Go nativo, sin portar paquetes enteros ni meter un intérprete Python: **117 capacidades** (102 evaluadas + 15 nuevas de campo y editorial) en 12 módulos internos, solo biblioteca estándar, sin cgo ni dependencias nuevas, cada una con paridad probada contra Python como oráculo.

- **Documentos:** PDF extraer/unir/dividir/generar, Excel xlsx, Word docx, PowerPoint pptx, parseo OCR.
- **Texto y web:** Markdown→HTML, frontmatter, artículo limpio, RSS/Atom, detección de idioma, TF-IDF, TextRank, entidades, legibilidad Fernández-Huerta, DOI/ISBN/ORCID/BibTeX.
- **Red y formatos:** HTTP con reintentos, sitemaps, robots, DNS, subredes IP, RDAP, REST, GraphQL, WebSockets, MQTT; JSON Schema, YAML seguro, TOML, XML/XPath, CSV colombiano, protobuf, MessagePack, plantillas, monitoreo.
- **Campo:** unidades, finanzas VPN/TIR, festivos de Colombia, recurrencias, grados-día, ET0 Penman-Monteith, balance hídrico, NPK, enmiendas, riego, suelo USDA, calidad de agua FAO 29, fenología BBCH.
- **Media y utilidades:** imágenes, EXIF, WAV, QR y códigos de barras propios, cripto/TOTP, compresión anti zip-slip, MIME, ICS, vCard, formato es-CO.
- **Aprendizaje y optimización:** k-medias, kNN, CART, bosque, logística, Naive Bayes, PCA/SVD, DBSCAN, validación cruzada; Holt-Winters, simplex, húngaro, TSP, Monte Carlo, Dijkstra/A*, PageRank, mochila.
- **Nuevas, no contempladas:** cosecha cereza→excelso, ventana de labores, diario de campo por lote, incidencia de roya/broca con intervalos de Wilson, muestreo, linderos, registro de lluvias, costos y punto de equilibrio cafetero, comparador de insumos, poscosecha, almácigo, almacén FEFO, inconsistencias de manuscrito, referencias cruzadas y ficha Zenodo validada.

Todo cableado: herramientas del modelo en palabras ordinarias (`herramienta_campo`, `herramienta_documentos`, `herramienta_texto`, `herramienta_red`, `herramienta_ml`, `herramienta_nuevas`), despacho explícito por familia (`campo: festivos 2026`, `citas: doi …`, `red: subred 192.168.1.0/24`) y catálogo actualizado. Wasm con wazero solo donde sea pertinente con motor maduro firmado; en esta oleada Go nativo fue objetivamente mejor y así se declara. Detalle: [docs/version-0.30.md](docs/version-0.30.md).

**0.29:** el respaldo determinista de ciencia de datos reclama también sin modelo. **0.28:** ciencia de datos local (prueba t, ANOVA, regresión con p, series, geo IDW, gráficos). **0.27:** «descárgalo» determinista antes del modelo. **0.26:** Excel real con fórmulas vivas. Hoy `/api` es el bloque de conexión listo para copiar y el selector de proveedor vive en `/provider`. Historia completa en [CHANGELOG.md](CHANGELOG.md).

## 🔓 Sin censura propia

Chase no pone filtros propios sobre contenido adulto legal entre adultos, por decisión expresa de su dueño. Los únicos límites son los legales y operativos: menores, no consentido e ilegal se rechazan siempre; lo destructivo pide confirmación. Detalle en [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

## La idea en una frase

Chase es un agente personal en un solo binario Go: el modelo piensa y conversa; Go ejecuta local, determinista y a 0 tokens todo lo que el código hace mejor —calcular, buscar, agregar, convertir, validar— y solo gasta tokens cuando hace falta juicio o lenguaje.

## Qué es y qué no es

Es un agente con manos reales: memoria, notas, agenda, documentos, datos, web, canales (Telegram, WhatsApp), desktop, API y CLI para conectarlo a plataformas, modelo local sin depender de nadie y herramientas deterministas. No es un chatbot con disfraz, no es un buscador de resultados y no inventa cifras ni citas: si no tiene evidencia, lo declara.

## Filosofía

Eficiencia de tokens como forma de vida; hardware humilde primero (PC viejo, Termux, USB) escalando a gama alta; código abierto MIT y documentación multilingüe; autonomía con frenos (pagos, publicación, borrados y firmas piden confirmación; secretos nunca en repos ni en chat); honestidad técnica con prueba nombrada.

## Capacidades y conteo honesto

Conteo real y verificable: `Catalog()` trae **156 entradas**; una despacha el maestro de 120 subherramientas, así que hay **275 nombres invocables** locales a 0 tokens, más las herramientas del modelo descubribles. Guías: [proveedores](docs/proveedores.md) · [instalación](docs/instalacion.md) · [Termux experto](docs/termux-experto.md) · [plataformas](docs/plataformas-experto.md) · [estado](docs/ESTADO.md) · [100 mejoras filosóficas](docs/filosofia-100-mejoras.md).

## ⚡ Herramientas útiles sin depender de la IA (0 tokens)

Sin clave de API, sin nube y sin gastar tokens, Chase ejecuta directo en Go:

| Qué necesitas | En chat | En terminal (CLI) |
|---|---|---|
| Ver el menú completo sin IA | `/sinia` o `herramientas sin ia` | `chase filosofia` |
| Perfil real de tu equipo (RAM/CPU) | `perfil equipo` | `chase modelo ayuda` |
| Detectar y redactar secretos (sin mostrar valores) | `revisar secretos: <texto>` | — |
| Ocultar correos y rutas `/home/<user>` | `redactar pii: <texto>` | — |
| Limpiar URLs de tracking y query keys sensibles | `limpiar url: <url>` | — |
| Normalizar, deduplicar y medir ahorro real | `compactar texto: <texto>` | `chase compact <messages.json>` |
| Auditar afirmaciones sin evidencia, `TODO` y SHA-256 | `chequear honestidad: <texto>` | `/guardianes` |
| Verificar si una acción exige confirmación humana | `evaluar freno: <verbo> <ruta>` | — |
| Mapa AST acotado del repositorio | `mapa repo [ruta]` | `chase repomap [ruta]` |
| Búsqueda paralela de texto en código | `buscar codigo: <patron>` | — |
| Búsqueda AST de símbolos Go | `buscar simbolo: <nombre>` | — |
| Inspección git segura (sin shell) | `inspeccionar git [status\|diff\|log]` | — |
| Parches con vista previa diff y rollback | `previsualizar_parche` (tool) | `chase patch preview\|apply\|rollback` |
| Re-ranking híbrido local (embedding + BM25 + RRF + MMR) | `rerank: <consulta> \|\| <doc1> \| <doc2>` | — |
| Tomador de decisiones calibrado con evidencia | `decidir: <consulta> \|\| <op1> \| <op2>` | — |
| 115 módulos Go puros (y allowlist segura `ejecutar_modulo`) | `modulo: <cmd> [args]` / `modulos help` | `chase modulos help` |
| Imagen y video estándar (no explícito, con *polling* y SHA-256) | `generar imagen:` / `generar video:` / `estado video:` | — |
| Configuración tipada y sugerencia de typos | — | `chase config` |

## 🧠 Automejora real según tu uso (estilo Hermes con frenos)

Chase aprende de **cómo lo usas**, sin reescribirse en silencio y sin tocar la seguridad:

1. **Observar (0 tokens, redactado):** cada ruta o herramienta queda registrada en `<cerebro>/automejora/uso.json` (`0600`, escritura atómica y secretos redactados) junto al registro append-only `automejora.jsonl` encadenado por SHA-256.
2. **Umbrales deterministas:** cuando una herramienta falla **≥ 3 veces**, una corrección se repite **≥ 2 veces**, o una ruta se usa **≥ 5 veces**, Chase puede emitir una **propuesta** concreta con caso originario y prueba.
3. **Aprobar o revertir:** ninguna propuesta se auto-aplica. Todo pasa por cuarentena/prueba, aprobación explícita del dueño y rollback por hash.

Comandos directos en chat (0 tokens):
- `mi uso` (o `/uso`) — ver rutas más usadas, tasas ok/fallos y preferencias activas.
- `aprende: <preferencia clave = valor>` o `aprende: <corrección>` — guardar una preferencia o corrección redactada.
- `automejora proponer` — evaluar `uso.json` y generar propuestas listas para revisión.
- `auto-mejora` — ver el resumen del registro encadenado por SHA-256.

## 🔌 Conectores y MCPs diversos (`connectors.json`)

Chase incluye soporte para servidores MCP por **stdio** y **Streamable HTTP (JSON-RPC 2.0)**, además de CLI y APIs externas. Los secretos **nunca** se guardan en `connectors.json`: solo el **nombre** de la variable de entorno (`token_env` o `env_from`).

- `lista mcp` / `conectores` — ver conectores activos (0 tokens).
- `mcp presets` — ver 8 plantillas diversas listas para agregar (`filesystem-ro`, `git-ro`, `sqlite-ro`, `github-mcp`, `fetch-http`, `postgres-ro`, `brave-search`, `http-mcp-custom`), todas desactivadas por defecto.
- `mcp agregar <id> [url] [TOKEN_ENV]` — guardar la plantilla en `connectors.json` (`0600`).
- `mcp quitar <id>` — eliminar un conector de usuario.

## 🧩 Skills embebidas y soporte multi-idioma honesto

- **30 skills embebidas** en `internal/automejora/skills/` (validadas por `ValidatePack()` y consultables con `/skills` o `/skills buscar <tema>`), incluyendo las nuevas `ahorro-tokens-0`, `auditoria-codigo-segura`, `automejora-por-uso`, `depuracion-y-pruebas` y `edicion-parche-rollback`.
- **Multi-idioma (`CHASE_LANG`, comando `/idioma`):** `chase setup` y el banner de terminal están traducidos en **20 idiomas**, y el modelo recibe la instrucción del idioma elegido. **Límite honesto:** la mayoría de las respuestas deterministas a 0 tokens del agente siguen en español primero (con soporte base `es`/`en` en helpers); si el idioma se usa con IA, responde en el idioma configurado.

## Conectar Chase a tu plataforma (API o CLI)

Dentro de Chase escribe `/api` y te genera el bloque completo listo para copiar (Display name, Base URL pública HTTPS, API key y un solo modelo `chase` que escala por dentro); `/cli` genera el comando con sus argumentos en campos separados. Guía: [docs/conectar-plataforma.md](docs/conectar-plataforma.md).

## Modelo local sin depender de nadie

Chase detecta tu RAM, recomienda el modelo local adecuado y lo descarga con orden cerrada del dueño («descárgalo») ejecutada por runtime antes que el modelo. Sin API y sin nube, las herramientas deterministas siguen trabajando a 0 tokens.

## Estado y límites honestos

Chase 0.69 publicado con instaladores para todas las plataformas (21 archivos en la [release](https://github.com/iglm/chase/releases/tag/v0.70)) y desplegado en el servidor del dueño, verificado en destino. La APK y Termux están probados en el OPPO Reno7 del dueño: importó su configuración de Termux y entró con modelo, confirmado por él el 2026-12-21. Límites declarados: ChaseOS va en v0.69-debian (con Chase v0.69 precargado) y su ISO aún no está probada en hardware real; OCR completo sigue siendo interfaz sin motor firmado; la prueba del dueño en Linux y Telegram sigue siendo la compuerta. Foto completa en [docs/ESTADO.md](docs/ESTADO.md).

## Ecosistema

[iglm/chase](https://github.com/iglm/chase) el agente · [iglm/chase-os](https://github.com/iglm/chase-os) el sistema operativo USB/ISO · [lucasmateo.cloud](https://lucasmateo.cloud) la vitrina editorial del autor.

## Licencia

MIT. Autor: **Lucas Mateo Tabares Franco**.

- Emparejamiento seguro GemBridge (0.53): `chase emparejar conectar <url>` aprueba en tu GemBridge, solo lectura por defecto, sin copiar tokens; `pausar`/`revocar` cortan local. Ver [docs/version-0.53.md](docs/version-0.53.md).

---

<!-- m374-mapa-visual -->
## 🗺️ Mapa visual del repositorio

[![Last commit](https://img.shields.io/github/last-commit/iglm/chase?style=flat-square)](https://github.com/iglm/chase/commits) [![Repo size](https://img.shields.io/github/repo-size/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![Top language](https://img.shields.io/github/languages/top/iglm/chase?style=flat-square)](https://github.com/iglm/chase) [![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg?style=flat-square)](LICENSE) [![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml) [![Release](https://img.shields.io/github/v/release/iglm/chase?style=flat-square)](https://github.com/iglm/chase/releases/latest)

Este mapa resume lo que el repositorio contiene hoy (~2 030 archivos versionados en el árbol, lenguaje principal Go y licencia MIT). Los distintivos de arriba son dinámicos de GitHub (último commit, tamaño y lenguaje), no cifras escritas a mano; si algo cambia en el repo, el distintivo cambia solo.

### Arquitectura y flujo, de un vistazo

```mermaid
flowchart LR
  U["Usuario"]
  R["Petición en lenguaje natural"]
  T["Herramientas locales primero (0 tokens)"]
  M["Memoria cerebro en Markdown"]
  AI["Modelo de IA, solo si hace falta"]
  CH["Canales: terminal, Android, API/CLI"]
  A["Respuesta con evidencia"]
  U --> R
  R --> T
  T --> A
  R --> M
  M --> T
  R --> AI
  AI --> A
  CH --> R
  A --> CH
```

| Qué quieres | Dónde está | Cómo se usa / cómo entrar |
|---|---|---|
| `START_HERE.en.md` | [`START_HERE.en.md`](START_HERE.en.md) | Guía rápida de inicio en inglés. |
| `START_HERE.md` | [`START_HERE.md`](START_HERE.md) | Guía rápida de inicio en español. |
| App Android nativa (APK) | [`android/`](android/) | Compila `Chase.apk` sin Gradle; ver `build-apk.sh`. |
| Recursos e iconos | [`assets/`](assets/) | Iconos y recursos gráficos de Chase. |
| Verificación y evidencia | [`benchmarks/`](benchmarks/) | Baterías y resultados reproducibles de evaluación. |
| Puentes MetaTrader MT4/MT5 | [`bridges/`](bridges/) | `ChaseBridge.mq4` / `ChaseBridge.mq5` (loopback o HTTPS). |
| Punto de entrada CLI/Daemon | [`cmd/`](cmd/) | Binario único `chase` (`cmd/chase`). |
| Unidades `systemd` endurecidas | [`deploy/`](deploy/) | `chase-daemon`, `chase-scheduler` y `chase-telegram`. |
| Documentación | [`docs/`](docs/) | Guías, estado vigente y notas por versión. |
| Ejemplos | [`examples/`](examples/) | Cerebro de ejemplo y skills embebidas. |
| Dependencias Go | [`go.mod`](go.mod) | Go 1.25.0 con solo 3 módulos externos. |
| Código fuente interno | [`internal/`](internal/) | Núcleo, herramientas, memoria, canales y seguridad. |
| Mini sistema operativo USB | [`portable-os/`](portable-os/) | Overlay Alpine mínimo (`chaseusb.apkovl.tar.gz`). |
| Lanzadores USB portables | [`portable/`](portable/) | Scripts Windows/Linux/macOS para uso desde USB. |
| Scripts de utilidad e instalación | [`scripts/`](scripts/) | Instaladores, verificación de enlaces, SBOM y gates CI. |
| Estrategias y método | [`strategies/`](strategies/) | Método y errores documentados. |
| Plantillas y herramientas | [`tools/`](tools/) | Generador de panel LLM y utilidades. |
| App UWP nativa para Xbox | [`xbox/`](xbox/) | Proyecto y manifiesto para Xbox en Modo Desarrollador. |

### Formas, plataformas y versiones reales

| Forma / plataforma | Dónde está | Nota honesta |
|---|---|---|
| Windows 10/11 (zip / PowerShell) | [Releases](https://github.com/iglm/chase/releases/latest) | Descarga y notas en la página de releases enlazada. |
| Android APK + Termux | [Releases](https://github.com/iglm/chase/releases/latest) | Descarga y notas en la página de releases enlazada. |
| Linux / macOS (install.sh) | [scripts/](scripts/) | Detalle paso a paso en las secciones de arriba de este README. |
| USB portable / ChaseOS | [iglm/chase-os](https://github.com/iglm/chase-os) | Detalle paso a paso en las secciones de arriba de este README. |
| v0.67 · v0.66 · v0.65 · v0.64 | [Releases](https://github.com/iglm/chase/releases) | Descarga y notas en la página de releases enlazada. |

Autor: **Lucas Mateo Tabares Franco** · Licencia MIT · Repositorio: [`iglm/chase`](https://github.com/iglm/chase)

## Auxiliares OpenRouter en un paso (0.62)

Poner tu API de OpenRouter basta: Chase descubre el catálogo completo y con `/model auxiliares activar` deja el paquete equilibrado por clase (embeddings, rerank, decisión, transcripción, voz, imagen, video y más), con tope mensual declarado, registro auditable y puerta de privacidad. Sin API, Chase sigue en modo local. Detalle: [docs/version-0.62.md](docs/version-0.62.md).

## Catálogo local más allá de Qwen según tu equipo (0.63)

Chase recomienda modelos locales según tu nivel de RAM más allá de Qwen (SmolLM2, Phi-3.5 mini, Mistral 7B, Granite 3.1 8B en 16 GB), solo licencias permisivas con tamaño exacto y SHA-256, más auxiliares locales por clase y nivel (embeddings en varias familias/dimensiones, decisión, rerank, transcripción y voz). Nada precargado; se descarga solo tras tu confirmación. Detalle: [docs/version-0.63.md](docs/version-0.63.md).

## Auditoría y cosecha Pi (0.64)

Chase corrige concurrencia real (clon por misión, barreras de escritura, techo global de filita, auxiliares con contexto y plazo) y cosecha conceptos de Pi (MIT) reimplementados en Go: `/tools -nombre` apaga una herramienta y `/tools +nombre` la enciende sin saltar permisos, confianza de proyecto en cuarentena, cola de corrección, compactación estructurada y ramas de sesión. Sin copiar código Node ni la ausencia de permisos de Pi. Detalles: [docs/version-0.64.md](docs/version-0.64.md).

## Pre-mortem automatico (0.65)

Chase imagina el fracaso a 6 meses antes de misiones largas o irreversibles: se activa solo por deteccion determinista a 0 tokens y tambien con `/premortem <plan>`. Exige 5 a 7 historias de fallo puntuadas, senal temprana, prevencion, contingencia, dueno, supuesto oculto, prueba barata de maximo 7 dias y criterios de parada medibles. Paquete `internal/premortem` en Go propio, inspirado en el metodo de Gary Klein y en premortem MIT sin copiar texto. Instaladores completos v0.66: Linux, Windows, macOS, Termux, APK Android y USB portable con SHA-256. Detalles: [docs/version-0.65.md](docs/version-0.65.md).

## Red segura y puerta de auditoria (0.66)

Chase aplica el patron seguro de free-home-line sin proxy de terceros: reputacion no medida se declara no verificada, si ninguna fuente verificada y patrullada pasa se falla cerrado, la velocidad no es confianza, el uso sensible nunca va por salida de tercero y la cuota gratuita declara su caducidad. Comando `/redsegura` (34 comandos) con la puerta de auditoria de los siete candidatos verificados el 2026-12-25: MIT cosecha concepto reescrito con credito, CC BY-NC y licencia especial solo idea, sin licencia bloqueado, y nada se instala ni se ejecuta sin auditoria y confirmacion del dueno. Paquete `internal/redsegura` en Go propio, sin red ni credenciales. Sin proxy residencial, sin multicuenta, sin crear cuentas. Instaladores completos v0.66: Linux, Windows, macOS, Termux, APK Android y USB portable con SHA-256. Detalles: [docs/version-0.66.md](docs/version-0.66.md).

## Guardianes de evidencia (0.67)

Chase no afirma entregas sin evidencia: latido con lease y estado desconocido formal para tareas largas, reintento acotado con idempotencia, puerta de evidencia con canario malo plantado, juez contra el log real, QA por rondas con regresion que bloquea la entrega, permisos sensibles solo con palabra expresa del dueno y nunca autoaprobacion, cuota con frescura declarada y aprendizaje activo que solo persiste con confirmacion. Comando `/guardianes` (35 comandos), paquete `internal/guardianes` en Go propio, determinista a 0 tokens, sin red ni credenciales. Diez repos analizados con licencia verificada: concepto MIT/Apache reescrito con credito, sin licencia y AGPL rechazados para instalar, ninguno instalado. Instaladores completos v0.67: Linux, Windows, macOS, Termux, APK Android y USB portable con SHA-256, mas ISO ChaseOS. Detalles: [docs/version-0.67.md](docs/version-0.67.md).

## Novedades 0.68–0.70 — módulos cableados, allowlist segura y diez frentes Go puro

### 0.70 — diez frentes nuevos a 0 tokens, cableados desde el binario

| Capacidad nueva | Nombre invocable | Qué hace, sin gastar tokens |
|---|---|---|
| Automejora reforzada | (interna, `mi uso`) | Tasas de éxito/fallo por ruta, detección de consultas al modelo repetidas (≥2) y propuestas idempotentes `promover-0-tokens-<hash>` con persistencia atómica `0600`; nada se auto-aplica sin aprobación del dueño |
| RAG persistente | (interna) | Almacén local concurrente con deduplicación por SHA-256, borrado por fuente, filtros, guardado JSONL atómico `0600` y búsqueda híbrida |
| Fuzzy y fonética | `fuzzy-match` | Levenshtein, Jaro-Winkler y Soundex para encontrar nombres parecidos aunque estén mal escritos |
| SimHash y Bloom | `simhash-dup` | SimHash64 + distancia de Hamming + filtro Bloom FNV-1a para detectar casi-duplicados sin leer todo |
| MultiMatch Trie | `extraer-claves` | Aho-Corasick (estilo FlashText) con límites de palabra Unicode para extraer muchas claves en una sola pasada |
| JSON Pointer/Diff/Patch | `json-patch` | RFC 6901 + RFC 6902 (`add`/`remove`/`replace`) para parchear JSON de forma exacta y reversible |
| Gráficos SVG unificados | `grafico-svg` | Barras, líneas y nuevo `tipo=dispersion`, reutilizando el mismo motor de gráficos |
| Walk-forward en papel | `walkforward-paper` | Dentro de muestra vs fuera de muestra, drawdown y alerta de sobreajuste; solo análisis, jamás dinero real |
| Colas M/M/c | `cola-mmc` | Erlang-C para capacidad y esperas en operaciones (estilo simpy básico) |
| HTML a Markdown | `html-a-md` | Quita `script`/`style`/`nav`/`footer`/`svg` y parámetros `utm_*`, dejando texto limpio |

Conteo real tras 0.70: **156 entradas / 275 nombres invocables** locales a 0 tokens. Los subagentes nativos de Chase ya existían con pruebas. Lo no viable en Go puro (OCR pesado, ML/GPU, LibreOffice completo) queda fuera del binario base, con respaldo opcional aislado en `internal/pybridge`. Detalle: [docs/version-0.70.md](docs/version-0.70.md).

### 0.69 — 115 módulos alcanzables y allowlist segura para el modelo

Los 115 paquetes antes huérfanos quedaron cableados mediante `internal/modulos`: `chase modulos help` en terminal, `modulo: <cmd>` y `modulos help` en chat (CLI, Desktop, Telegram, WhatsApp y Android) a 0 tokens, y una sola herramienta del modelo, `ejecutar_modulo`, sin meter 115 esquemas en el prompt. Esa herramienta pasa por una **allowlist segura** de cálculo puro en memoria: lectura arbitraria de disco, red/SSRF, `storage-gc` y ejecución WASM quedan bloqueados desde el modelo (`PERMISSION_DENIED`) y disponibles solo vía CLI del dueño. Android/Termux reconoce los mismos subcomandos (`config`, `repomap`, `patch`, `filosofia`, `modulos`, `compact`). Puerta contra huérfanos: `checkreach` en verde (0 huérfanos nuevos).

### 0.68 — seguridad del panel y herramientas locales reales

Panel con cookie protegida y CSP con nonce, sandbox que mide bytes reales de ZIP, mapa del repositorio, parche con vista previa y rollback, compactador, búsqueda BM25, configuración tipada y CI fijada por SHA con govulncheck, lint y fuzzing. Conteo honesto: las «100 mejoras» son 100 compromisos apoyados en implementaciones distintas, no 100 piezas separadas.

### Estado y límites honestos (actualizado)

Chase v0.70 publicado con 21 instaladores e ISO ChaseOS v0.69-debian; v0.70 en cierre con el mismo estándar (21 instaladores, ISO, vitrina y 10 README sincronizados con tamaños reales). Límites declarados: firma Ed25519 de releases opcional hasta que el dueño cargue la clave; pruebas físicas en teléfono, HP, Windows, macOS y USB pendientes del dueño — CI/QEMU no sustituyen hardware real; WiFi del kernel propio sigue esperando hardware real.
