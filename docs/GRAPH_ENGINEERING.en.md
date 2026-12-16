# Local graph engineering: interconnection graph

[Español](GRAPH_ENGINEERING.md) · [English](GRAPH_ENGINEERING.en.md)

Author: Lucas Mateo Tabares Franco · MIT license

Self-contained modular guide; fine detail ships with the piece in the next stable.

## What it is

A visual section in the style of a linked-notes graph —the
generic idea popularized by graph note apps—, implemented with
Chase's **own code**: Go engine in `internal/graph`, its own
desktop canvas with no libraries, and a native Android
`GraphView`. No code, assets or branding from Obsidian or any
proprietary app is copied; visualizing linked notes as a graph
is a generic idea and the product is called Chase.

All computation and rendering are **local, at 0 tokens**: no
model takes part in building or drawing the graph.

## Where it shows

- **Desktop** (`chase desktop`): sidebar → 🕸 Interconnection
  graph. Own force layout, node search, filter
  notes/tags/missing/orphans, drag nodes, wheel zoom, and
  tapping a node shows its neighbors. Authenticated local
  endpoint `/api/graph`, loopback only.
- **Android**: 🕸 Graph button, native view with tap, drag and
  pinch zoom, fed by the Go core.
- **Terminal/chat**: `grafo`, `grafo de <tema>`,
  `vecinos de <tema>` and `chase graph`, as text at 0 tokens.

## What gets graphed

Brain `.md` notes, `[[wikilinks]]`, Markdown links, `#topic`
tags as nodes, missing links in red and orphan notes in gray,
with connection, component and hub statistics.

## Graph engineering in Chase

The engine is not just drawing: it provides hop neighborhoods,
hubs, orphans, connected components and shortest path (BFS)
between notes. That allows deterministic context expansion
—relevant neighbors of a note before calling the model—, with
local tools first and zero spend on the expansion.

## Status

Implemented and tested on the server (engine tests with
wikilinks, tags, missing link, orphan and path; Windows and
Android builds verified). It ships in the next consolidated
stable release and arrives via `/update` on PC and APK; visual
testing on the owner's real hardware remains a declared field
pending item.
