# Chase 0.48 — Aprendizaje autónomo programado

[Español](version-0.48.md) · [English](version-0.48.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Pedido de Lucas (2026-12-22): un sistema de aprendizaje autónomo a
largo plazo dentro de Chase. Detalle completo en
[aprendizaje-autonomo.md](aprendizaje-autonomo.md).

## Qué entró

- Paquete `internal/aprendizaje`: configuración persistida (ocho
  temas de Muse, zona del dueño con defecto America/Bogota,
  búsquedas 08:00 y 20:00, informe 22:00, cotas), base de
  conocimientos por categorías con dedup por URL canónica, aviso
  de actualización y estado dominado, consultas en español, inglés,
  chino y japonés, filtrado de duplicados, publicidad y ruido,
  lectura en destino del original y de hasta dos enlaces externos,
  skills propuestas en cuarentena sin instalar nada e informe
  diario con enlaces reales y lo no verificado aparte.
- Ventana de 12 horas aplicada: API oficial de X con `start_time`
  si existe `CHASE_X_BEARER_TOKEN`; en web, fecha anterior se
  descarta y sin fecha queda no-verificado, nunca novedad.
- Acción programada cerrada `aprendizaje` (`ciclo`|`informe`) sobre
  el programador persistente existente, idempotente al activar y
  retirada al pausar; un no-dueño no puede programar ciclos ni
  cambiar temas, y pausado lo programado no busca.
- Superficies: `/aprendizaje` en el registro central (29 comandos,
  solo dueño), frases cerradas del dueño, CLI `chase aprendizaje`
  y herramienta del modelo de solo lectura (estado e informe; el
  ciclo lo dispara el dueño o el programador).

## Activación

- «activa el aprendizaje autonomo» programa 08:00, 20:00 y 22:00.
- «ejecuta ciclo de aprendizaje» corre un ciclo ahora.
- «informe de aprendizaje» entrega el informe del día.
- «aprendizaje temas: tema uno; tema dos» cambia los temas.
- «pausa aprendizaje» detiene lo programado.
- En terminal: `chase aprendizaje [estado|ciclo|informe|activar|pausar|temas]`.

## Límites honestos

Sin API de X el X directo puede no verse y parte de los hallazgos
son espejos web (GitHub, documentación, blogs); la ventana de 12
horas en web depende de la fecha que traiga la fuente. Los
comentarios de una publicación solo constan si la página leída los
trae. Ninguna herramienta se instala sin confirmación del dueño y
ninguna skill propuesta se activa sola. Sin probar aún en el Reno7
real. ChaseOS sigue en 0.39.
