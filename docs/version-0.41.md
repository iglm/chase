# Chase 0.41 — La APK abre y comparte la configuración de Termux

[Español](version-0.41.md) · [English](version-0.41.en.md)

Lucas configuró Chase en Termux (`chase setup`) y la APK seguía
mostrando «Modo degradado: no tengo modelo configurado» sin abrir la
interfaz. Eran dos causas encadenadas:

- **El modo quedaba tras las banderas.** La APK lanza el binario
  embebido como `-cerebro <dir> -ledger <file> desktop`; el detector
  de modo solo miraba el primer argumento, así que «desktop» caía
  como mensaje de chat y el proceso respondía el degradado y salía
  sin anunciar la URL. Ahora un subcomando conocido tras banderas
  conocidas (`-cerebro`, `-ledger`, `-strong`, `-dry`) se reordena
  al frente, con regresión exacta de los argumentos de la APK.
- **Sandboxes distintos.** La APK no puede leer el `chase.env` que
  `chase setup` escribió dentro de Termux. Ahora, si la APK no tiene
  clave propia, importa sola la configuración de Termux por el
  puente oficial con un comando fijo (`chase exportar-config-apk`,
  solo invocable desde la UI Java de la APK, nunca por el loopback
  del Go embebido, con el permiso de comandos que el dueño concede)
  y la guarda cifrada con el Keystore de Android. La pantalla de
  error además trae botones «Importar configuración de Termux» y
  «Configurar Chase».

Honesto: la importación necesita Termux con Chase instalado, el
permiso «Ejecutar comandos en el entorno de Termux» concedido a
Chase y `allow-external-apps=true`; sin eso la APK abre igual en
degradado y se configura desde su propio botón. El modelo local
descargado dentro de Termux no se comparte (vive en su sandbox).
