# Chase sin comandos: intención natural y texto largo

[Español](natural-y-texto-largo.md) · [English](natural-y-texto-largo.en.md)

Nadie tiene que aprender prefijos. Chase infiere la ruta de las
palabras corrientes, con clasificadores deterministas que cuestan
0 tokens. Los prefijos viejos (`web:`, `lee:`, `programa:`…) siguen
funcionando como atajo opcional, nunca como requisito.

## Intención natural

| Dices natural | Chase ejecuta |
|---|---|
| «busca quién es Lucas Mateo Tabares Franco» | Búsqueda web + síntesis citando fuentes |
| «busca precio del café pergamino» | Búsqueda web, resultados citados, 0 tokens de modelo |
| «¿quién es Lucas Mateo Tabares Franco?» | Web (nombre propio), no memoria |
| «investiga sobre la roya del café» | Busca, lee las mejores fuentes y sintetiza |
| Pegar un enlace, solo o en una frase | Lo lee con lectura-web-universal (X/Facebook sin cuenta) |
| «mira este enlace https://…» / «¿qué dice https://…?» | Lee ese enlace |
| «busca en X café» / «mira mi Facebook» | APIs oficiales, solo lectura |
| «recuérdame mañana a las 7 buscar el precio del café» | Cron seguro de una vez |
| «cada día a las 7 dime el precio del café» | Cron diario |
| «avísame cada 2 horas el estado» | Cron por intervalo (mínimo 5 minutos) |
| «qué tienes programado» / «cancela el CRON-XXXXXX» | Lista / cancela trabajos |
| «encárgale a Gemini que audite el libro» | Tarea grande en el espacio conjunto, con lease |
| «cómo van los encargos» | Estado de las tareas grandes |
| «busca en tu memoria presupuesto» / «busca: presupuesto» | Solo memoria cerebro |

Reglas que evitan secuestros: una pregunta corriente sin verbo de
acción ni señal de información actual sigue yendo a memoria/modelo
como antes; «mañana a las 7 salgo para la finca» es conversación,
no un cron (hace falta verbo de recordatorio o frase diaria). Si no
hay proveedor de búsqueda web, Chase lo dice y responde desde la
memoria en vez de dejarte en un callejón sin salida. Los permisos
`allow/ask/deny` clasifican igual la frase natural que el prefijo:
no se pueden saltar hablando bonito.

## Texto largo: el tope es por llamada, no para ti

Los 2000 tokens son el tope de entrada **por llamada al modelo**,
no un límite para lo que pegues. Un texto largo se parte en trozos
por párrafos y frases que sí caben (~4200 caracteres por trozo),
cada trozo se resume con una llamada bajo presupuesto (map) y las
notas se sintetizan en una respuesta final (reduce). Cada llamada
se verifica contra el presupuesto diario y queda en el ledger; la
respuesta declara caracteres, trozos y tokens gastados.

Sin modelo, con más de 10 trozos o sin presupuesto diario
suficiente, Chase hace un **resumen extractivo determinista** de
todos los trozos a 0 tokens y lo declara. Nada se recorta en
silencio. Puedes empezar con «resume esto:», «explícame esto:» o
pegar el texto tal cual.

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Corrección 2026-12-15: tema primero, verbo al final

«lucas Mateo Tabares búscalo en laweb» ahora se reconoce como búsqueda web con síntesis citada, igual que «búscalo en la web: <tema>». Antes caía al modelo sin buscar, y el modelo afirmaba sin fuentes que no había figura pública. Además: los resultados con URL malformada (sin host) se descartan, si las fuentes traen el nombre exacto la síntesis nunca niega la presencia pública, y si el modelo devuelve vacío se entregan las fuentes citadas en vez de un blanco.

## Auditoría adversarial 2026-12-15 (M-154)

Anticipando errores tipo «tema primero, verbo al final», se cerraron: nombres en minúscula y «dime quién es…», «en internet busca…», «por favor busca…», typos («buskalo», «enlaweb»), precios con «hoy» al final y «cuánto vale…». Negaciones («no busques…») no buscan. Un enlace pegado se lee aunque la frase sea larga. Secuestros diarios cerrados: «clima laboral», «qué sabes de café», «qué tareas hace…», «lista de precios», gracias/ayuda/hora dentro de preguntas largas, y «crea tarea mañana a las 7…» va a recordatorio. Cancelar un recordatorio sin ID pregunta cuál, sin fingir cancelación. La síntesis web pasa una puerta determinista: citas inventadas y negación de presencia contra fuentes con el nombre exacto se bloquean y se entregan las fuentes; sin citas se añaden las fuentes. El modelo general nunca afirma haber buscado/leído/programado sin resultado de herramienta, y una respuesta vacía se declara, no se entrega en blanco.
Segunda pasada de la auditoría: saludo/vocativo inicial ya no rompe intenciones («hola, busca…», «Chase, anota…»); prefijos explícitos ganan sobre heurísticas; programar gana sobre clima/dólar/noticias del payload; afirmaciones («cada día a las 7 me levanto») ya no crean cron; «borra el CRON-…» cancela; «verifica el clima» ya no es encargo; listas exigen lista/mercado; «guarda el tractor» no es nota; preguntas explicativas («qué es la TRM», «por qué cambia el clima») van al modelo; «¿puedes buscar el precio?» busca en vez de responder el enlatado de capacidad.
