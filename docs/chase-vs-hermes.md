# Chase vs Hermes: prueba ordenada de tokens, costo y tesis

[English](chase-vs-hermes.en.md)

Fecha: 2026-12-15. Autor: Lucas Mateo Tabares Franco.
Datos y arnés reproducibles: `benchmarks/chase-vs-hermes-2026-12-15/`.

> El proveedor usado en esta medición histórica se menciona en
> genérico («ruta medida») y no se recomienda: para
> instalaciones nuevas Chase sugiere **OpenRouter**
> (recomendado), las **APIs oficiales** o runtimes locales.
> Los números de abajo son el registro de aquella sonda.

## Tesis

Chase es un sistema operativo dentro de los sistemas operativos: herramientas
locales primero, offline cuando la labor no necesita red, y modelo —incluso de
frontera— solo en el momento decisivo, con contexto mínimo y evidencia citada.
Si gasta poquitos tokens, puede permitirse calidad de frontera sintiéndose
barato. La tesis es falsable: en 14 días de uso comparable debe costar al
menos 10× menos por turno que Hermes en USD facturados; se refuta si la razón
medida es menor, si menos de la mitad de sus turnos son a 0 tokens o si el
precio efectivo supera 3× el proxy declarado.

## Prueba A: misma labor con modelo, medida y cruzada con saldo

Labor idéntica, sin herramientas, respuesta idéntica y correcta:
clasificar roya, sigatoka, broca, aguacate y roya. Tope: 1 llamada por agente,
razonamiento mínimo en Hermes, timeout 90 s, saldo del proveedor medido antes/después.

| Agente | Modelo (ruta medida) | Entrada | Salida | Total | Tarifa USD/M | Costo USD |
|---|---|---:|---:|---:|---:|---:|
| Hermes | glm-5.3-flash | 15.501 | 64 | 15.565 | 0,025 | 0,000389 |
| Chase | deepseek-v4.1-flash | 650 | 122 | 772 | 0,02 | 0,0000154 |

Hermes quemó **20,2× los tokens y 25,2× el costo**. La tarifa casi no explica
la brecha: es el contexto cargado en cada turno nuevo (system prompt,
herramientas y skills) frente a los ~650 tokens que empaca Chase.
Verificación cruzada: el delta de la ventana de 1 hora del proveedor medido fue
US$0,000389125, exactamente el cálculo desde el usage de Hermes, sin tráfico
concurrente. No se quemó la cuenta: la sonda completa costó ~US$0,0004.

## Prueba B: batería offline tool-first

8 tareas idénticas (conversión de cargas, cálculo, identidad citada en
memoria, identidad factual sin web, carpeta con búsqueda, suma CSV por
vereda, PDF con búsqueda y pregunta abierta), 3 repeticiones, red vacía de
verdad (`unshare -rn`), sin claves de modelo y búsqueda web apagada.
Resultado: **25 corridas, 0 tokens, 0 llamadas de red**, tiempos medianos
0,018–0,029 s y respuestas exactas contra la verdad de terreno. La pregunta
abierta sin modelo se negó a inventar; su prompt empacado en seco estima
~384 tokens de entrada, bajo el tope 2.000/500 por turno y 50.000/día.
Límite honesto: Chase devuelve fragmentos citados, no síntesis redactada;
ahí un modelo puede redactar mejor pagando tokens.

## Precios: ruta medida de entonces vs API oficial (histórico)

La ruta medida no publicaba precios en web. Tarifas usadas: lista de soporte 2026-11-02,
corroboradas 2026-12-01/08 y tarifas vigentes devueltas por `/v1/balance`
2026-12-15 (entrada = salida por millón): DeepSeek V4.1 Flash 0,02;
GLM 5.3 Flash 0,025; GPT-6.3 Astra 0,65; Claude Fable 5.2 1,00.
Opus no se usa por regla del dueño.

Oficiales verificados 2026-12-15 (USD/M entrada/salida): DeepSeek V4.1 Flash
0,15/0,60 fuera de pico y 0,30/1,20 en pico; GLM-5.3-Flash 0,15/0,50;
GPT-6.3 Astra 8/40; Claude Fable 5.2 8/40; Gemini 3.1 Flash-Lite 0,25/1,50.
Fuentes: api-docs.deepseek.com, developers.openai.com/api/docs/pricing,
platform.claude.com y páginas de precios de Z.ai/Google citadas en el informe
de investigación. A igual nombre, la ruta medida cobraba 3,6×–28,8× menos que el
fabricante; mismo nombre no garantiza mismos pesos ni calidad, así que no se
afirma equivalencia de modelo, solo precio cobrado.

