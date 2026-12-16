# Cola inteligente

[Español](cola-inteligente.md) · [English](cola-inteligente.en.md)

Organizar primero, ejecutar después. La fila de Chase no es solo
«de lo más pequeño a lo más grande»: hay tareas grandes que, si no
se resuelven, impiden hacer otras más pequeñas. Como en la finca:
antes de despachar el café hay que tener el beneficiadero listo;
pero si una labor pequeña no espera a nadie, se hace de una y se
gana el avance.

## La regla, en orden

Entre las tareas listas para ejecutar (dependencias completadas):

1. **Urgente primero.**
2. **Pausada lista se reanuda** antes de abrir trabajo nuevo.
3. **Quien desbloquea 2 o más tareas va antes**, aunque sea grande.
4. **Lo fácil primero:** tamaño S, luego M, luego L.
5. Quien desbloquea más, primero.
6. FIFO en empate (la que llegó primero).

Si una grande solo desbloquea una tarea, la fácil suelta va primero:
no se frena un avance seguro por una cadena de un solo eslabón.

## Lo que nunca pasa

- Una tarea **nunca se reclama** si sus dependencias no están
  completadas de verdad.
- Lo **bloqueado no frena lo demás**: queda declarado con su motivo
  («espera a M-…», «M-… está bloqueada», «no existe en la cola») y
  el resto del plan sigue.
- Las **dependencias circulares se rechazan** al registrar o
  ajustar, con el ciclo nombrado.
- El plan siempre dice **el porqué** de cada puesto, en español
  claro. Nada de orden misterioso.

## Cómo hablarle

- «plan de la cola», «cola inteligente» u «organiza la cola»:
  orden completo con el porqué de cada puesto y lo que espera.
- «siguiente misión» o «qué sigue»: la mejor tarea que puede correr
  ya, con su motivo.
- Todo local y determinista: **0 tokens**, sin modelo y sin red.

## Ejemplo

Terminar Chase (L) desbloquea videos, podcasts y artículos (S).
La cola inteligente pone primero terminar Chase, aunque sea la
grande, y después las tres pequeñas en orden de llegada. Una tarea
fácil suelta que no espera a nadie va entre la grande y sus hijas
solo si no retrasa el desbloqueo; si la grande solo desbloqueara
una, la fácil iría primero.
