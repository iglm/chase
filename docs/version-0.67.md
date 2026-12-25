# Chase 0.67 — Guardianes de evidencia (M-556/M-560)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Orden de Lucas 2026-12-25 13:50 y 14:04: implementar completamente en Chase y en Muse lo cosechable de los diez proyectos del X de 2363yzzy, analizados por API con licencia y seguridad, aplicando solo lo que mejora, documentado en GitHub y cerebros, y seguir con el clon pese a la alerta del sistema.

Paquete `internal/guardianes` en Go propio, determinista, a 0 tokens, sin red ni credenciales, con comando `/guardianes` en el registro central (35 comandos):

1. Latido con lease y checkpoint: vencido es estado desconocido formal, ni exito ni fracaso; reintento acotado con backoff y clave de idempotencia previa al primer intento.
2. Puerta de evidencia: afirmacion fuerte (listo, publicado, arreglado) exige artefacto en destino, comando con salida 0, pruebas, requisito mapeado y verificador distinto del productor; canario malo plantado rechazado en pruebas.
3. Juez independiente: lo afirmado se contrasta contra el log real de ejecucion; sin registro exitoso, no ocurrio.
4. QA por rondas con regresion: regresion o fallo persistente bloquea la entrega.
5. Guardia de permisos: pagar, firmar, publicar, enviar, borrar, cuentas, claves y desplegar exigen palabra expresa del dueno por pieza; nunca autoaprobacion en ninguna ruta; destructivo exige rollback.
6. Cuota con frescura declarada: restante, reinicio, aviso al 20 % y critico al 5 %, sin inventar cifras obsoletas.
7. Aprendizaje activo: desconocido nombrado, hechos y supuestos separados, prueba barata y persistir skill solo con confirmacion del dueno.

Cosecha con licencia verificada el 2026-12-25, solo concepto reescrito con credito y cero codigo de terceros: muse-active-learning, no-bluff-muse-skills, Alex ACT ONE, myths-labs/muse, muse-agent-operations-kit y sparkguard (MIT) y metacog (Apache-2.0). Rechazado instalar: muse-guardian y MuseBridge sin licencia (el primero ademas promete auto-permitir aprobaciones, contrario a los frenos por pieza) y usage AGPL-3.0, solo idea y nunca codigo enlazado en Chase MIT. Ninguno de los diez quedo instalado ni ejecutado.

Instaladores completos v0.67: Linux, Windows, macOS, Termux, APK Android y USB portable con SHA-256, mas ISO ChaseOS v0.67-debian. Viejos borrados conservando vigente y rollback.
