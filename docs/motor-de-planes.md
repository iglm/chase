# Motor de planes: planificar y ejecutar sin quemar tokens

[English](motor-de-planes.en.md)

Chase planifica en estructura breve, no en prosa larga: todo lo
estructural ocurre en Go determinista a **0 tokens** y el modelo solo
entra en los pasos que declaran ruta `modelo` (redacción o criterio).

## Esquema fijo de 5 campos (`internal/plan`)

1. **Objetivo verificable**: qué significa «terminado», en una frase.
2. **Pasos atómicos**: cada paso con acción, salida esperada,
   dependencias y estado (`pendiente`, `en_curso`, `hecho`,
   `bloqueado`).
3. **Ruta local vs. modelo**: `local` (herramienta Go, 0 tokens),
   `modelo` (justifica llamada dentro del presupuesto) o `pregunta`
   (falta un dato del dueño; nada se inventa).
4. **Criterio de parada / fallo cerrado**: dato faltante, paso que
   falla 3 veces (anti-bucle) o presupuesto cercano al techo ⇒ parar
   y pedir solo la decisión que falta.
5. **Verificación**: cómo se comprueba el cierre; un paso no se marca
   hecho sin **evidencia** concreta (conteo, valor, ruta, hash, cita).

Tamaño S/M/L según pasos y presupuesto; presupuesto previo con techo
duro de 2000 tokens y 0 cuando una herramienta local basta.

## Ejecución disciplinada

- Estado persistente por paso en `planes.json` (atómico, 0600,
  `schema_version`, bloqueo entre procesos): sobrevive entre chats.
- **Ejecución en lote**: los pasos locales elegibles seguidos corren
  en una sola pasada sin narrar intermedios; para en el primer paso
  de modelo, pregunta o bloqueo.
- **Dependencias**: un paso no corre si su dependencia no está hecha.
- **Anti-bucle**: 3 intentos fallidos bloquean el paso pidiendo el
  dato, en vez de reintentar ciegamente.
- **Done-check**: el plan solo cierra con todos los pasos hechos y
  con evidencia; si falta algo, lo lista.
- **Resumen para retomar**: avance, siguiente paso exacto y bloqueos
  en texto compacto a 0 tokens, sin re-leer el historial.

## Uso en lenguaje natural

- `crea plan: <objetivo>` o `/plan <objetivo>` — arma y guarda el plan.
- `estado del plan` — resumen compacto para retomar.
- `agrega paso al plan: convierte 2 cargas a kilos` — paso local.
- `ejecuta el plan` — lote determinista a 0 tokens.
- `paso del plan 2 hecho: <evidencia>` — marca con evidencia.
- `verifica el plan` — done-check de cierre.
- `planifica: <pedido>` sigue siendo la vista previa sin guardar
  (`internal/planner`); `/goal` sigue siendo la meta única de largo
  plazo. El motor de planes es la ejecución paso a paso.

## Arquitectura completa (v0.14.0)

Estados de plan borrador/activo/pausado/bloqueado/completado/cancelado
y de paso pendiente/listo/en_curso/hecho/bloqueado/omitido/obsoleto;
DAG sin ciclos, plantillas de datos/documento/finanzas/repo,
placeholders `{{paso-N.output}}` y `{{var.x}}`, verificación por
reglas, caché por hash, rachas de hasta 12 pasos, puerta de
presupuesto para pasos modelo, secretos enmascarados antes de
persistir y auditoría de cierre. Frases: `planifica y ejecuta:`,
`sigue el plan`, `pausa/cancela/reanuda el plan`, `salta paso N`,
`el dato es clave=valor`, `plan doctor`. Diseño completo:
[arquitectura-planificador-ejecutor-go.md](arquitectura-planificador-ejecutor-go.md).
