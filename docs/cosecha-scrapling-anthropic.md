# Cosecha: extracción web cortés e ingeniería de agentes

Autor: Lucas Mateo Tabares Franco · Licencia MIT

[Español](cosecha-scrapling-anthropic.md) · [English](cosecha-scrapling-anthropic.en.md)

## Scrapling (D4Vinci, BSD-3-Clause)

Chase estudió Scrapling, el marco de extracción web de D4Vinci con
licencia BSD-3-Clause, y reimplementó sus ideas buenas en Go nativo
(`internal/webextract`), sin copiar su programa Python. Crédito y
aviso: Scrapling es © D4Vinci y colaboradores, distribuido bajo
BSD-3-Clause; esta reimplementación conserva la atribución y no usa
el nombre de Scrapling para respaldar a Chase.

Lo cosechado y funcionando, con pruebas: selector adaptativo con
huella estructural (etiqueta, id, anclas `data-testid`, clases, ruta
de ancestros y forma del texto) y confianza reportada con su porqué;
búsqueda de elementos similares; escalera de lectura por costo que
empieza por datos estructurados (JSON-LD, OpenGraph, título) y sigue
con texto legible; texto limpio y saneado contra inyección de
instrucciones web antes de llegar al modelo, contando las líneas
retiradas; ritmo cortés por dominio que respeta intervalos y
retrocede ante 429/503 con `Retry-After`; rastreo pausable y
reanudable con límites visibles de páginas y profundidad, solo mismo
dominio; sesiones del dueño cifradas con AES-GCM y revocables;
respuestas guardadas para desarrollo sin golpear sitios; generador de
selectores robustos; herramientas web pequeñas con origen y fecha en
cada extracción; protección SSRF que revalida cada redirección contra
red privada; y estadísticas honestas de ruta, bytes, caracteres,
elementos y tiempo.

Lo dejado pasar con su razón: suplantación de huella, evasión de
CAPTCHA, proxies residenciales, rastreo indiscriminado y recolección
masiva de datos personales. Un muro sigue siendo un muro.

Medición del prototipo, contra páginas de prueba y su copia
rediseñada (clases renombradas, contenedor nuevo): el elemento del
precio se reubica con confianza reportada y el texto nuevo correcto;
los similares se encuentran; el saneado retira 2 de 2 líneas de
inyección conservando los datos; el ritmo espera el intervalo y
retrocede ante 429; el rastreo pausado no avanza, guardado y cargado
reanuda y visita solo el dominio permitido. Todo en
`internal/webextract/webextract_test.go`, verde en CI.

## Método de ingeniería de agentes de Anthropic

Del método publicado por Anthropic se cosechó la disciplina, en Go
nativo (`internal/agenteng`), sin nube ajena ni enjambre caro por
defecto: enrutamiento con criterio entre flujo fijo local a cero
tokens y agente libre solo cuando hace falta razonar (el enrutador de
intenciones de la 0.07, ahora medido); contexto como presupuesto
finito que conserva el conjunto más pequeño de alta señal y nombra lo
descartado; carga progresiva de herramientas por índice corto y
apertura bajo demanda; diseño de herramientas pocas y claras con lint
de vaguedad y costo en tokens; filtrado de datos en código antes del
modelo; memoria estructurada fuera del contexto con notas y
compactación de una línea por clave; arnés de trabajo largo con
puntos de control y reanudación con evidencia; evaluaciones con
frases reales y erratas midiendo aciertos, tokens, tiempo y memoria;
seguridad por contención con permisos, presupuesto y carpetas, sin
sermones; y multiagente solo donde el trabajo se parte de verdad, con
responsable que sintetiza y verificador distinto de quien produce.

Medición antes y después del enrutamiento, con 12 frases reales de
Lucas incluidas erratas (`internal/agent/intent_eval_test.go`): el
comportamiento ingenuo anterior acertaba 5 de 12 y disparaba búsqueda
web 5 veces; el enrutador actual acierta 12 de 12 y dispara web solo
3 veces, exactamente en los casos de información externa actual.
