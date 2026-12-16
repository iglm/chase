# Herramientas en paralelo, subagentes y Swarm

[Español](swarm-subagentes.md) · [English](swarm-subagentes.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase ya no resuelve una sola cosa por turno. Cuando el trabajo se
puede partir en pedazos independientes, los corre **al mismo
tiempo**: varias herramientas locales en paralelo, subagentes con
rol, y tandas tipo Swarm. Todo en lenguaje natural, sin comandos.

## Cómo pedirlo

| Pedido | Qué pasa |
|---|---|
| `en paralelo: cuánto es 2+2; convierte 5 kg a libras; sha256 de hola` | Las herramientas locales corren a la vez, a 0 tokens |
| `subagentes: revisa el costo; busca el riesgo; propón la salida` | Cada subtarea va a un clon de Chase con uno de los 6 roles |
| `swarm: tarea 1; tarea 2; tarea 3` | Lo mismo, pensado para tandas |
| `¿qué es swarm?` | Explicación corta, 0 tokens |

Las subtareas se separan con `;` o una por línea; la numeración
(`1.`, `-`, `•`) se entiende y se limpia.

## Los 6 roles

Cada subagente lleva un rol, en rotación: **investigación**
(hechos y fuentes), **estrategia** (opciones y recomendación),
**ejecución** (resultado directo), **oposición** (fallos y
riesgos, sin complacencia), **optimización** (lo más simple y
barato) y **control de calidad** (cifras y completitud). Así el
enjambre mira el problema por varios lados en vez de repetirse,
como en la finca: uno revisa la hoja, otro la cuenta, otro el
riesgo, y el mayordomo junta todo.

## Reglas de la casa

- **Herramientas locales primero**: si una subtarea la resuelve
  una herramienta local, corre en paralelo a 0 tokens y no llama
  al modelo. Chase sí usa IA, extremadamente eficientemente.
- **Acotado siempre**: máximo 12 subtareas por tanda, 4
  trabajadores a la vez (`CHASE_SWARM_WORKERS`, tope 8), máximo
  3 subagentes con modelo por enjambre y 2 llamadas de modelo
  simultáneas, con tiempo límite por subtarea. Si las subtareas
  suenan dependientes («luego», «con eso»…), corren en serie. Un equipo humilde no se inunda.
- **Un subagente no despliega otro enjambre**: profundidad 1,
  para que el gasto no explote sin control.
- **Lo consecuente no corre en el enjambre**: borrar, enviar,
  pagar, publicar y similares vuelven para tu confirmación una
  por una, igual que en un turno normal.
- **Presupuesto compartido**: el gasto de modelo de todo el
  enjambre cae en el mismo ledger diario; el techo diario manda
  sobre el enjambre completo, no por subagente.
- **Fallos declarados**: si una subtarea falla, se dice en su
  sitio y las demás siguen; la síntesis es determinista (0
  tokens), con conteo de bien/fallo y tiempo del enjambre contra
  el tiempo que habría costado uno por uno.
- **Orden estable**: los resultados llegan en el orden pedido,
  no en el orden en que terminaron.

## Por dentro

El motor es `internal/swarm`: trabajos con rol, trabajadores
acotados por semáforo, timeout por trabajo vía contexto,
aislamiento de fallos y de pánicos, orden preservado y voto por
quorum (la misma idea del quorum sensing bacteriano de
`internal/microbe`: varios que coinciden son decisión, uno solo
es ruido). El cableado en el chat vive en
`internal/agent/swarm_answer.go` y usa clones del agente
(`CloneForParallelChat`) con estado por turno propio y stores
compartidos protegidos por mutex.

## Automático, sin pedirlo (M-299)

No necesitas prefijo: si tu mensaje trae varias partes (lista, líneas, `;`, varios pedidos unidos con «y»/«además», o una avalancha), Chase descompone, **informa el despliegue** («Despliego automáticamente N subagentes…») y ejecuta en paralelo; si las partes dependen entre sí, en serie. Una tarea profunda («analiza a fondo…», «compara…», «audita…») despliega subagentes por rol sobre el mismo tema. La avalancha va en filita por tandas de 12 hasta acabar, sin dejar nada pendiente ni inconcluso. Una pregunta simple o una sola herramienta nunca se secuestra. El techo real es el presupuesto diario, comprobado por adelantado; lo consecuente sigue volviendo para tu confirmación una por una.
