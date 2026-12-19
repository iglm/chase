# Cosecha Coolify: despliegue propio sin panel en el celular

Autor: Lucas Mateo Tabares Franco · Licencia MIT

[Español](cosecha-coolify.md) · [English](cosecha-coolify.en.md)

La estrella y el fork de Coolify ya están hechos en `iglm/coolify`.
Pasar el clon completo a Go quedó descartado por tamaño, función y
filosofía: Chase no mete un panel de servidor dentro del agente del
celular. Lo cosechado es el método, en Go nativo
(`internal/deploy`):

- Despliegue en un solo comando en el servidor propio del dueño, con
  prueba de salud y vuelta atrás automática si falla: respaldo previo,
  instalar, reiniciar, probar salud, confirmar; si la salud falla,
  restaura la versión anterior y vuelve a probar salud.
- Catálogo pequeño y curado de los servicios que Lucas realmente usa
  (chase-telegram, chase-scheduler, GemBridge, MiroFish, Duohai sync y
  el sitio de prueba). Cada servicio declara su prueba de salud y sus
  carpetas de copia, o no entra. Nada de prometer cientos de servicios
  no probados.
- HTTPS automático con dominio propio: se genera el bloque del frente
  TLS y el servicio queda en localhost; solo la puerta HTTPS es
  pública, nunca un panel sin protección.
- Secretos guardados en archivo 0600 sin mostrar valores jamás: se
  pueden listar los nombres, no existe forma de mostrar los valores.
- Copias programadas con prueba de restauración: manifiesto SHA-256
  por archivo y restauración verificada contra el manifiesto. Una
  copia nunca restaurada es una esperanza, no una copia.
- Alertas claras al celular sin spam: la misma alerta dentro de la
  ventana tranquila se envía una vez y luego se cuenta en silencio.
- Registro de auditoría de despliegues en JSONL: hora, servicio,
  resultado, vuelta atrás, pasos y duración.
- Vista previa antes de publicar: pasos exactos, prueba de salud,
  vuelta atrás y bloque HTTPS, sin ejecutar nada.

Primer paso medible, con sitio de prueba y nunca producción primero
(`internal/deploy/deploy_test.go`, verde en CI): despliegue sano del
sitio de prueba, luego roto a propósito con salud en 500; la vuelta
atrás ocurrió, la salud tras la vuelta atrás se probó bien, llegó
exactamente 1 alerta y la repetición quedó silenciada; la auditoría
registró los 2 despliegues; la copia se restauró y coincidió con el
manifiesto. El HTTPS real con certificado del dominio de prueba queda
para cuando Lucas autorice tocar DNS y servidor de prueba; no se
promete como hecho sin esa prueba.
