# Chase 0.51 — Reparación: el modelo escogido manda en todos los canales

[Español](version-0.51.md) · [English](version-0.51.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Lucas reportó en vivo (2026-12-22 12:59): escribió
«gpt-6.3-astra» en Telegram, Chase respondió «Listo: modelo
diario = gpt-6.3-astra (7API), guardado en chase.env y activo
desde ya, sin reiniciar» y /model lo marcaba diario y fuerte,
pero la respuesta siguiente cerró con «Tu API/modelo principal
falló (glm-5.3-flash: … context deadline exceeded) y respondí
automáticamente con el respaldo deepseek-v4-flash-0731». Se
anunciaba un modelo y el motor llamaba otro.

## Raíz, probada en el servidor

Cada canal (Telegram, API, WhatsApp, scheduler) es un proceso
con su propio cliente de modelo en memoria. La elección se
guardaba en `./chase.env`, relativo al directorio de trabajo de
cada servicio: `/opt/chase/chase.env` en Telegram y `/chase.env`
en la API, dos archivos distintos. Y el arranque carga el
entorno de systemd (`/etc/chase/chase.env`, con
`CHASE_MODEL_CHEAP=glm-5.3-flash`), sobre el que el archivo
nunca manda porque la carga no pisa una variable ya puesta. La
elección de las 12:32 quedó en el archivo de Telegram, el
despliegue 0.50 reinició los servicios a las 12:42 y el motor
volvió al modelo del entorno, mientras el archivo seguía
diciendo gpt-6.3-astra. Reproducción en vivo antes de reparar:
por la API, /model actual mostraba glm-5.3-flash con el archivo
en gpt-6.3-astra; elegir por número pelado funcionaba en ese
proceso y al reiniciar el servicio volvía glm-5.3-flash.

## Qué cambió

- **Estado compartido de la elección**: diario, fuerte y
  auxiliares por clase viven en `modelo-actual.json`
  (`CHASE_MODEL_STATE` si el dueño lo fija; si no, junto al
  ledger), escrito atómico con candado entre procesos y fusión
  por campo, para que cambiar el diario en un canal no borre el
  fuerte puesto en otro.
- **Recarga automática declarada**: cada canal lee ese estado
  antes de cada turno y al arrancar. El cambio hecho en un
  canal manda en la llamada siguiente de todos, sin reiniciar,
  y sobrevive al reinicio porque la elección del dueño manda
  sobre el entorno de arranque. Una elección guardada para otra
  base se ignora y se declara, nunca se aplica a ciegas sobre
  otra API; cambiar de proveedor actualiza la elección a los
  modelos del proveedor nuevo.
- **Efectivo, no solo guardado**: /model y /status muestran el
  modelo que el motor va a llamar y su fuente (elección
  guardada con ruta y fecha, o configuración de arranque).
- **Aviso de respaldo honesto**: nombra el principal real
  escogido, también cuando estaba en enfriamiento y respondió
  un respaldo sin que el principal fallara en ese turno; nunca
  se responde con otro modelo en silencio.
- **Regresión del caso exacto**: elección por nombre exacto en
  un canal, verificación de qué modelo recibe la llamada
  siguiente en otro canal y tras reiniciar, con /model y
  /status mostrando el efectivo y su fuente.

Los nombres de modelo y precios que lista la API configurada
son etiquetas del revendedor tal como las publica su catálogo;
Chase no afirma la identidad real detrás de cada etiqueta.

## Límites honestos

- WhatsApp del servidor sigue con `allowlist=0 numeros`: estado
  conocido que falla cerrado, no parte de esta reparación.
- ChaseOS quedó en 0.49; esta corrección entra en su siguiente
  pasada.
- Sin probar aún en el Reno7 real: Lucas instala la 0.51 encima
  y prueba; en Termux, `/update` una vez.
