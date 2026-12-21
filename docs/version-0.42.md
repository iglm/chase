# Chase 0.42 — La APK agarra Termux sola y sirve con y sin Termux

[Español](version-0.42.md) · [English](version-0.42.en.md)

Lucas probó la 0.41 en su Reno7: la APK seguía sin agarrar Termux
y sin Termux quedaba atrapada en la pantalla de degradado. La
cadena tenía tres eslabones rotos:

1. El instalador de Termux nunca escribía
   `allow-external-apps=true` en `~/.termux/termux.properties`, así
   que Termux ignoraba el intent oficial RUN_COMMAND y la
   importación moría en silencio.
2. La APK nunca pedía sola el permiso «Ejecutar comandos en el
   entorno de Termux»: solo desde un botón escondido del panel.
3. La importación solo aceptaba `OPENROUTER_API_KEY`,
   `CHASE_API_KEY` y `SEVENAPI_API_KEY`. Lucas configuró Gemini
   (`GEMINI_API_KEY`) y la APK lo descartaba, quedando en degradado
   aunque Termux funcionaba (la linterna respondía a 0 tokens y el
   fallback de modelos también).

## Reparación

- `scripts/termux.sh` y Chase corriendo en Termux activan
  `allow-external-apps=true` de forma idempotente y reversible
  (quitar la línea apaga el puente); tras `/update` el puente queda
  vivo sin pasos manuales, con aviso de reiniciar Termux una vez.
- La APK, si Termux está instalado, le falta el permiso y no tiene
  configuración propia, lo pide automáticamente al abrir; al
  concederlo importa y abre sola.
- `chase exportar-config-apk` exporta todas las claves del catálogo
  de proveedores (25) más proveedor, modelos y cadena de fallback;
  la APK las guarda cifradas en el Keystore y las pasa al binario
  embebido, sin pisar una configuración propia ya hecha.
- El proveedor importado (p. ej. Gemini) ya no se pisa con la base
  ni el modelo por defecto de OpenRouter.
- Sin Termux y sin clave la interfaz abre igual: lo determinista
  funciona a 0 tokens y la configuración se hace adentro; la
  pantalla de error tiene scroll y botones siempre visibles.
- «/uodate», «update» y «uodate» sin barra se reconocen como
  `/update` (caso exacto de Lucas en Termux, en regresión).

## Activación

Instala el APK 0.42 encima (conserva datos), en Termux corre
`/update` una vez y reinicia Termux; abre la APK, concede el
permiso de comandos si lo pide, y entra con tu configuración de
Termux. Sin Termux, configura adentro con «Configurar Chase».
