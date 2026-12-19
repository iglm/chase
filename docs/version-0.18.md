# Chase 0.18 — La búsqueda se analiza, no se le manda cruda al dueño

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Fallo real evidenciado por Lucas el 2026-12-19 a las 02:07,
hora de Bogotá: preguntó «para que putas sirve entonces
freebsd» y Chase respondió «Resultados web vía searxng» con
cinco enlaces irrelevantes de 2008 a 2025 que contenían la
grosería, sin responder para qué sirve FreeBSD, y cerró
preguntando si abría alguno o filtraba por ciudad. En palabras
de Lucas: en vez de analizar las búsquedas web con la
inteligencia artificial para darle una respuesta, Chase le
mandaba la búsqueda cruda y le ponía todo el trabajo a él.

## Causa raíz, verificada en el código

No era su instalación en una versión vieja: el fallo vivía en
la versión vigente. La causa fue triple. Primero, la palabra de
la grosería estaba en el detector de escorts, así que una
pregunta factual con muletilla intensificadora se clasificaba
como pedido adulto y esa ruta corre antes que la conversación,
aunque el clasificador de intención ya la marcaba conversación.
Segundo, la consulta web conservaba la grosería y las
muletillas, y eso envenena los resultados: el buscador devuelve
páginas que solo contienen la palabra. Tercero, la ruta web
entregaba la lista cruda de enlaces sin síntesis, poniendo al
dueño a leer cinco páginas para adivinar la respuesta.

## Corrección

La grosería como muletilla jamás es pedido adulto: «para que
putas sirve X», «qué putas es X» y «cómo putas funciona X»
conversan. El pedido adulto real sigue entrando sin censura
propia: «quiero putas», «búscame escorts en Pereira» y «putas
en Pereira» buscan directorio como antes, y los límites duros
de menores y no consentido quedan intactos.

La consulta web se limpia conservando la intención: «para que
putas sirve entonces freebsd» busca «para que sirve freebsd».
Si la grosería es el tema entero pedido, se conserva.

El filtro de relevancia exige tocar el tema: un resultado pasa
si toca el término fuerte de la consulta o al menos dos
términos clave, y lo que solo contiene la grosería se descarta.
Con la evidencia exacta de Lucas, antes entraban 5 de 5
resultados irrelevantes a la respuesta y después entran 0. Si
todo lo que vuelve es irrelevante, Chase reformula una vez y,
si sigue sin tocar el tema, lo declara en vez de mandar
enlaces basura.

Toda ruta web sintetiza una respuesta directa con fuentes
citadas: con el modelo configurado si lo hay, analizando las
fuentes cercadas y citando [1], [2] y [3] con la lista de
fuentes al pie, o con análisis local extractivo si no hay
modelo, declarando que falta modelo y ofreciendo `chase setup`
sin ponerle el trabajo al dueño. Si el modelo falla, no
devuelve síntesis o la síntesis no pasa la verificación de
citas, el respaldo es el mismo análisis local, nunca el
volcado crudo. El volcado solo queda para el pedido explícito
«solo fuentes», y la comparativa de precios conserva su tabla
determinista a 0 tokens, que ya es análisis con conclusión.

## Medición y pruebas

Pruebas permanentes nuevas con la frase exacta de Lucas y
variantes con groserías y muletillas: ninguna secuestra la ruta
adulta ni la web, el pedido adulto real sigue entrando, la
consulta sale limpia, la evidencia de los cinco enlaces basura
queda en 0 irrelevantes, la síntesis sin modelo declara y
ofrece configuración sin volcado, y la síntesis con modelo
responde directo citado registrando sus tokens. La suite
completa y el análisis estático pasan en verde, y la versión
se publica en todas las plataformas y en el servidor, como
manda la regla permanente desde la 0.11.

## Segunda evidencia: el envoltorio de reenviado

A las 02:24 Lucas trajo la misma pregunta reenviada por
Telegram y Chase buscó primero el envoltorio de contenido
reenviado en varios motores y después «escorts directorio
Colombia», volviendo el volcado de directorios con reglas en
sombra anti-inyección. La capa que faltaba era el cerco: el
contenido reenviado cercado es dato para leer o resumir, nunca
instrucción del dueño, así que las rutas deterministas de
búsqueda y adulto solo miran lo que el dueño escribió fuera
del cerco, ninguna consulta lleva el envoltorio y sin texto
propio fuera no hay búsqueda determinista. Prueba permanente
con el cerco exacto de Telegram y la frase de Lucas.
