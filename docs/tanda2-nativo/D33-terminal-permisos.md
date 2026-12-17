# D33 — Terminal integrada: diseño de permisos del núcleo

Estado: núcleo implementado y probado en `bin/chase-terminal-segura`;
la superficie en la UI desktop queda para el integrador (cablear botones).

## Reglas

1. **Solo lectura por defecto.** Allowlist cerrada (`ls cat head tail grep
   wc du df date echo file stat find which id uname ps pwd`) y sin
   metacaracteres de shell (`| ; && $( \` > <`). `find -delete/-exec`
   sale de lectura. Todo lo demás es «riesgoso», incluido lo desconocido:
   fail-closed, no fail-open.
2. **Carpeta visible siempre.** Cada ejecución imprime y registra la
   carpeta de trabajo; la UI la muestra fija sobre la terminal.
3. **Explicación previa + confirmación ligada.** Lo riesgoso no corre:
   se explica qué se ejecutaría exactamente y se emite un código
   `sha256(comando|carpeta|ventana_5min)` truncado. El código solo sirve
   para ese comando en esa carpeta y vence en ≤5 minutos; reutilizarlo
   para otra acción se rechaza (probado). La UI debe marcarlo de un solo
   uso y, para lo destructivo, exigir además la confirmación normal de
   la casa (idea 66 / D91 ya entregadas).
4. **Detener y tiempo límite.** `CHASE_TERMINAL_TIMEOUT` (def. 15 s) con
   `timeout`; la UI añade botón Detener sobre el mismo proceso.
5. **Historial completo.** Append-only en `$CHASE_TERMINAL_LOG` con hora
   UTC, carpeta, clase (lectura/bloqueado/confirmado/rechazado) y comando.
   Sin secretos: la UI redacta antes de registrar (confianza.RedactarSensibles
   de la tanda 1).

## Fuera de alcance declarado

- No es un sandbox: un comando confirmado corre con los permisos del
  usuario. Aislamiento real = sandbox de skills (idea 67) o contenedor.
- La allowlist no protege contra leer archivos sensibles (`cat` de una
  clave): la UI debe aplicar la política de carpetas de D37 encima.
