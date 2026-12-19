# Chase 0.24 — Bucle Hermes sin destruir Chase

Lucas descartó destruir Chase y aprobó mejorarlo con lo que le falta, cosechando de Hermes solo el comportamiento: bucle modelo primero, memoria de sesiones buscable, skills reutilizables, cron en lenguaje natural, subagentes aislados y salida compacta.

Lo nuevo en código: `buscar_sesiones` busca en sesiones persistidas y devuelve evidencia con sesión, turno y fecha para que el modelo sintetice; `guardar_skill` crea o refina `skills/<slug>/SKILL.md` conservando el cuerpo anterior; la observación de herramientas baja de 16.000 a 6.000 runas. Lo que ya vivía y queda probado en batería: modelo primero sin recitar el hilo, cron natural y subagentes sin anidar.

No probado en hardware real de Lucas en esta nota: Oppo Reno 7a y PC Windows quedan para su prueba instalando encima.
