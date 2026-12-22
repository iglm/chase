# Chase 0.45 — Frente D: potenciar el celular quitándole carga

[Español](version-0.45.md) · [English](version-0.45.en.md)

Corrección de Lucas Mateo Tabares Franco el 2026-12-21, tras la
0.44: «yo no necesito un diagnóstico, yo necesito aprovechar la
infraestructura de Chase y la IA para potenciar mi celular… que mi
celular aproveche la IA para ser más veloz». La inteligencia
artificial no acelera el procesador de ningún teléfono; lo que sí
hace Chase es quitarle al equipo el trabajo que lo ahoga y
pasárselo al servidor del dueño, de modo que el celular solo
captura, envía y muestra. Eso se siente de alta gama con el mismo
hardware. Guía completa: [potencia-celular.md](potencia-celular.md).

## Lo que entró

- **Descarga automática de lo pesado al servidor propio**
  (`internal/potencia`): transcribir, OCR, video, comprimir, PDF
  largo, resumir largo, Excel/búsqueda de precios y modelo grande
  se clasifican pesados por tipo, tamaño (≥8 MiB) o texto largo, y
  con señal y servidor configurado se ejecutan en el servidor del
  dueño por su API compatible (`CHASE_SERVIDOR_URL` o
  `CHASE_PUBLIC_API_URL`, token `CHASE_SERVIDOR_TOKEN` o
  `CHASE_AGENT_API_TOKEN`, modelo `chase`), con clave de
  idempotencia, plazo y respuesta acotada, sin filtrar el token en
  errores. Sin señal o sin servidor, lo pesado **no** corre en el
  teléfono: va a la cola offline idempotente. Batería baja sin
  cargar refuerza la descarga. Frase: «manda al servidor: …» y
  CLI `chase potencia servidor <texto>`.
- **Chase local ultraligero que se duerme solo**: lo exacto se
  resuelve local a 0 tokens, el modelo local solo sin señal, y la
  hibernación idle (0.38) suelta cachés y devuelve la memoria al
  sistema tras 15 minutos sin turnos; el tablero «potencia estado»
  lo declara con semáforos reales (señal, servidor, batería,
  almacenamiento) en vez de prometerlo.
- **Desahogo de almacenamiento con vista previa y confirmación**:
  «desahoga mi celular» escanea solo lectura (límites de tiempo y
  entradas, sin seguir enlaces, fuera `Android/data` y `obb`) y
  muestra lo que más pesa —videos grandes, descargas grandes,
  duplicados exactos por huella, instaladores, temporales— con
  total recuperable y meta (bajar de 90 GB usados en equipos de
  128 GB o dejar 15 % libre). Nada se mueve sin la frase exacta
  `CONFIRMO MOVER A PAPELERA <ids>`, y lo confirmado se **mueve a
  la papelera de Chase**, nunca se borra definitivo; si un archivo
  cambió desde el escaneo, ese ítem se aborta y se declara.
- **Guía ColorOS verificada**: «guía coloros» lleva paso a paso
  por animaciones 0,5×, pantalla fija en 90 Hz, RAM virtual según
  el espacio libre real, batería sin restricción e inicio
  automático para Termux/Chase, y cierra verificando con
  «potencia estado» y «diagnostica mi celular» comparando números.
  Los ajustes protegidos los toca el dueño en Ajustes; Chase guía
  y verifica, no finge haberlos cambiado.
- **Superficies**: comando `/potencia [estado|desahogo|coloros]`
  en el registro central (ayuda, Telegram, WhatsApp y tarjetas del
  desktop salen de ahí), frases ordinarias cerradas del dueño
  («potencia mi celular», «desahoga mi celular», «guía coloros»,
  «manda al servidor: …»), CLI `chase potencia …`, y el cierre del
  diagnóstico («mejor mi celular») ahora ofrece la potenciación en
  vez del cuidado diario que no existía como programador.

## Límites honestos

- Sin un permiso especial, Android no deja que Chase duerma las
  aplicaciones de otros ni les limpie la caché por dentro; eso no
  se promete. La ruta tipo Shizuku/depuración inalámbrica queda
  para decidir aparte, reversible y por pieza.
- La descarga al servidor exige que el dueño configure su URL y
  token (en el servidor, `/api` da el bloque listo para copiar);
  sin eso, lo pesado encola y se declara, no se inventa un destino.
- Nada de esto está validado aún en el Reno7 real de Lucas: falta
  su sesión de campo sin señal y la prueba de desahogo con su
  almacenamiento real. ChaseOS sigue en 0.39, declarado.
- La clasificación de lo pesado se aplica hoy por la frase
  «manda al servidor: …» y la CLI; las herramientas pesadas
  internas (transcribir, OCR, PDF) aún no pasan solas por esta
  ruta, y la tarea encolada sin señal no se despacha sola: queda
  anotada y se pide de nuevo al volver la señal. El espacio del
  desahogo se libera al vaciar la papelera, no al mover.
