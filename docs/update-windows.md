# Actualización en Windows sin Access denied

[English](update-windows.en.md)

En Windows, `/update` no puede renombrar encima de un `.exe`
existente ni siempre se deja mover el ejecutable que está en uso:
si ya había un `chase.exe.prev` bloqueado o el antivirus retiene
el binario, el renombrado da **Access is denied** (le pasó a Lucas
el 2026-12-15).

Cómo lo resuelve Chase:

1. El ejecutable actual se aparta a un nombre único
   (`chase.exe.prev-<pid>-<marca>`), nunca al `.prev` fijo que
   puede existir. Cada renombrado se reintenta unas veces y quita
   el atributo de solo lectura, contra bloqueos transitorios del
   antivirus.
2. La versión nueva (SHA-256 verificado) entra en su sitio y el
   apartado pasa a ser el respaldo `chase.exe.prev`.
3. Si Windows no deja mover el `.exe` en uso ni con reintentos, la
   versión nueva queda preparada como `chase.exe.new` y un
   ayudante desprendido —el propio binario nuevo, sin shell—
   espera a que salgas de Chase y hace el reemplazo entonces,
   dejando el anterior en `.prev`. Chase te lo dice así: sal,
   espera unos segundos y vuelve a abrirlo.

Si tu versión actual todavía tiene el `/update` viejo que muere
con Access denied, repite el instalador una sola vez con Chase
cerrado; de ahí en adelante `/update` ya trae este arreglo.
