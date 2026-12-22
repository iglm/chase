# Potenciar el celular con Chase (Frente D)

[Español](potencia-celular.md) · [English](potencia-celular.en.md)

Tu celular se vuelve rápido no pidiéndole más, sino pidiéndole
menos: Chase hace de cerebro pesado en tu servidor y de mano
ligera en tu bolsillo. Ningún programa acelera el procesador; lo
que sí se puede es quitarle al teléfono el trabajo que lo ahoga.

## Frases que lo activan (solo dueño, 0 tokens de ruta)

- «potencia mi celular» o «potencia estado» — tablero con
  semáforos reales: señal, servidor configurado, batería y
  almacenamiento, y qué ruta tomaría lo pesado ahora.
- «manda al servidor: <tarea pesada>» — transcribir, resumir un
  documento largo, pensar con modelo grande: corre en tu servidor
  y el teléfono solo muestra el resultado. Sin señal o sin
  servidor, queda encolado en la cola offline, sin duplicar.
- «desahoga mi celular» — vista previa de lo que más pesa
  (videos, descargas, duplicados exactos, instaladores,
  temporales) con total recuperable. Nada se mueve hasta que
  confirmes con la frase exacta que la vista previa te da, y lo
  confirmado va a la papelera de Chase, nunca a borrado definitivo.
- «guía coloros» — animaciones 0,5×, 90 Hz fijos, RAM virtual
  según tu espacio libre, batería sin restricción e inicio
  automático para Termux y Chase, con verificación al final
  comparando «potencia estado» antes y después.

También: `/potencia [estado|desahogo|coloros]` en cualquier canal
y `chase potencia [estado|desahogo|coloros|servidor <texto>]` en
terminal o Termux.

## Configurar tu servidor (una vez)

En el servidor, dile a Chase `/api` y copia el bloque. En el
celular (Termux o APK) guarda en tu configuración:

- `CHASE_SERVIDOR_URL` — la Base URL pública de tu servidor
  (también sirve `CHASE_PUBLIC_API_URL`).
- `CHASE_SERVIDOR_TOKEN` — la API key de ese bloque (también
  sirve `CHASE_AGENT_API_TOKEN`). Nunca la subas a GitHub ni la
  pegues en chats ajenos.
- `CHASE_SERVIDOR_MODELO` — opcional, por defecto `chase`.

Sin esa configuración Chase lo declara en el tablero y encola lo
pesado; no inventa un destino ni corre lo pesado en el teléfono.

## Chase local ultraligero

Lo exacto se resuelve en el equipo a 0 tokens, el modelo local
solo entra sin señal, y tras 15 minutos sin turnos Chase suelta
sus cachés y devuelve la memoria al sistema (hibernación idle).
Un asistente que se come la memoria para ayudarte te vuelve el
celular más lento, no más rápido.

## Límites honestos

Sin permiso especial, Android no permite que Chase duerma
aplicaciones de otros ni limpie su caché interna; eso no se
promete como si existiera. Si algún día quieres ese nivel, existe
la ruta de un permiso único tipo Shizuku o depuración inalámbrica,
siempre reversible y con tu confirmación por pieza, decidida
aparte y con calma.

La clasificación de lo pesado se aplica hoy por la frase «manda al
servidor: …» y por la CLI `chase potencia servidor <texto>`; las
herramientas pesadas internas (transcribir, OCR, PDF) aún no pasan
solas por esta ruta, y la tarea encolada sin señal no se despacha
sola: queda anotada y se pide de nuevo al volver la señal. El
espacio del desahogo se libera al vaciar la papelera de Chase, no
al mover los archivos a ella.
