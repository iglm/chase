# Cambiar de proveedor y de modelo en Chase (sin comandos)

[Español](cambiar-proveedor-modelo.md) · [English](cambiar-proveedor-modelo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Desde la 0.22.4 (M-328), si una API falla no quedas atrapado:
cambias de proveedor o de modelo en palabras normales, en un
toque, sin reiniciar y sin aprender comandos. Igual en
terminal, Telegram y desktop.

## En lenguaje natural

- **«qué modelo estás usando»** — proveedor activo, modelo
  diario y fuerte, cadena de respaldo y último que respondió.
- **«cambia de modelo»** / **«usa otro modelo»** — lista
  numerada de los modelos de tu API con precio; respondes
  solo el número («2») y queda activo en vivo.
- **«cambia de proveedor»** / **«usa otro proveedor»** /
  **«la API falló, cambia»** — lista numerada de proveedores
  con su estado real: activo, listo (clave ya configurada),
  local sin clave, o falta clave en tal variable. Respondes
  el número y Chase cambia, guarda y prueba la conexión.
- **«usa el proveedor groq»** / **«cambia a openrouter»** —
  cambio directo por nombre.
- **«prueba la api»** — verifica el catálogo del proveedor
  activo a 0 tokens y dice cuántos modelos ofrece.

La respuesta simple con número vale 10 minutos tras la lista;
fuera de eso, un número suelto sigue siendo conversación
normal y nadie lo secuestra.

## En el desktop

La barra lateral trae el selector **Proveedor y modelo**:
estado activo, desplegable de proveedor (con cuáles están
listos), desplegable de modelo diario, y botones «Cambiar
proveedor», «Cambiar modelo» y «Probar conexión». Aplica sin
reiniciar el desktop.

## Fallback automático con aviso

Si el proveedor/modelo principal falla (timeout, 401, 403,
429, 5xx, modelo no encontrado), Chase reintenta solo con el
siguiente de tu cadena configurada —otro modelo, otra API o
el modelo local— y la respuesta trae el aviso: qué falló,
quién respondió y cómo cambiar en un toque. Tu mensaje no se
pierde. Si toda la cadena falla, el error también trae la
salida («cambia de proveedor») en vez de un código pelado.

## Claves: nunca en el chat

Cada proveedor usa su propia variable (`OPENROUTER_API_KEY`,
`GROQ_API_KEY`, `GEMINI_API_KEY`, …) en tu `chase.env`. Al
cambiar, la clave sale de la variable de ese proveedor: una
clave jamás se arrastra a otro host. Chase solo nombra la
variable; si falta, te dice cuál poner (o correr
`chase setup`) y te ofrece los proveedores que ya están
listos. Nunca pegues una clave en el chat.
