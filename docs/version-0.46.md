# Chase 0.46 — Verificador independiente

[Español](version-0.46.md) · [English](version-0.46.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

El diseño y el prototipo Go que Lucas trajo el 2026-12-22 quedaron
integrados en Chase como `internal/verificador`, contrastados contra
el árbol vivo: el verificador de cifras y citas que ya existía
(`internal/verifier`) y el registro durable de efectos inciertos de
la 0.44 no se rehacen; lo nuevo es el verificador independiente con
contrato de caso y puerta antes de decir «listo».

Chase produce, otro proceso verifica como adversario y ninguna entrega sometida a la puerta sale como
terminada si no pasa criterios deterministas con
evidencia. Productor distinto del verificador o veredicto `fail`;
la capa determinista local a 0 tokens manda y un modelo adversarial
puede bloquear o pedir revisión humana, nunca aprobar solo;
afirmación sin evidencia y efecto externo sin recibo bloquean;
un secreto en el texto bloquea sin mostrar el valor. Veredictos
`pass`, `fail` y `needs_human`, con máximo dos rondas automáticas
de corrección y la tercera en manos de la persona.

Activación: `chase verificar ejemplo` imprime la plantilla del
caso, `chase verificar <caso.json>` verifica y guarda el reporte
con hash junto al caso (salida 0 `pass`, 1 `fail`, 3
`needs_human`), `/verificar [caso.json]` en cualquier canal y
`herramienta_verificador` para el modelo. Detalle completo en
[verificador-independiente.md](verificador-independiente.md).

Honesto: el conteo de páginas PDF es aproximado por marcadores, la
capa adversarial con modelo es una interfaz apagada por defecto (no
cableada a un proveedor) y ChaseOS sigue en 0.39.
