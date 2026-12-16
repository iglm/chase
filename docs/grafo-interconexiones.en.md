# Interconnection graph (graph engineering)

Chase has a visual graph section, in the style of a linked-notes
view, on **desktop** (`chase desktop` → 🕸 Interconnection graph)
and **Android** (🕸 Grafo button). In terminal: `grafo`,
`grafo de <topic>`, `vecinos de <topic>` and `chase graph`.

## Legality

Original code by Lucas Mateo Tabares Franco (MIT, like the rest
of Chase): Go engine (`internal/graph`), own desktop canvas with
no libraries, and a native Android `GraphView`. No code, assets
or branding from Obsidian or any other product was copied;
visualizing linked notes as a graph is a generic idea. The
Obsidian name is not used as product branding.

## What is graphed

From the local Markdown cerebro, at 0 tokens, nothing leaves
the device: **notes** (`.md` files), **links** (`[[wikilinks]]`
and relative Markdown links), **tags** (`#topic`) as their own
nodes, **missing** link targets (red, never invented as files)
and **orphan** notes (gray).

Desktop: search nodes, filter by kind/orphans, drag nodes,
wheel zoom, tap a node for neighbors. Android: tap, drag,
pinch zoom.

## Graph engineering in Chase

Deterministic structure before any model call (local tools
first, 0 tokens): neighborhood expansion (`Neighbors`), hubs,
orphans and components to audit the cerebro, and BFS shortest
`Path` between notes. Future rounds: neighborhood context in
answers and missing-link suggestions. The private cerebro never
enters a public graph.
