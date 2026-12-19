# Chase 0.16 — Lectura web legítima auditada

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Lucas aprobó el 2026-12-19 la auditoría de lectura web legítima
tras descartar un tuit que promovía un navegador de evasión
antibot: Chase no se disfraza, no rota identidad ni huella y no
evade verificaciones. En cambio lee la web de forma coherente,
cortés y por rutas oficiales, y cuando un sitio dice que no, lo
dice en claro y ofrece abrir el enlace al usuario.

## Auditoría medida, mismos sitios antes y después

Diez páginas públicas reales que Lucas usa o Chase lee de
verdad, dos rondas, desde la misma máquina: GitHub de Chase, su
página lucasmateo.cloud, Wikipedia en español, A Tour of Go,
Zenodo, Federación Nacional de Cafeteros, un enlace de X, ICA,
Agronet y OpenAlex.

- Antes: 4 de 10 leídas en cada ronda, unos 57 segundos por
  ronda. Fallaban por cortes transitorios de red (EOF, TLS) sin
  reintento, y la segunda ronda volvía a golpear cada sitio.
- Después: 7 de 10 en la primera ronda y 8 de 10 en la segunda,
  25 segundos la segunda ronda, con las páginas ya leídas
  servidas de caché en 0 ms sin golpear el sitio otra vez.
- Honestidad de la medición: la red de la máquina de medición es
  inestable y parte de la mejora viene de reintentar una vez el
  corte transitorio; Agronet no respondió desde esa red y
  OpenAlex bloqueó con HTTP 403, declarado sin forzar.

## Qué cambió

- Presentación coherente: un solo User-Agent con la versión real
  de Chase y un solo Accept-Language es-CO en todas las
  peticiones permitidas. Antes convivían Chase/0.5 y Chase/0.6.
- Caché acotada con vencimiento de 10 minutos y tope de 64
  páginas: la misma página no se golpea dos veces en pocos
  minutos, ahorrando red, tiempo y síntesis repetida.
- Cortesía por dominio también en lecturas sueltas: máximo una
  petición en vuelo por host y pausa mínima de 350 ms entre
  inicios contra el mismo sitio.
- Retroceso con espera ante límites: 429/503 se reintentan una
  sola vez honrando Retry-After con tope de 3 segundos; un corte
  transitorio de red se reintenta una vez. Un 403 no se insiste.
- Rutas oficiales cuando la página bloquea: API pública de
  Wikipedia, GitHub, Zenodo o Crossref según el enlace,
  declarando que se leyó por la API oficial.
- Error honesto si no hay ruta legítima: se declara el bloqueo
  y se ofrece abrir el enlace. Jamás disfraz, jamás evasión.

Pruebas nuevas de caché, retroceso, error honesto, ruta oficial
y presentación coherente, con detector de carreras en verde.
