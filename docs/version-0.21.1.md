# Chase 0.21.1 — «sí» ejecuta tu meta

[Español](version-0.21.1.md) · [English](version-0.21.1.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Corregido el «Chase tonto»:** creabas una meta con `/goal`
  (ej.: «busca en githun repositorios de trading para agentes y
  dame el listado»), Chase la planificaba, decías «si»… y
  respondía el saludo genérico. La afirmación corta caía en el
  router de ruido y nadie la conectaba con la meta activa.
- **Ahora «sí» ejecuta:** «sí», «dale», «hazlo» o «ejecuta la
  meta» corren la meta ya planificada sin repetir el pedido. Si
  es una búsqueda, busca en la web y entrega el listado citado a
  0 tokens de modelo, corrigiendo typos frecuentes («githun» →
  GitHub). Si es otra cosa, entra al pipeline normal
  (herramientas locales primero).
- **Honestidad de pasos:** solo marca pasos y completa la meta si
  el resultado salió; si la búsqueda falla, la meta sigue activa
  y lo dice, sin fingir avance.
- Sin meta activa, «sí» pregunta «¿sí a qué?» en vez de saludar.
- Al guardar una meta, Chase ahora dice: «Dime «sí» o «ejecuta la
  meta» y la hago ya».
- Prueba de regresión con el caso exacto reportado.
