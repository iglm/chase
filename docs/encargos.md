# Encargos grandes: Chase deja la tarea, Gemini la ejecuta

[Español](encargos.md) · [English](encargos.en.md)

Las tareas grandes no se hacen quemando tokens en el chat. Chase las
**deja como encargo** en el espacio conjunto de GemBridge, Gemini
las **reclama con lease**, las ejecuta ahí y entrega con evidencia;
Chase **verifica** mecánicamente. Productor ≠ verificador y la
palabra final es del dueño.

## Uso desde Chase (0 tokens)

```text
tarea grande: auditar el libro completo y entregar informe con evidencia
encargos
tarea ENC-20261215-020500-auditar-el-libro
verifica ENC-20261215-020500-auditar-el-libro
```

- `tarea grande:` / `encargo:` / `delega:` crea el encargo y
  responde su ID y estado.
- `encargos` lista estado y lease de cada uno.
- `tarea <ID>` muestra un encargo.
- `verifica <ID>` corre la verificación mecánica y escribe el
  veredicto.

Sin espacio configurado, Chase lo dice y sigue local: nunca finge
que delegó.

## Configuración

```bash
CHASE_SHARED_DIR=/srv/gembridge-fork-ws/encargos
```

El instalador guiado (`chase setup`, paso 4) lo pregunta. En
systemd, la carpeta va en `ReadWritePaths` (ya incluida en
`deploy/`). La carpeta es el espacio conjunto: Gemini ya escribe
ahí sus informes; los encargos viven en su subcarpeta.

## Protocolo de archivos (sin herramientas inventadas)

| Archivo | Quién lo escribe | Regla |
|---|---|---|
| `<ID>.md` | Chase | Encargo inmutable: tarea, cómo reclamar, qué entregar |
| `<ID>.lease.json` | Gemini/trabajador | Reclamo **atómico** (`O_EXCL` o enlace duro, sin sobrescribir): `worker`, `claimed_at`, `heartbeat_at`, `expires_at` (+30 min) |
| `<ID>.resultado.md` | Gemini/trabajador | Entrega: qué se hizo, **evidencia** verificable, qué falta, riesgos |
| `<ID>.verificacion.md` | Chase | Veredicto mecánico: `verificada` o `rechazada` con el problema exacto |

## Lease: nadie pisa a nadie

1. Reclamar es crear el lease sin sobrescribir. Si ya existe con
   vigencia, la tarea es de otro trabajador: no se toca.
2. El trabajador renueva `heartbeat_at`/`expires_at` cada
   10 minutos mientras ejecuta.
3. Lease vencido = tarea libre otra vez (`pendiente`), reasignable
   sin pelear con un proceso muerto.
4. Estados: `pendiente → reclamada → entregada → verificada |
   rechazada`.

## Verificación mecánica de Chase

`verifica <ID>` comprueba, sin modelo y sin editar la entrega:

- existe `<ID>.resultado.md` y es sustancial (≥200 bytes);
- trae sección de **evidencia** verificable (rutas, comandos,
  hashes, enlaces, conteos);
- consta el lease de quién la reclamó.

Si falta algo: `rechazada` con el problema exacto para corregir y
reentregar. Si pasa: `verificada`, con la nota de que la palabra
final es del dueño. Chase no se aprueba a sí mismo ni aprueba sin
evidencia.

## Por qué así

- El contexto de la tarea grande vive en archivos del espacio
  conjunto, no en el prompt de Chase: **0 tokens** de Chase.
- Gemini trabaja con sus herramientas y su contexto; Chase solo
  deja, lista y verifica.
- Todo queda auditable en disco: encargo, lease, resultado y
  veredicto, con fechas.

## Cableado en vivo por GemBridge (2026-12-15)

Gemini ya no necesita que nadie le pegue el encargo: conectado por
GemBridge usa `workflow_chase_encargos` del companion Go —
`list` → `claim` (lease atómico 30 min) → `heartbeat` → `deliver`
con evidencia — sobre esta misma carpeta. Chase verifica solo al
listar encargos (0 tokens). Sin servidor/GemBridge, Chase sigue
100 % local y los encargos esperan en la carpeta.

Contrato completo: [contrato-chase-gembridge.md](contrato-chase-gembridge.md).
