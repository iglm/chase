# Chase 0.54 — seguridad defensiva: plan aprobado con alcance y auditoría encadenada

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Patrones cosechados de Decepticon (BitterSecurity/Decepticon, licencia
Apache-2.0; fork `iglm/Decepticon` y estrella por orden de Lucas el
2026-12-23) e invertidos a defensa. No se cosechó ni se ejecuta ninguna
capacidad ofensiva: ni reconocimiento, ni explotación, ni movimiento
lateral, ni mando y control. De un agente de equipo rojo se tomaron solo
las ideas que protegen al dueño.

- **Plan aprobado con alcance** (su RoE/OPPLAN, invertido): ninguna
  acción sensible debería correr sin un plan aprobado por el operador
  con objetivo, carpetas permitidas, acciones permitidas, aprobador y
  vencimiento. `Plan.Validar` en `internal/seguridad` rechaza el plan
  sin aprobación, el plan vencido, la acción no aprobada y cualquier
  ruta fuera de la lista blanca.
- **Lista blanca de rutas** (su sandbox separado, invertido): las rutas
  se normalizan a absolutas, los escapes con `../` quedan bloqueados y
  los enlaces simbólicos se resuelven por el prefijo existente más
  largo, así un enlace dentro de la carpeta permitida no abre carpetas
  de fuera, ni siquiera para archivos que aún no existen.
- **Auditoría encadenada por hash** (su registro de hallazgos,
  reforzado): cada entrada de `AuditoriaCadena` lleva el hash SHA-256
  de la anterior; alterar una entrada rompe la cadena y
  `Verificar()` lo detecta. Sin secretos en el detalle.
- **Superficie de solo lectura, 0 tokens**: `chase seguridad plan
  <plan.json> <accion> [ruta]` dice si el plan aprobado permite esa
  acción en esa ruta sin ejecutarla, y `chase seguridad auditoria
  <auditoria.json>` verifica la cadena. Alias `security`.
- Lo que ya existía en `internal/seguridad` queda intacto: redacción
  de secretos antes de enviar texto a la nube (`Redactar`), capacidades
  permitidas por clase (`CapacidadOK`) y la auditoría simple.

Ejemplo de `plan.json`:

```json
{"objetivo":"organizar documentos","alcance_rutas":["/home/usuario/documentos"],"acciones_permitidas":["leer","mover"],"aprobado_por":"operador","vence":"2026-12-24T00:00:00Z"}
```

Límite honesto: en esta versión el plan y la auditoría encadenada viven
como paquete con pruebas y subcomando de validación; conectar
`Plan.Validar` antes de cada herramienta de archivos y comandos del
agente, y `AuditoriaCadena.Anotar` después de cada acción, es el paso
siguiente y no se anuncia como hecho.
