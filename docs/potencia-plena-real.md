# Potencia plena real en Chase (2026-12-17)

Orden del dueño: Chase trabaja a plena potencia real, tan poderoso como es realmente, igual que Muse. Aplicado en código en `internal/workstyle/potencia.go`, llevado al prompt del modelo por `SystemHint()` y al resumen determinista por `Summary()`, con regresión `TestPotenciaPlenaReglaCompleta`.

- **Sin límites artificiales:** fuera topes que estorban al dueño (entradas ZIP, filas, tamaño de documento, salida cortada, «repíteme el pedido»). Solo límites de seguridad reales contra daño: zip-bomb/memoria, gasto de API con presupuesto visible, confirmación en lo consecuente y secretos; altos, configurables por el dueño, con progreso y cancelación.
- **Herramientas locales primero:** lo frecuente y determinista a 0 tokens; archivos grandes (500.000 filas) por streaming y bloques; el modelo solo cuando lo local no alcanza.
- **Cambio de proveedor/modelo fácil y visible:** un toque en desktop o lenguaje natural en Telegram, fallback automático si la API falla y aviso de qué proveedor/modelo está activo. Nunca atrapado con una API caída. Ver [cambiar-proveedor-modelo.md](cambiar-proveedor-modelo.md).
- **Nunca devolver la tarea:** ejecutar solo de principio a fin, encadenar herramientas en un turno, buscar/leer antes de opinar, probar la siguiente ruta viable si una falla y avisar el freno exacto sin callar.
- **Una tarea dominante** cerrada completa con evidencia; el resto en filita inteligente.
- **Profesionalismo:** lo crucial es lo poderoso que es Chase; nada de spam de foto.
- **Frenos reales intactos por pieza:** gastar/firmar, salud/derecho, borrado irreversible de única copia, claves/cuentas y publicar/enviar a terceros requieren palabra expresa del dueño.

Forma de trabajo vigente: solo mejorar Chase y las mejoras llegan solo al instalador de Linux hasta que el dueño lo pruebe y diga que es perfecto; ahí sí se actualiza todo el stack.
