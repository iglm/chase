# Requerimientos de RAM y CPU de Chase (medidos, no adivinados)

> **Medición histórica (2026-12-15, numeración anterior).** Las cifras son de esa medición y esa versión; el binario vigente es Chase 0.06 de la serie nueva.

[English](requerimientos-ram-cpu.en.md)

Autor: Lucas Mateo Tabares Franco. Fecha de medición: 2026-12-15.
Versión medida: **Chase 0.20.0**, binario `linux/amd64` de
12.230.808 bytes, en un servidor de 4 núcleos con carga paralela
(load average 1,48–2,89 durante la medición). Cerebro sintético de
201 notas. Sin clave de modelo: todo lo medido es determinista y
cuesta **0 tokens**. La RAM es escasa en dispositivos pequeños; por
eso esta página da cifras medidas y perfiles por dispositivo, para
que nadie tenga que adivinar si Chase sirve en su equipo.

## Lo que Chase consume de verdad (pico de RAM del proceso)

| Tarea (0 tokens) | Pico RAM | Tiempo mediano |
|---|---|---|
| Arrancar (`chase -version`) | 14 MB | 0,02 s |
| Cálculo en lenguaje natural, cerebro vacío | — | 0,02 s |
| Cálculo con cerebro de 201 notas | 35 MB | 0,23 s |
| Grafo de 201 notas / 600 conexiones | 26 MB | 0,11 s |
| Backtest de ejemplo (trading) | 36 MB | 0,28 s |
| Estado de trading | 35 MB | 0,23 s |
| Búsqueda en memoria | 34 MB | 0,29 s |
| Scheduler en reposo | 35 MB | 0 % CPU |
| Desktop en reposo | 33 MB | 0 % CPU |

Prueba de techo duro con cgroup (`systemd-run -p MemoryMax=…`,
sin swap): cálculo y grafo completaron con techo de **32 MB**;
con 24 MB ya no completaron. Es decir, el proceso Chase vive en
~32–36 MB; el resto de la RAM del dispositivo es para el sistema
operativo y lo demás que corra en él.

CPU: **1 núcleo basta**. Con `taskset -c 0` (un solo núcleo) el
cálculo con cerebro de 201 notas tardó 0,25 s; la mayor parte es
indexar el cerebro al arrancar, no la tarea. En reposo, 0 % CPU:
Chase no quema procesador esperando.

Disco: binario instalado ~12 MB; descargas de la release v0.20.0
entre 4,6 y 5,2 MB según arquitectura (amd64, arm64, armv7, armv6,
386, riscv64, ppc64le, s390x, macOS, Windows, Termux/Android).
El cerebro crece con tus notas; el programa no.

## Perfiles por dispositivo (RAM total del equipo)

| RAM total | Qué cabe | Ejemplo |
|---|---|---|
| 128 MB | Chase determinista + canales, modelo en la nube o en otro equipo de la red. Linux ligero. | Gateway IoT, router con Linux, placa ARM pequeña |
| 256 MB | Lo anterior cómodo, cerebro mediano, scheduler 24/7 | Raspberry Pi Zero 2 W / Pi 3, mini-PC viejo |
| 512 MB–1 GB | Desktop, varios canales, cerebro grande, documentos | Raspberry Pi 4 (1 GB), teléfono con Termux |
| 2 GB | Todo lo anterior con holgura + Qwen2.5-0.5B local medido (646 MB RAM pico, 4/5 tareas) | PC modesto, Pi 4/5, VPS barato |
| 4 GB | Chase + Qwen2.5-1.5B local medido (1.888 MB RAM pico, 4/5) | PC de escritorio, Pi 5 |
| 8 GB+ | Chase + Qwen2.5-3B local medido (3.596 MB RAM pico, 5/5); modelos mayores según RAM, el límite es el modelo, no Chase | Estación de trabajo |

Regla práctica: **Chase = ~36 MB; el modelo local es el que manda**.
Sin modelo local, cualquier equipo con Linux y 128 MB de RAM total
puede llevar a Chase. Con modelo local, suma la RAM del modelo
(ver [OFFLINE_AND_MODELS.md](OFFLINE_AND_MODELS.md), donde cada
modelo probado declara su RAM medida).

## Chase en procesos de internet de las cosas (IoT)

