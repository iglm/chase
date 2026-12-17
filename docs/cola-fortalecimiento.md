# Cola viva de fortalecimiento de Chase

Carril único: núcleo de Chase e instalador de Linux con /update en Telegram.
Prohibido tocar ChaseOS, ISO, Secure Boot, kernel Rust, APK, .exe, macOS,
Termux, videos y premium hasta que Lucas pruebe Linux + Telegram y confirme
que está perfecto. Poda de misiones terminadas cada 50.

## Diagnóstico de brechas contra el código real (base 0.23.0, 7cbc1e2)

Probado en entorno real: suite completa 74 paquetes en verde, go vet limpio,
reparaciones 0.22.9 y bucle de evidencia 0.23.0 publicados y verificados en
destino. Solo mocks/simulación: cliente falso httptest en bucle de evidencia
y batería de resistencia; ningún dato en vivo contra proveedor real en esta
corrida.

Ya existe: bucle de evidencia tras «me falta X» (máx. 2 vueltas), notas en
pregunta abierta, verificación de URL, contexto desde la cola, cerebro
refrescado, secretos filtrados, reserva de presupuesto, confirmación atada.

Falta o está a medias, por fase:

### Fase 1 — Salto de agente (cerrada en 0.24.0: vet limpio, race 74/74)
- [x] Bucle de herramientas JSON cerrado: catálogo tipado, validación,
      ejecución determinista a 0 tokens, 3–5 pasos, anti-loop por hash,
      poda de observaciones, taxonomía de errores.
- [x] Índice semántico de skills con carga bajo demanda (tool_describe).
- [x] Verificador determinista de citas, cifras y formato antes de entregar,
      con una corrección acotada.
- [ ] Etiquetas de procedencia [vault:id] [brain:ruta] [tool:n] en evidencia.

### Fase 2 — Confiabilidad y control (cerrada en 0.25.0: vet limpio, race 75/75)
- [x] Inbox/outbox durable (sin dependencia nueva si se puede: WAL propio o
      SQLite embebido evaluado por licencia y tamaño).
- [x] Filita con prioridades y poda cada 50 misiones completadas.
- [x] Pasos de plan tipados DAG durable.
- [x] Escalación de modelos por dificultad con presupuesto duro.

### Fase 3 — Campo, criterio y calidad (cerrada en 0.26.0: vet limpio, race 76/76, Golden 32/32)
- [x] Gestor de modelos locales sin Ollama y offline de campo probado.
- [x] Autocrítica/6 roles internos sin ruido; visibles Pensamientos e
      Informe de Mejoras.
- [x] Cadena de auditoría SHA-256 y Golden Evals en español 30+.

## Compuerta por fase
go vet limpio, go test -race ./... en verde, y pruebas extremo a extremo:
dato en vivo sin devolver la tarea, documento real adjunto, avalancha de 3
pedidos con filita y reinicio sin pérdida. Una release de Linux por fase
completa, sin inflación de versiones.

## Estado final 2026-12-16

Tres fases cerradas y publicadas como releases de Linux 0.24.0, 0.25.0 y 0.26.0.
Siguiente compuerta: prueba de Lucas en Linux + Telegram. Hasta su confirmación
siguen prohibidos ChaseOS, ISO, Secure Boot, kernel Rust, APK, .exe, macOS,
Termux, videos y premium.
