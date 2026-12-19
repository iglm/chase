# Sonda histórica de catálogo compatible: qué modelos respondieron (2026-12-15)

> **Documento histórico.** Sonda de catálogo de su fecha, conservada como evidencia; los modelos y precios vigentes se leen en vivo y en [panel-llm-mensual.md](panel-llm-mensual.md).

[English](sonda-catalogo-historica.en.md)

> Registro histórico de medición, no una recomendación de
> proveedor. Para instalaciones nuevas Chase sugiere
> **OpenRouter** (recomendado), las **APIs oficiales** de cada
> plataforma o runtimes locales. Una configuración compatible
> ya existente sigue funcionando en silencio, sin destacarse en
> setup, Android, README ni en esta documentación. Ver
> [proveedores.md](proveedores.md).

Sonda barata sobre los 44 modelos del catálogo vivo `/v1/models`:
una llamada mínima por modelo (`Responde solo: OK`, `max_tokens=64`,
`reasoning_effort=low`, temperatura 0) y un reintento ante 502/503.
Datos crudos: `benchmarks/chase-vs-hermes-2026-12-15/sonda-catalogo.csv`.

## Resultado

| Clase | N | Modelos |
|---|---:|---|
| Funciona limpio | 21 | claude-haiku-5-5 (lento: 28,4 s), claude-opus-5-5, claude-opus-5-5-max (19,3 s), deepseek-v4.1-flash-1017-abliterated, deepseek-v4.1-flash-1017-abliterated-fast, deepseek-v4.1-flash-1214-abliterated, glm-5.3, glm-5.3-abliterated, glm-5.3-flash, gpt-5.5, gpt-5.6-luna, gpt-5.6-sol, gpt-6-luna, gpt-6-sol, gpt-6.1-sol, gpt-6.2-astra, gpt-6.3-astra, grok-4.6, grok-4.7, kimi-k3, kimi-k3.1-pro |
| Funciona pero infla contexto | 6 | gemini-4-neon (6.924 tokens de entrada), glm-5.3-flash-uncensored (14.033), glm-5.3-uncensored (14.348), gpt-5.6-terra (3.475), gpt-6-astra (4.133), gpt-6.2-sol (5.082). La ruta inyecta un prompt oculto enorme: descartados para Chase. |
| Vacío por razonamiento | 2 | deepseek-v4-flash-0731 y glm-5.2 quemaron los 64 tokens de salida razonando (`finish_reason=length`, contenido vacío). Con `max_tokens=500` deepseek-v4-flash-0731 sí responde: útil solo con tope amplio. |
| No disponible | 15 | 503: claude-fable-5-2, claude-opus-4-6/4-7/4-8, deepseek-v4.1-flash, deepseek-v4.1-flash-1017, gemini-4-argon, grok-4.5. 403 «currently unavailable»: claude-opus-5, deepseek-v4.1-flash-1017-hq, mimo-v2.6-flash, mimo-v2.6-pro. 429/422 ocupado: claude-sonnet-5, gemini-4-carbon. Formato distinto: claude-sonnet-5-5. |

## Por qué en un agente funciona y en otro no

No es magia: el catálogo medido era un agregador con rutas distintas por modelo.

1. **Formato de API distinto.** `claude-sonnet-5-5` rechaza
   `/v1/chat/completions` (400 `unsupported_api_format`): solo acepta
   `/v1/messages` formato Anthropic. Un agente que hable Anthropic lo
   usa; uno OpenAI-compatible, no. Aun en su formato dio 429.
2. **Tope de salida.** Chase pide máximo 500 tokens y razonamiento
   bajo; Hermes pide miles y manda herramientas. Un modelo razonador
   con tope corto devuelve vacío en Chase y responde en Hermes
   (deepseek-v4-flash-0731: vacío a 64, OK a 500 en ambas formas).
3. **Contexto inflado por ruta.** Algunas rutas inyectan prompts
   ocultos de 3.500 a 14.348 tokens. En Hermes eso se esconde entre
   sus 15.501 tokens; en Chase rompe el presupuesto y se nota.
4. **Disponibilidad por ruta y momento.** 503/403/429 son del
   proveedor aguas arriba, no del agente: deepseek-v4.1-flash y
   mimo-v2.6-flash fallaron igual en forma Chase, forma Hermes con
   herramientas y forma mínima. Kimi-k3 dio 502 en la sonda anterior
   y OK en esta: es intermitencia, no incompatibilidad.
5. **Parámetros.** Temperatura, `reasoning_effort`,
   `max_tokens` vs `max_completion_tokens` y herramientas cambian
   qué ruta acepta la petición; por eso Chase reintenta el dialecto
   ante 400 y trata vacío/truncamiento como fallo reintentable.

