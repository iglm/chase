# Chase 0.23.0 — Bucle de evidencia y órdenes mezcladas

[Español](version-0.23.0.md) · [English](version-0.23.0.en.md)

Las órdenes del 16 de diciembre de 2026 mezcladas con criterio: la filosofía
manda sobre cualquier orden suelta que la contradiga, lo premium sigue
pausado hasta el 16 de diciembre de 2027 y los sistemas operativos se
reparan en su repo hermanito sincronizados con esta versión.

## Nuevo

- Bucle acotado de evidencia: si el modelo declara «me falta X», Chase busca
  en memoria, notas y web a cero tokens de modelo, cerca la evidencia y hace
  una segunda llamada acotada respondiendo solo con ella. Máximo dos vueltas.
- Verificación de citas: toda URL fuera de la evidencia se marca no verificada.
- La pregunta abierta también consulta la bóveda «recuerda que…», con
  secretos filtrados antes de llegar al prompt.
- Degradación elegante: si toda la cadena de modelos falla, respuesta llana
  con el único siguiente paso seguro y lo local a cero tokens.
- Batería de resistencia en español separada de la regresión, matriz de
  licencias bilingüe y cifras titulares con su alcance declarado.

## Pendiente declarado

Tool-calling nativo del proveedor e inbox/outbox durable común de canales
siguen como rediseños con plan; el bucle actual reacciona a la declaración
honesta «me falta X» sin quemar tokens en cada turno.
