# Manos locales seguras — Chase usa tu equipo

[English](manos-locales.en.md)

Chase vive donde lo instalas — computador o celular — y tiene manos
locales seguras, sin depender de Telegram, WhatsApp, servidor ni
GemBridge. Todo determinista cuesta 0 tokens.

## Permisos (tres niveles)

- **Leer, directo**: «lista archivos en Descargas», «lee el archivo
  notas.txt», «busca archivos llamados factura en Documentos».
- **Actuar, con tu sí primero**: «crea carpeta Proyectos», «escribe
  en notas.txt: …» (con respaldo `.bak-chase`), «copia/mueve …»,
  «abre la calculadora», «ejecuta git status». Chase pide
  «confirma: …» y solo entonces actúa.
- **Nunca**: borrar de verdad («manda a la papelera X» mueve a
  `.chase-trash`, recuperable), tocar claves/credenciales
  (`.ssh`, `.env`, `chase.env`…), salir de tus carpetas autorizadas,
  shell arbitrario (un programa por vez, sin tuberías, 30 s límite).

## Configuración

- Carpetas autorizadas: tu carpeta personal por defecto;
  `CHASE_LOCAL_ROOTS` (`;` separado) para ampliarlas.
- Apagar: `CHASE_LOCAL_HANDS=off`.
- Niveles: `CHASE_PERMISSIONS=local-write:allow,local-exec:ask,local-open:deny`.
- En Android, las manos ven las carpetas que la app puede ver
  (archivos de la app y carpetas compartidas concedidas); en
  Termux, las del entorno Termux y almacenamiento compartido si
  diste el permiso.
