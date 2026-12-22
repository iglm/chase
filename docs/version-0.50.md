# Chase 0.50 — Reparación: el bucle de herramientas ya no gira en silencio

[Español](version-0.50.md) · [English](version-0.50.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Lucas reportó en vivo (2026-12-22): «chase no está respondiendo
le escribo y no contesta nada». La evidencia del servidor mostró
la raíz: en un turno de Telegram el modelo pidió la herramienta
`estado_chase` 19 veces variando argumentos durante unos 51
segundos de silencio, sumando 90.021 tokens de entrada, porque
la guarda anti-bucle solo cazaba la llamada exacta repetida.
Variar argumentos no es progresar.

## Qué cambió

- **Guarda de progreso en el bucle de herramientas**: la misma
  herramienta se ejecuta máximo cuatro veces por turno en las
  de estado (seis en el resto, ocho en lectura de fuentes, y el
  lote paralelo cuenta entero) y tres errores duros seguidos
  cortan el bucle; en ambos casos
  Chase exige la respuesta final sintetizando la evidencia ya
  obtenida y declarando el hueco, en vez de seguir girando.
- **Nunca JSON crudo al usuario**: los cortes por presupuesto,
  plazo, fallo de pasada, JSON inválido repetido y máximo de
  pasos ya no pegan la llamada a herramienta como si fuera la
  respuesta; sale una respuesta segura con el hueco declarado.
- **«Escribiendo…» renovado en Telegram**: la acción se renueva
  cada cuatro segundos mientras el turno trabaja y se apaga al
  entregar, para que un turno con herramientas no se lea como
  silencio ni como muerte.
- **Regresión del caso exacto**: modelo falso que pide
  `estado_chase` variando argumentos y otro que acumula errores
  seguidos; ambos cortan en máximo seis llamadas y entregan
  síntesis sin JSON crudo.

## Honesto

La API pública y Telegram respondían antes del arreglo (API en
2,7 s con 3.513 tokens de entrada en un saludo); el daño era el
turno que giraba. WhatsApp en el servidor sigue con
`allowlist=0 numeros`, estado conocido que falla cerrado y no
parte de esta reparación. ChaseOS quedó en 0.49 en su frente;
esta corrección entra a ChaseOS en su siguiente pasada. Sin
probar aún en el Reno7 real de Lucas: su prueba es la compuerta.
