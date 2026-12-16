# Chase 0.19.5 — OpenRouter recomendado, sin plataformas grises

[Español](version-0.19.5.md) · [English](version-0.19.5.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **OpenRouter es el proveedor recomendado** y el primero en
  `chase setup` y en Android Configurar: Enter lo escoge, la URL
  viene automática y solo pegas tu clave.
- Chase sugiere **OpenRouter**, las **APIs oficiales** de cada
  plataforma (Google, OpenAI, Groq, Together, DeepSeek, Mistral,
  xAI) o un **modelo local** en tu equipo (Ollama, LM Studio,
  llama.cpp, LocalAI, vLLM, Jan, GPT4All).
- **No se nombran ni se recomiendan plataformas grises** en
  setup, Android, README ni documentación vigente.
- Una configuración compatible ya existente **sigue funcionando
  en silencio** para no romper nada, con nombre genérico en
  status e identidad; al reconfigurar, la sugerencia es migrar
  a OpenRouter, una API oficial o un modelo local.
- Incluye los modelos auxiliares por categoría y las
  herramientas locales anticipatorias de la tanda anterior,
  siempre con herramientas locales primero.
- **Termux arreglado:** `chase setup` ya no responde «Ese comando
  no lo conozco todavía: /data/data/com.termux/...». El binario de
  Termux ahora es linux/arm64 estático (el de Android recibía su
  propia ruta como primer argumento) y Chase además descarta esa
  ruta duplicada si un lanzador la inserta.
- **Maratón de pruebas M-205:** 86 frases de router (50 OK,
  36 problemáticas), 120 tareas de manos/seguridad (71 OK,
  49 fallo honesto) y 196 tareas CLI/setup/desktop. Corregidos:
  mercado lista-primero y «qué tengo en el mercado», notas/agenda
  ya no caen en listas de compras, «agenda una visita…» crea
  evento, preguntas personales ya no salen a la web, cálculo con
  typos («cuant es», «sumame», miles con puntos), rutas
  `Descargas/archivo` ya no colapsan a la carpeta (papelera de un
  archivo ya no mueve la carpeta entera), `ejecuta` ya no lee
  fuera de raíz ni filtra secretos con cat/grep/cp/mv ni corre
  scripts por ruta, sensibles `.envrc/.p12/.pfx`, FIFO no cuelga,
  `.jar/.desktop` no se abren, `CHASE_DESKTOP_PORT` se respeta,
  `chase version|update|help` y filtro `conectores` funcionan.
  Suite completa verde en servidor tras los arreglos.
