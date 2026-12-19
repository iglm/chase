# Chase 0.14 — El agente deja de ser un buscador por defecto

Lucas Mateo Tabares Franco reportó el 2026-12-19, riéndose pero
con reclamo real: todo lo que le ponía en el chat a Chase lo
mandaba por SearXNG, y preguntó si la estrategia de ahorro de
tokens era simplemente que el agente es un buscador, porque esa
no era la intención. Tenía razón, y la causa raíz estaba en el
código, no en su configuración ni en la búsqueda escalonada de
la 0.12.

## Qué pasaba

Una regla vieja de «tool-first estilo Perplexity» en
`naturalWebIntent` mandaba a investigación web toda pregunta
factual que empezara por qué, quién, cuándo, dónde, cuál,
cuánto o por qué, antes de llegar al modelo, y esa ruta saltaba
el clasificador de intención que sí tiene la doctrina correcta.
Como SearXNG es el primer motor configurado en el servidor, casi
todo salía por SearXNG. Es como si en la finca cada pregunta del
dueño, incluso «por qué se amarilla el café», se mandara a
preguntarle al pueblo en vez de responder el mayordomo que ya
sabe: el agente conversaba poco y buscaba por defecto.

Medición antes de corregir, con 26 frases reales variadas
(conversación, capacidad propia, tarea local, diagnóstico,
recordatorio y búsqueda explícita): caían en web 16 de 26
cuando solo 6 debían; la mitad de las frases que no pedían
búsqueda terminaban buscando.

## La corrección

La web entra solo cuando la persona pide buscar («busca…»,
«investiga…», «búscalo en la web») o cuando el dato es externo
y actual (precio de hoy, dólar hoy, clima hoy, últimas
noticias, última versión). La pregunta factual común («qué es
la roya», «quién fue Bolívar», «cuál es la capital de Francia»)
es conversación para memoria y modelo. Capacidad propia, tarea
programada, diagnóstico, archivos, hilo y herramienta local
jamás van al buscador, aunque la frase empiece por un
interrogativo: la ruta natural ahora respeta el clasificador de
intención en vez de saltarlo.

El ahorro de tokens queda como era la intención original:
resolver local y determinista lo que se pueda a 0 tokens
(cálculo, diagnóstico, recordatorios, memoria) y modelo para
conversar y razonar, con búsqueda solo cuando toca. Si falta
modelo, Chase lo dice y ofrece configurarlo con `chase setup`
en vez de disfrazar una búsqueda como respuesta de agente.

## Medición después

La batería permanente de enrutamiento
(`internal/agent/enrutamiento_web_test.go`, 33 frases con
erratas incluidas) queda en verde: caen en web 9 de 33,
exactamente las 9 que deben (búsqueda explícita o dato externo
actual), y ninguna de conversación, capacidad, diagnóstico,
recordatorio o tarea local.
