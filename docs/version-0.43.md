# Chase 0.43 — Conceder el permiso de Termux importa y reinicia

[Español](version-0.43.md) · [English](version-0.43.en.md)

Lucas probó la 0.42 en su Reno7 (2026-12-21): permiso RUN_COMMAND
concedido, puente allow-external-apps verde, Termux y Termux:API
verdes en el panel doctor, pero el chat siguió degradado sin modelo
y la API Gemini que ya tenía configurada en Termux no se importó.

## Causa raíz (probada en código)

1. `MainActivity.onRequestPermissionsResult` solo atendía el
   micrófono (código 2) e ignoraba el código 7 (RUN_COMMAND).
   Conceder el permiso —al abrir o desde el botón «Pedir permiso
   RUN_COMMAND» del panel— no disparaba importación ni reinicio.
2. Al abrir, la APK pedía el permiso y arrancaba el binario
   embebido de inmediato: la importación corría antes de concederlo,
   fallaba en silencio y el proceso degradado quedaba vivo con el
   doctor en verde.
3. El botón «Importar configuración de Termux» solo vivía en la
   pantalla de arranque, que desaparece cuando la interfaz carga:
   ya degradado, no había botón alcanzable ni resultado declarado.
4. Una clave guardada pero indescifrable contaba como configuración
   propia y bloqueaba la importación para siempre; y Gemini
   importada sin proveedor declarado quedaba tras el proveedor
   openrouter por defecto sin clave, que la descartaba.

## Reparación

- Conceder RUN_COMMAND importa la configuración de Termux y
  reinicia el binario embebido; denegarlo se declara en llano.
- Cada apertura sin configuración propia usable y con el permiso ya
  concedido importa sola antes de arrancar, declarando el
  resultado; volver de Ajustes del sistema con el permiso recién
  concedido reintenta una vez.
- Botón visible «Importar configuración de Termux» en el panel
  Termux, en «Configurar Chase» y en la pantalla de arranque, con
  resultado declarado: qué importó (proveedor y nombres de clave,
  jamás valores) o qué eslabón faltó (Termux, permiso, puente en
  pánico, Termux sin responder, o sin claves en su chase setup).
- Gemini sola sin proveedor declarado manda como proveedor google,
  también como rescate si la APK tenía guardado openrouter sin
  clave; una clave indescifrable ya no bloquea importar.
- Regresión del caso exacto: Gemini en el chase.env de Termux se
  exporta completa a la APK, y conceder el permiso después importa.

## Activación

Instala el APK 0.43 encima (conserva datos) y abre Chase: si el
permiso ya está concedido, importa tu Gemini de Termux sola y entra
con modelo; si lo pide, concédelo y la importación corre en ese
momento. El botón «Importar configuración de Termux» del panel
Termux repite la importación cuando quieras, declarando el
resultado. Sin Termux, «Configurar Chase» adentro, como siempre.

## Prueba real del dueño

Lucas instaló el APK 0.43 en su OPPO Reno7 el 2026-12-21 y confirmó: «sirvió». La APK importó su configuración Gemini de Termux y entró con modelo. Con esto la cadena APK↔Termux queda probada en teléfono real, no solo en pruebas.
