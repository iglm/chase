# Chase 0.26 — Excel real, /api selector y conversación que no se traba

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Nace de la conversación real de Lucas en Telegram (2026-12-19):
Chase mejoró muchísimo con la 0.25, pero rechazó generar un Excel
de un tema adulto legal que ya había respondido en texto, cayó a
modo degradado con error 400 y plazo vencido pidiendo un Excel de
fertilizantes, mandó latidos de subagente en un pedido simple,
repreguntó ante un «no» seco y falló una nota de voz sin reintentar.

## Poder Excel real

- Herramienta `crear_excel` invocable por el modelo: genera un
  `.xlsx` verdadero (hojas, encabezados, anchos, autofiltro, fila
  congelada, fórmulas vivas, números colombianos como número) con
  escritor Go puro de biblioteca estándar (`internal/xlsxwrite`),
  sin dependencias nuevas.
- El archivo va **adjunto en la respuesta**: Telegram lo entrega
  como documento (`sendDocument`); en terminal queda la ruta.
  Nada de CSV disfrazado en el texto.
- Prueba con la conversación real: precios de urea, DAP y KCl
  nacional formato simple, hoja Precios con promedios `=AVERAGE`
  y hoja Notas, releído con el lector propio de Chase.
- En modo Plan, `crear_excel` queda denegada como toda escritura.

## Sin censura propia también en formato

- El detector de rechazo reconoce «No voy a generar ese Excel» y
  equivalentes; un seguimiento de formato («genera un Excel con la
  tabla de precios por ciudad») hereda el tema adulto legal del
  hilo y activa el respaldo sin censura en vez de entregar la
  negativa como respuesta final.
- Regla en el prompt: el formato no cambia la legalidad; si un
  dato legal va en texto, también va en Excel. La frontera sigue
  siendo menores, no consentido e ilegal.

## Fallback que sí alcanza a responder

- Error 400 de un modelo: cae al siguiente endpoint hasta tres,
  sin circuit breaker y sin quemar el catálogo descubierto; dos
  400 idénticos detienen la cadena (es la petición, no el modelo).
- Presupuesto por intento dentro del plazo del turno: un endpoint
  lento ya no se come los 90 segundos dejando al respaldo sin
  tiempo.
- Latidos visibles solo en misión larga real (investigar, auditar,
  informe extenso, trabajo encolado); un pedido simple no recibe
  mensajes de subagente. `CHASE_FILITA_HEARTBEAT_SECONDS=0` los apaga.
- «No» seco cierra el tema sin repreguntar; «no, mejor el otro»
  sigue al modelo.
- Nota de voz rechazada o con fallo transitorio: reintento
  automático una vez con nombre/tipo normalizados antes de
  devolver el trabajo al usuario.

## /api: selector de proveedor guiado

- `/api` exacto y «cambia de proveedor» abren la lista numerada:
  1) modelo local recomendado por Chase según la RAM del equipo,
  2) modelos auxiliares locales, luego todos los proveedores con
  su estado real (activo, listo con clave, falta clave, local).
- Responder el número cambia en vivo sin reiniciar si ya tiene
  clave; si falta, guía segura: la clave se pone con `chase setup`
  en el equipo, **nunca pegada en el chat**, con el modelo por
  defecto declarado.
- La antigua entrega de token para conectar plataformas se movió
  a `/conectar` (y `/cli` sigue igual), para que `/api` sea el
  selector que el dueño espera.

## Auxiliares locales fortalecidos

- Al instalar el modelo local desde el chat, texto auxiliar,
  decisiones y memoria por significado quedan configurados en el
  mismo motor y persistidos, igual que en setup; visión y video
  no se fingen en local (el modelo probado es solo texto).
- La lista de auxiliares locales declara la recomendación según
  la RAM real del equipo y cuándo no proponer local.

## Verificación

Batería de la conversación real en pruebas
(`conversacion_real_026_test.go`), `go vet ./...` y
`go test ./...` en verde antes de publicar; instaladores para
todas las plataformas desde la etiqueta `v0.26` y redespliegue
del servidor con el binario oficial verificado. Prueba en el
Oppo y en Windows de Lucas: pendiente de su mano, declarada.
