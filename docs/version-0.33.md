# Chase 0.33 — Herramientas locales fortalecidas

[Español](version-0.33.md) · [English](version-0.33.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Orden del dueño (2026-12-20): fortalecer las herramientas locales documentándolas muchísimo mejor, probándolas y haciéndoles un upgrade verdadero.

- **Inventario vivo:** 128 entradas en `Catalog()`, 120 herramientas del maestro, 0 solapes, 247 nombres invocables, 156 alias y 157 ejemplos vivos; solo 1 entrada declara red, el resto corre offline a 0 tokens.
- **Documentación por herramienta:** [herramientas-catalogo.md](herramientas-catalogo.md) y [herramientas-catalogo.en.md](herramientas-catalogo.en.md), generadas desde el catálogo real con `scripts/generar-catalogo-herramientas.go` y compuerta `-check` (identidad byte a byte, conteos, unicidad, anclas y enlaces). Cada ficha: nombre, alias, descripción, ejemplos vivos, cómo invocarla, entradas, salida honesta, precondiciones y límites. En inglés la estructura está traducida y el texto literal del catálogo queda etiquetado como tal.
- **Batería adversaria:** 317 casos en `internal/tools/bateria_fortalecimiento_test.go`. Cazó 3 defectos reales, reparados sin debilitar aserciones: mención conversacional («háblame del interés compuesto», «suma de voluntades») ya no se secuestra; densidad/dosis con negativos ya no pierden el signo en silencio; formatear JSON muy anidado ya no amplifica la salida sin tope (acotada con truncamiento declarado). Además, el error de archivo ausente ya no filtra la ruta absoluta de la raíz.
- **Upgrade de descubrimiento a 0 tokens:** «herramientas» devuelve panorama por categorías en 17 líneas; «ayuda sha256» o «¿cómo uso interés compuesto?» devuelve la ficha; «busca herramienta fertilizante» encuentra por tema; un typo cercano («ayuda calculadroa») sugiere el nombre correcto sin ejecutar nada. La conversación ordinaria sigue sin secuestrarse.
- Instaladores e ISO de la 0.33 en espera de la palabra del dueño («no lo hagas aun»); servidor desplegado en 0.33.