Chase es un binario para un sistema operativo (Linux, Windows,
macOS, Android/Termux), **no firmware para microcontroladores**
tipo ESP32: en un despliegue IoT va en el **gateway** (Raspberry
Pi, router Linux, mini-PC de la finca) y los sensores se leen por
la red local o por archivos que Chase procesa a 0 tokens:
registros CSV/JSON de sensores, umbrales, alertas programadas con
el scheduler y resúmenes sin gastar tokens. Como el proceso cabe
en 32 MB y duerme a 0 % CPU, puede compartir un gateway de
128–256 MB con el resto del sistema de la finca.

El autor escribió sobre esto: *El internet de las cosas en la
agricultura — Sensores, automatización y energía en la finca*
(622 páginas, DOI
[10.5281/zenodo.24403624](https://doi.org/10.5281/zenodo.24403624),
lectura en https://lucasmateo.cloud/libro/internet-cosas).

## Comparativa honesta con otros agentes

Ojo con la métrica: de Chase damos el **pico medido del proceso**;
de los demás, el **mínimo documentado para la máquina completa**
que publica cada proyecto (consultado el 2026-12-15). No son la
misma cifra, y se declara para no inflar la comparación.

| Agente | Mínimo documentado (máquina) | Recomendado | Fuente |
|---|---|---|---|
| **Chase** | Proceso medido: pico 36 MB, techo probado 32 MB; equipo desde 128 MB | 256 MB sin modelo local | Esta medición |
| Hermes Agent | 1 GB RAM, 1 núcleo, 500 MB disco (Docker, modelo en nube) | 2–4 GB, 2 núcleos | Guía Docker oficial, resumida en [heyhermes.app](https://www.heyhermes.app/guides/hermes-agent-hardware-requirements) |
| OpenClaw | 1 GB RAM, 1 núcleo, ~500 MB disco | 2 GB+ | FAQ/Raspberry Pi oficiales, resumidos en [oneclickclaw.io](https://oneclickclaw.io/guides/openclaw-server-requirements) |
| Claude Code | 4 GB RAM o más, x64/ARM64 | — | Requisitos oficiales de Anthropic, resumidos en [omniscio.com](https://omniscio.com/guides/claude-code-system-requirements) |
| Dify (autohospedado) | 2 núcleos, 4 GiB RAM | 8 GB con uso real | [docs.dify.ai](https://docs.dify.ai/en/self-host/deploy/advanced-deployments/local-source-code) |
| n8n (autohospedado) | Sin mínimo oficial; su guía Compose pide 4 GB y 2 vCPU para la pila completa | 2–4 GB según flujos | Resumen en [zerocli.com](https://zerocli.com/blog/n8n-system-requirements/) |
| Open WebUI | Sin mínimo oficial; su modelo de embeddings usa ~500 MB por worker | 2 GB+ sin modelo local | Resumen en [partvps.com](https://partvps.com/servers/open-webui) |

La diferencia no es magia: Chase es un solo binario Go sin
Python/Node, sin navegador obligatorio y sin cargar catálogos
enteros en memoria; las herramientas locales hacen el trabajo y
el modelo —si se usa— solo redacta con contexto mínimo. A cambio,
los demás tienen ecosistemas más grandes; ver
[comparativa-agentes.md](comparativa-agentes.md).

## Adaptar Chase a un equipo muy limitado

```bash
# 1 núcleo y techo de memoria duro (Linux con systemd)
systemd-run --scope -p MemoryMax=64M -p MemorySwapMax=0 \
  chase -cerebro ~/cerebro "cuanto es 1234 por 56"

# Sin systemd: limitar el heap de Go y los hilos
GOMEMLIMIT=48MiB GOMAXPROCS=1 chase

# Modelo de contexto pequeño: declarar su ventana real
CHASE_MODEL_CONTEXT_TOKENS=2048 chase
```

Y la decisión que más RAM ahorra: modelo en la nube o en otro
equipo de la red local, y Chase determinista en el dispositivo
pequeño haciendo el 0-tokens de siempre.

## Reproducir la medición

```bash
/usr/bin/time -v chase -cerebro <cerebro> "cuanto es 1234 por 56"
# Maximum resident set size = pico de RAM del proceso
chase graph -cerebro <cerebro>
```

Medido el 2026-12-15 sobre Chase 0.20.0; si una versión futura
cambia estas cifras de forma importante, esta página se actualiza
con la nueva medición, no con una estimación.
