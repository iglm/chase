# Chase 0.40 — Actualización en Termux reparada, cuidado del celular y botón de actualizaciones en la APK

[Español](version-0.40.md) · [English](version-0.40.en.md)

Nació de la prueba real de Lucas en su Reno7 (2026-12-21): instaló la
actualización en Termux y Chase no pudo aplicarla, porque el binario
PIE se lanza a través del linker de Android y el actualizador resolvió
su ejecutable como `/apex/com.android.runtime/bin/linker64`, intentando
crear el respaldo `.chase-prev` en un sistema de archivos de solo
lectura. Encima, al pedir «mejor mi celular», Chase respondió desde el
modelo inventando una unidad systemd en Android.

- **`/update` en Termux reparado de raíz**: si el ejecutable resuelto
  es el linker o cualquier ruta del sistema (`/apex`, `/system`,
  `/vendor`, `/product`), el destino es la ruta escribible de Termux,
  `$PREFIX/bin/chase` (o la de argv[0] si es escribible). Jamás se
  escribe junto a `linker64`. El mensaje de solo lectura en Termux ya
  no sugiere systemd ni sudo: dice el `cp` exacto a `$PREFIX/bin`.
- **«Mejor mi celular» y «hazte cargo del celular»** entran a la ruta
  determinista de diagnóstico del equipo, a cero tokens, con el plan
  de mejora y la activación del cuidado diario («termux estado» con
  semáforos de permisos Termux:API, cola offline, mantenimiento y
  aviso de actualizaciones), sin inventar systemd en Android.
- **Botón «⬇ Buscar y aplicar actualizaciones» en la APK**, en el
  panel de estado: consulta la última release, compara con la versión
  instalada, descarga `Chase.apk`, verifica su SHA-256 contra
  `SHA256SUMS.txt` y lanza el instalador de Android para que el dueño
  confirme. Nada se instala en silencio y los datos se conservan. En
  computador el mismo botón deja `/update` listo para enviar.

Honesto: falta la prueba real de Lucas en el Reno7 —aplicar `/update`
en Termux hasta la 0.40, tocar el botón en la APK y decir «mejor mi
celular»— y la ISO sigue sin probar en hardware real.