## Cadena que quedó tras la sonda (histórico)

Diario: `glm-5.3-flash` (limpio, 22 tokens de entrada, 1,95 s,
US$0,025/M). Respaldo automático:
`deepseek-v4-flash-0731 → deepseek-v4.1-flash` (kimi-k3.1-pro salió tras el cara a cara: 11/25 HTTP 503).
Sale `mimo-v2.6-flash` (403 en todas las formas) y
`deepseek-v4.1-flash` baja de diario a último respaldo mientras
siga en 503. Lista propia con `CHASE_FALLBACK_MODELS` siempre manda.

Repetir una sonda así cuando el catálogo medido cambie: estar en
`/v1/models` no garantiza que el modelo responda.

## Lectura de niveles en aquella sonda (histórico, no recomendación actual)

- **Diario: `glm-5.3-flash`.** Limpio, rápido y barato; lo frecuente
  ni siquiera llega al modelo.
- **Fuerte/frontera: `gpt-6.3-astra`** (defecto de
  `CHASE_MODEL_STRONG`, solo cuando se pide nivel fuerte). En sonda
  respondió limpio sin inflar contexto (21 tokens de entrada) y en
  la labor de clasificar fue correcto. Como Chase empaca pocos
  tokens, el modelo carísimo se usa escaso y rinde calidad de
  frontera a costo de bolsillo.
- **Alternativa fuerte: `claude-opus-5-5`** (limpio, 2,34 s).
  Evitar su variante `-max` para diario: 19,3 s.
- **Descartados aunque funcionen:** rutas que inflan contexto
  (gemini-4-neon, *-uncensored, gpt-5.6-terra, gpt-6-astra,
  gpt-6.2-sol), lentos (claude-haiku-5-5, 28,4 s) y variantes
  abliterated/uncensored como defecto, por calidad no verificada.

## Cara a cara serio (2026-12-15, tope US$1)

Los 4 candidatos contra las 25 tareas multi-paso que Chase falló
offline (prompt exacto, temperatura 0, razonamiento bajo,
`max_tokens=1500`, una repetición). Costo estimado US$0,109368 de
US$1 autorizado (saldo US$9,2747 → US$9,1637 con uso concurrente).
Datos crudos y arnés reproducible:
`benchmarks/cara-a-cara-modelos-2026-12-15/`. Puntuación verificada
por agente distinto: el parser original castigaba miles con espacio,
menos Unicode y separador LaTeX; corregido y re-puntuado sin gastar
API (Claude pasó de 15/25 a 24/25: no fallaba matemática, fallaba
formato).

| Modelo | Aciertos | Valores | Tokens entrada/salida | Costo US$ | US$/correcta | Latencia mediana | Vacías/errores |
|---|---:|---:|---:|---:|---:|---:|---:|
| gpt-6.3-astra | 25/25 | 97/97 | 115.982 / 13.785 | 0,084349 | 0,003374 | 9,45 s | 0/0 |
| claude-opus-5-5 | 24/25 | 93/97 | 8.698 / 21.871 | 0,021398 | 0,000892 | 23,63 s | 1/0 |
| glm-5.3-flash | 21/25 | 83/97 | 4.164 / 9.758 | 0,000348 | 0,000017 | 5,55 s | 2/0 |
| kimi-k3.1-pro | 13/25 | 51/97 | 3.740 / 7.170 | 0,003273 | 0,000252 | 6,87 s | 12/11 |

Lectura honesta:

- **Astra confirma el nivel fuerte**: único 25/25 y resolvió FIN-06,
  donde los otros tres quemaron la salida razonando y devolvieron
  vacío. Pero su ruta infla la entrada a 3.598–6.244 tokens por
  llamada (mediana 3.646) con el mismo prompt que a los demás les
  cuesta 161–350: el 89 % de su costo es entrada oculta. Sigue
  siendo de bolsillo (US$0,003374 por tarea seria correcta) solo
  porque se usa escaso y explícito; nunca diario.
- **Opus es alternativa fuerte real**: 24/25 (100 % de las que
  respondió) y 3,8× más barato por correcta que Astra, pero lento
  (mediana 23,63 s) y también vacío en FIN-06.
- **GLM se queda diario**: 21/25, el más rápido y ~200× más barato
  por correcta que Astra; sus 2 vacías por truncamiento ya caen al
  fallback automático.
- **Kimi sale del respaldo**: acertó 13/13 de las que respondió,
  pero 11/25 dieron HTTP 503 tras reintentos. Un respaldo que no
  está disponible el 44 % de las veces no respalda. Cadena nueva:
  `deepseek-v4-flash-0731 → deepseek-v4.1-flash`.
