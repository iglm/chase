# Graph engineering local: grafo de interconexiones

[Español](GRAPH_ENGINEERING.md) · [English](GRAPH_ENGINEERING.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Guía modular autocontenida; el detalle fino entra con la pieza en la próxima estable.

## Qué es

Una sección visual tipo grafo de notas enlazadas —la idea
genérica que popularizaron las apps de notas con grafo—,
implementada con **código propio** de Chase: motor Go en
`internal/graph`, canvas propio en desktop sin librerías y
`GraphView` nativo en Android. No se copia código, assets ni
marca de Obsidian ni de ninguna app propietaria; visualizar
notas enlazadas como grafo es una idea genérica y el producto
se llama Chase.

Todo el cálculo y el renderizado son **locales, a 0 tokens**:
ningún modelo participa en construir ni dibujar el grafo.

## Dónde se ve

- **Desktop** (`chase desktop`): barra lateral → 🕸 Grafo de
  interconexiones. Layout de fuerzas propio, buscar nodo,
  filtrar notas/etiquetas/faltantes/huérfanas, arrastrar nodos,
  zoom con rueda y tocar un nodo muestra sus vecinos. Endpoint
  local autenticado `/api/graph`, solo loopback.
- **Android**: botón 🕸 Grafo, vista nativa con toque, arrastre
  y pellizco para zoom, alimentada por el núcleo Go.
- **Terminal/chat**: `grafo`, `grafo de <tema>`,
  `vecinos de <tema>` y `chase graph`, en texto y a 0 tokens.

## Qué se grafica

Notas `.md` del cerebro, `[[wikilinks]]`, enlaces Markdown,
etiquetas `#tema` como nodos, enlaces faltantes en rojo y notas
huérfanas en gris, con estadísticas de conexiones, componentes
y centros (hubs).

## Graph engineering en Chase

El motor no es solo dibujo: trae vecindad por saltos, hubs,
huérfanas, componentes conexas y camino más corto (BFS) entre
notas. Eso permite expandir contexto de forma determinista
—vecinos relevantes de una nota antes de llamar al modelo—,
con herramientas locales primero y gasto cero en la expansión.

## Estado

Implementado y probado en servidor (pruebas del motor con
wikilinks, etiquetas, faltante, huérfana y camino; compilación
Windows y Android verificadas). Entra en la próxima versión
estable consolidada y llega por `/update` en PC y APK; la
prueba visual en hardware real del dueño queda declarada como
pendiente de campo.
