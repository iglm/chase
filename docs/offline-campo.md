# Offline de campo y reserva local

[English](offline-campo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Di **«prepárame para offline»** (o «modo campo»). Chase recomienda
el modelo probado según la RAM de tu equipo, te pregunta, y solo
si dices que sí descarga modelo y motor propio una sola vez.
Quedan como **reserva**: tu API, tu modelo diario y tu clave no
cambian. Con internet responde tu API; sin señal, la cadena de
fallback (modelos de respaldo, tu pasarela local 9Router u
OmniRoute si la configuraste —ojo: la pasarela corre en tu
equipo pero sus proveedores están en internet, no es offline—)
cae por último en el modelo local, que sí trabaja sin internet
y sin costo por uso. Si dices que no, Chase recuerda el no
(`CHASE_OFFLINE_OFFER=declined`) y no insiste.

Configuración: `CHASE_LOCAL_MODEL_FILE` (ruta absoluta),
`CHASE_OFFLINE_MODEL_ID`, `CHASE_OFFLINE_FALLBACK=on|off`.
El puerto del motor es dinámico y nunca se guarda en el archivo.
