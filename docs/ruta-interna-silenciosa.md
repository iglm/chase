# Ruta interna silenciosa: menos fricción, mismo Chase

[English](ruta-interna-silenciosa.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Desde la versión 0.21.5, si Chase resolvió con una herramienta
local, con su memoria, buscando en la web o llamando al modelo es
**razonamiento interno**, no parte de la respuesta. El usuario
recibe el resultado directo, sin narraciones del tipo «0 tokens»,
«herramienta local» o «le pasé al modelo solo las líneas
relevantes». Chase sí usa IA, extremadamente eficientemente; lo
que cambia es que deja de contarlo en cada turno.

## Qué se mantiene visible

- **`/update` (0.21.7):** confirma corto; el informe de mejoras
  solo sale si lo pides («informe de mejoras», «qué cambió»).
- **A demanda:** `/status`, «¿qué modelo eres?», presupuesto,
  informe de uso, ayuda, herramientas y conectores conservan todo
  el detalle de modelo, tokens y gasto.
- **Frenos y bloqueos:** confirmaciones antes de lo destructivo o
  consecuente, presupuesto agotado, proveedor que rechaza o falla,
  y falta de modelo configurado se siguen declarando.
- **Fuentes:** las citas y enlaces que respaldan una respuesta no
  se recortan; solo se retira la narración de la ruta.
- **Medición interna:** el libro de tokens sigue registrando cada
  turno y cada llamada; el ahorro se mide igual, solo no se
  anuncia en cada respuesta.

## Cómo está hecho, sin romper el esquema

Un filtro determinista en el embudo único de respuestas
(`internal/agent/seamless.go`) retira la narración de enrutamiento
salvo pregunta explícita de mecanismo, y la instrucción de sistema
pide al modelo el mismo silencio. Rutas, presupuesto, memoria,
canales y permisos no cambian.