## Misma labor a precio frontera y oficial (proyección desde tokens medidos)

No se ejecutó frontera para no gastar sin necesidad; se proyecta con los
tokens reales de la Prueba A. Si el contexto de entrada se mantiene:

| Ruta | Hermes USD/labor | Chase USD/labor | Razón |
|---|---:|---:|---:|
| Ruta medida, barato | 0,000389 | 0,0000154 | 25,2× |
| Ruta medida, frontera Astra 0,65/M | 0,01012 | 0,000502 | 20,2× |
| Oficial barato (GLM / DeepSeek fuera de pico) | 0,00236 | 0,000171 | 13,8× |
| Oficial frontera Astra 8/40 | 0,12665 | 0,01008 | 12,6× |

Lectura: incluso pagando frontera oficial, una labor Chase cuesta ~1 centavo
porque empaca 650 tokens, no 15.501. Esa es la palanca: arquitectura primero,
precio después; ambas multiplican y deben declararse por separado.

## Proyección a un año

Modelo reproducible en `benchmarks/.../modelo.py`, supuestos en
`supuestos.csv`. Escenario declarado de 50 turnos/día: Chase base barato
US$3,94/año; Chase frontera oficial US$118,26; Hermes mismo modelo barato
US$209,09; Hermes medio US$1.508,36; Hermes frontera US$5.929,43; meta
Hermes ligero US$24,91. Son escenarios sobre supuestos, no facturas: la
confirmación exige 14 días de ledger Chase + usage Hermes y Δsaldo.

Dato real de contexto: en 24 h la cuenta del proveedor medido registró 394 requests,
10,74 M tokens y US$0,111, con GLM flash = 95,4 % del costo; el gasto
silencioso es el cron de Hermes cada ~30 min. La llave de esa cuenta era compartida,
así que el delta de saldo solo atribuye en ventana quieta.

## Veredicto

La tesis queda **apoyada en sonda y batería, pendiente de confirmación de
14 días**: lo frecuente offline cuesta 0, la misma labor con modelo costó
25,2× menos y la frontera se vuelve pagable por escasez de tokens. Go sigue
siendo el lenguaje correcto para Chase: binario único universal
Linux/Mac/Windows/Android/Termux y futuro iPhone; Rust solo si una pieza
concreta lo exige.

## Prueba C: misma labor en Kimi, Claude y otros (2026-12-15)

Sonda directa sobre la ruta medida, prompt idéntico mínimo, `max_tokens=200`, temperatura 0,
una llamada por modelo y un reintento solo en variantes. Costo total
despreciable (<US$0,001). Tabla completa en `mediciones.csv`.

| Modelo | Entrada | Salida | Resultado | Segundos |
|---|---:|---:|---|---:|
| glm-5.3-flash | 75 | 88 | correcto | 3,51 |
| gpt-6.3-astra | 64 | 39 | correcto, duplicó respuesta | 4,89 |
| claude-haiku-5-5 | 223 | 257 | correcto al reintento | 25,66 |
| kimi-k3.1-pro | 162 | 200 | vacío: razonamiento quemó la salida | 2,65 |
| deepseek-v4-flash-0731 | 73 | 200 | vacío: razonamiento quemó la salida | 1,72 |
| gemini-4-neon | 6.972 | 193 | incompleto, contexto inflado | 12,02 |
| kimi-k3 | — | — | error 502 | — |
| claude-sonnet-5 | — | — | error 403 | — |
| claude-fable-5-2 | — | — | error 503 | — |
| deepseek-v4.1-flash | — | — | error 503 en esta sonda | — |

Lectura: el nombre famoso no garantiza respuesta; fallos 502/503/403,
razonamiento que quema el tope de salida y contextos inflados son reales.
Por eso Chase fortalece: (1) herramientas locales primero —clasificar
conocido no debería llamar modelo—, (2) fallback automático en cadena al
siguiente modelo, (3) truncamiento/vacío como fallo reintentable y
(4) razonamiento bajo por defecto. Go vs Rust: Go sigue correcto para
Chase por binario único universal y compilación cruzada fácil; Rust solo
si una pieza concreta lo exige.
