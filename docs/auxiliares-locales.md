# Auxiliares locales

Orden del dueño, 2026-12-16: «auxiliares locales». Cuando Chase
corre con su modelo local descargado y su motor propio (sin Ollama
y sin API), los auxiliares que ese motor puede hacer de verdad
corren **en tu equipo**, no en una API:

| Clase | Local hoy | Cómo |
|---|---|---|
| Texto auxiliar | ✅ | Mismo modelo local, motor propio |
| Decisiones (clasificar/puntuar) | ✅ | Mismo modelo local en modo chat |
| Embeddings | ✅ | Mismo GGUF, motor arrancado con `--embedding` (`/v1/embeddings`) |
| Rerank | ✅ | Ranking local BM25 primero; el auxiliar de decisiones reordena y Chase valida la permutación antes de confiar |
| Visión / video | ❌ honesto | El catálogo local probado es solo texto: Chase no finge ver. OCR y herramientas locales primero; visión real = modelo de visión en tu API o uno local que tú apuntes (`CHASE_MODEL_VISION` + `_BASE`) |
| Voz (TTS) | Dispositivo primero | En el celular, la voz del equipo; TTS local propio todavía no, API opcional |
| Transcripción (STT) | Dispositivo primero | Dictado del equipo; transcripción local propia todavía no, API opcional |
| Imagen / generación de video | ❌ honesto | Sin motor local todavía; prometerlo en un PC humilde no sería honesto, API opcional |
| Decisión de audio | ❌ honesto | Necesita modelo de audio, API opcional |

En el chat, en cualquier canal:

- «auxiliares locales» — la tabla viva de tu equipo: qué corre
  local, qué va por tu API y qué falta, con la ruta honesta.
- «modelo local» → «descárgalo» — si aún no tienes el modelo,
  Chase recomienda según tu RAM, lo descarga y lo usa él mismo;
  los auxiliares locales quedan activos con él, sin configurar
  nada más.
- `/model auxiliares` — las ranuras por clase, marcando
  «local en tu equipo, sin API» cuando aplica, más las opciones
  de tu API con precio.

Reglas que no cambian: herramientas locales deterministas primero
siempre; el auxiliar solo entra cuando lo local no alcanza; una
clave solo viaja a la base configurada para su propia clase; y
ninguna clase se declara local si el motor no puede hacerla.
