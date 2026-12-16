# Grafo de interconexiones (graph engineering)

Chase tiene una sección visual de grafo, estilo vista de notas
enlazadas, en **desktop** (`chase desktop` → 🕸 Grafo de
interconexiones) y **Android** (botón 🕸 Grafo). En terminal:
`grafo`, `grafo de <tema>`, `vecinos de <tema>` y `chase graph`.

## Legalidad

Es código propio de Lucas Mateo Tabares Franco (MIT, como el
resto de Chase): motor en Go (`internal/graph`), canvas propio
en desktop sin librerías y `GraphView` nativo en Android. No se
copió código, assets ni marca de Obsidian ni de ningún otro
producto; visualizar notas enlazadas como grafo es una idea
genérica. No se usa el nombre Obsidian como marca del producto.

## Qué se grafica

Del cerebro Markdown local, a 0 tokens y sin salir del equipo:

- **Notas** (archivos `.md`), con título de su primer `#`.
- **Enlaces**: `[[wikilinks]]` y enlaces Markdown relativos,
  resueltos por ruta o nombre único.
- **Etiquetas** `#tema` como nodos propios.
- **Faltantes**: enlaces a notas que aún no existen (nodo rojo),
  nunca inventados como archivo.
- **Huérfanas**: notas sin conexiones (gris).

Desktop: buscar nodo, filtrar por tipo/huérfanas, arrastrar
nodos, zoom con rueda, tocar un nodo muestra vecinos. Android:
tocar nodo, arrastrar, pellizcar para zoom.

## Graph engineering en Chase

El grafo no es solo dibujo: es estructura determinista para
antes del modelo (herramientas locales primero, 0 tokens):

- Vecindad por saltos (`Neighbors`) para expandir contexto
  alrededor de un tema sin mandar toda la memoria.
- Centros/hubs, huérfanas y componentes para auditar el cerebro.
- Camino más corto (`Path`, BFS) entre dos notas: cómo se
  conecta un tema con otro.
- Base para futuras tandas: contexto por vecindad en preguntas,
  sugerencia de enlaces faltantes y repos/tecnologías del autor
  como nodos (sin cerebro privado: nunca entra al grafo público).
