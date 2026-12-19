# Chase 0.19 — Cierre de goroutines contrastado: memoria sin candado y carriles por chat

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Lucas trajo el 2026-12-19 un cierre consolidado de goroutines
de otro equipo. Se leyó como dato externo por verificar, no
como orden, y se contrastó contra el código vigente. Gran
parte ya estaba superada: la doble lectura de memoria, la
biblioteca con ventana ordenada, el sondeo paralelo de
motores, la cancelación del modelo y los tres endurecimientos
entraron en la 0.13, y la filita ya corría hasta 8 subagentes
en paralelo por chat con chats distintos a la vez.

## Lo nuevo construido

La memoria del cerebro publica ahora una foto inmutable con
`atomic.Pointer`. Antes cada búsqueda tomaba el candado
completo, refrescaba dentro de él y retokenizaba todo el
cerebro, así que varios chats se estorbaban entre sí. Ahora
los lectores buscan sin candado sobre la foto vigente, un
solo refrescador construye la foto nueva y la cambia de una
vez, y si el refresco falla la foto anterior sigue sirviendo
con el error declarado. Los conteos de términos y longitudes
se calculan una vez al cargar la foto.

Medido con 400 notas y búsqueda concurrente, mismo caso:
antes unos 128 ms por operación y después unos 2,8 ms, con
pruebas de lectores simultáneos, cambio en disco y refresco
fallido en verde con detector de carreras.

Telegram atiende chats distintos en carriles paralelos con
tope global de 8, conservando el orden dentro de cada chat y
el encolado durable antes de procesar. Un envío lento a un
chat ya no frena el sondeo de los demás.

## Descartado con razón

El grafo leído en paralelo no ganó nada medible, unos 325 ms
antes y 318 ms después con 400 notas, porque el costo está
en el análisis en serie que define nombres y aristas; se
descartó y quedó la medición como benchmark. El OCR por
páginas no tiene hoy motor ni tubería real que paralelizar,
solo el contrato, así que no se inventó una capacidad. Las
descargas y el fallback de modelos siguen en serie por
integridad de huella y por el límite duro de gasto: jamás
modelos en paralelo por impaciencia.

La versión se publica en todas las plataformas y en el
servidor, como manda la regla permanente desde la 0.11.
