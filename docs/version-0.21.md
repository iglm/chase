# Chase 0.21 — Más trabajo al modelo: el hilo ya no secuestra la pregunta nueva

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## El fallo

Lucas lo evidenció el 2026-12-19: después de una conversación
adulta respondida bien por el modelo, preguntó dos veces
«cuantos ejercicios tiene el álgebra de valdor» y Chase respondió
con reglas locales sin modelo recitando el hilo anterior, incluso
recursivamente, sin responder la pregunta.

La causa raíz estaba en el orden y en el disparador: el recuerdo
del hilo corría antes del modelo, capturaba cualquier pregunta
que empezara por «cuantos» y bastaba compartir una palabra común
de más de tres letras con el turno anterior —en su caso, «tiene»—
para secuestrar una pregunta factual nueva. Al repetirse la
pregunta, la recitación entraba al hilo y la siguiente respuesta
recitaba el propio fallo.

## La corrección y la auditoría

Por orden de Lucas de darle más trabajo al modelo, se auditó todo
lo que interpretaba intención, tema, hilo, memoria, búsqueda o
respuesta antes del modelo y se degradó a respaldo sin modelo o a
herramienta invocable por el modelo:

- El recuerdo del hilo solo entra en respaldo sin modelo y solo
  con pregunta explícita por la conversación o referencia clara
  como «eso pero más corto»; una pregunta factual nueva jamás es
  seguimiento por empezar con interrogativo ni por compartir
  palabras comunes, y la misma pregunta repetida no se recita.
- El comandante por lista numerada, la identidad local del dueño,
  la respuesta local de imposibilidad, el cerebro fluido que
  clasificaba clase, tema y pistas y reemplazaba el resumen, la
  reescritura local de peticiones largas, la clasificación de
  charla que escondía el catálogo de herramientas, la expansión
  local de referencias y el pie visible de reglas en sombra dejan
  de interpretar antes del modelo.
- La vía rápida queda solo lista blanca exacta cerrada: comandos
  explícitos con gramática cerrada, aritmética pura, DOI solo,
  fecha ISO real, conversión exacta y sintaxis formal exacta como `/hora`, `calc:` y
  `sha256:`. Anotar, agenda, buscar, memoria, diagnóstico,
  capacidad, identidad y cálculo con palabras ya no secuestran:
  los recibe el modelo y él invoca las manos, con notas y
  encargos añadidos al catálogo invocable.
- Se quedan intactas las reglas que protegen: secretos,
  fabricación de evidencia, peligro consecuente y permisos.
- El mensaje viaja literal al modelo, sin quitar vocativos ni
  reescribirlo; el catálogo compacto viaja siempre y el modelo
  decide según su criterio si conversa, busca, usa memoria o
  invoca otra herramienta. Sin modelo o si el modelo falla, Chase declara modo
  degradado y no sustituye al modelo con recuerdo, memoria ni caché.

## Medición

Batería permanente de 30 turnos con conversación adulta, cambio
de tema a Baldor con errata y repetición, referencias reales,
pregunta por el hilo, factual común, notas, búsqueda, memoria,
agenda, diagnóstico, capacidad, ironía, ambigüedad, negación,
identidad, imposibilidad, lista numerada, cálculo con palabras,
lista blanca exacta y seguridad:

- Antes (0.20): 14 de 30 turnos llegaban al modelo, el 47 %;
  16 llamadas y unos 1.920 tokens de entrada aproximados;
  prompt máximo de 5.841 caracteres.
- Después (0.21): 24 de 30 turnos llegan al modelo, el 80 %;
  24 llamadas y unos 2.880 tokens de entrada aproximados;
  prompt máximo de 8.781 runas.

El gasto sube porque el modelo por fin piensa los turnos que
antes secuestraban las reglas, pero el contexto no se infló: el
prompt máximo creció por el catálogo especializado y la traza, sin secuestrar turnos. Los 6 turnos que siguen locales son
exactamente lista blanca exacta y seguridad.

## Invariante estructural

Toda pregunta nueva, seguimiento o cambio de tema en lenguaje
natural va primero al modelo. Lo local solo protege, ejecuta
herramientas elegidas por el modelo o comandos formales exactos,
y acelera una lista blanca de sintaxis formal sin efectos ni
interpretación de intención. Memoria, resumen, caché y
coincidencias locales son evidencia de contexto, nunca respuesta;
solo protagonizan si el usuario pide recordar, resumir, citar u
repetir, y aun entonces el modelo compone la respuesta.

Cada respuesta declara origen —modelo, fast-path, estado del
sistema, seguridad o degradado— y la puerta de calidad bloquea
resumen no pedido, eco literal y origen memoria/resumen/caché sin
pedido explícito, registra el motivo y reencamina una vez al
modelo. Si el modelo no está o falla, el modo degradado se declara
sin sustitución por recuerdo. La traza por turno registra ruta,
motivo, recuerdo explícito, llamada al modelo, contexto con
procedencia, origen y huella del prompt.

El último mensaje viaja literal e intacto. Las respuestas
anteriores del asistente no son hechos; la memoria solo nace de lo
afirmado por el usuario, una herramienta, un archivo o fuente
citada, o una confirmación. Está prohibido resumir resúmenes: el
resumen extractivo nace de turnos originales con identificadores de
fuente, rol, fecha y confianza. Olvidar retira también resumen y
derivados de sesión.
