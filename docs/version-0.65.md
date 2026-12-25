# Chase 0.65 — Pre-mortem automatico (M-536)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Orden de Lucas 2026-12-25: integrar ya y activar automaticamente. Paquete internal/premortem en Go propio: valida plan, ordena 5 a 7 historias de fallo, exige senal temprana, prevencion, contingencia, dueno, supuesto oculto, prueba barata de maximo 7 dias y 2 a 4 criterios de parada. Comando /premortem <plan> en el registro central (33 comandos) y activacion automatica determinista a 0 tokens en el prompt solo ante misiones largas o irreversibles, sin quemar tokens en turnos cortos. Inspiracion: metodo Gary Klein y b1rdmania/premortem MIT, sin copiar texto; fork Go iglm/premortem y PR b1rdmania/premortem#3.

Hoy solo instalador Linux por orden de Lucas; resto de instaladores a las 19:00 America/Bogota. Limite honesto: la deteccion es por senales del pedido, no adivina intenciones; el modelo escribe las historias y el paquete valida la disciplina.
