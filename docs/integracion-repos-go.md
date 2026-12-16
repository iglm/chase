# Integración de repos Go en Chase — mapa ola 1

[Español](integracion-repos-go.md) · [English](integracion-repos-go.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT ·
Verificado contra el árbol local: 2026-12-15 (America/Bogota) ·
Versión del código al verificar: **0.19.6**
(`internal/buildinfo`, `Version = "0.19.6"`)

Este es el mapa de la **ola 1** de integración de repositorios y
companions del autor en Chase. Su trabajo es evitar dos errores:
anunciar como integrado algo que todavía no vive en el código, y
esconder lo que sí ya vive señalando el paquete exacto.

Complementa, no reemplaza, el mapa canónico de procedencia en
[tecnologias-del-autor.md](tecnologias-del-autor.md) y la foto de
capacidades en [ESTADO.md](ESTADO.md).

## Regla de lectura: cuatro estados, sin maquillaje

| Estado | Qué significa aquí | Evidencia mínima |
|---|---|---|
| **Dependencia Go integrada** | El módulo externo está declarado y el código de Chase lo importa | Línea en `go.mod` + `import` en un paquete `internal/` |
| **Reimplementado en Go** | La tecnología o idea de otro repo vive como código propio de Chase; el repo de origen **no** es dependencia del binario | Paquete `internal/` señalable, con pruebas |
| **Opcional / companion** | Chase puede usarlo si el dueño lo conecta; sin eso, Chase sigue completo | Paquete de protocolo/cliente en Chase + declaración de opcionalidad |
| **Método / referencia** | Aporta forma de trabajar o diseño; **no** se afirma código integrado | Documento enlazado; ningún `import` se inventa |

Si una fila no puede señalar `go.mod`, un `import` o un paquete
`internal/` existente, no entra como «integrada». Queda como
candidata para una ola posterior, con el porqué escrito.

## Ola 1: mapa verificado

| Repo / origen | Estado en Chase (ola 1) | Dónde vive / evidencia verificable |
|---|---|---|
| [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) | **Dependencia Go integrada**, la única dependencia externa de Chase | `go.mod`: `require github.com/iglm/lectura-web-universal v0.1.1`; importado en `internal/web` e `internal/social` |
| [iglm/turbovec-companion](https://github.com/iglm/turbovec-companion) | **Reimplementado en Go puro**; no es dependencia del binario | `internal/semsearch` (`TurboIndex` en `turbovec.go`), usado por la memoria semántica; detalle en [turbovec-companion.md](turbovec-companion.md) |
| [iglm/turbovec](https://github.com/iglm/turbovec) | **Referencia / fork limpio de actualización**; no es dependencia | Las mejoras de la casa viven en el companion y en la reimplementación Go; crédito upstream en [turbovec-companion.md](turbovec-companion.md) |
| [iglm/muse-xkit-companion](https://github.com/iglm/muse-xkit-companion) | **Idea reimplementada** en la lectura social/web; no es dependencia | `internal/web`, `internal/social`; detalle en [internet-social-cron.md](internet-social-cron.md) |
| [iglm/facebook-companion](https://github.com/iglm/facebook-companion) | **Idea reimplementada** en la lectura social/web; no es dependencia | `internal/web`, `internal/social`; detalle en [internet-social-cron.md](internet-social-cron.md) |
| [iglm/gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) | **Opcional**: protocolo de delegación; Chase funciona completo sin GemBridge, sin servidor y sin Gemini | `internal/gembridge`, `internal/delegate`, `internal/budget`; contrato en [contrato-chase-gembridge.md](contrato-chase-gembridge.md) |
| [iglm/cerebro-muse-publico](https://github.com/iglm/cerebro-muse-publico) | **Método integrado** (continuidad, memoria por fragmentos, productor ≠ verificador); ningún dato privado | `internal/memory`, `internal/packer`, `internal/plan`, `internal/transfer`; detalle en [context-transfer.md](context-transfer.md) |
| [iglm/investigacion-cientifica-eficiente](https://github.com/iglm/investigacion-cientifica-eficiente) | **Método de referencia** para respuestas citadas; no es dependencia. `internal/research` estaba aterrizando en esta foto, sin pruebas ni `import` verificados, así que **no** se anuncia como integrado | Puerta de citas e internet citado en `internal/web`; cuando `internal/research` tenga pruebas y cableado verificables, esta fila se actualiza en el mismo cambio |

## Código local nuevo que no se disfraza de repo externo

- **`internal/graph`** existe en el árbol verificado, con
  `graph.go` y `graph_test.go`: construye el grafo de conocimiento
  del cerebro Markdown (notas, `[[wikilinks]]`, enlaces Markdown y
  `#etiquetas`) con solo biblioteca estándar, en local y a 0 tokens.
  Está importado por `internal/desktop`, que lo sirve en el
  endpoint local `/api/graph`.
- No se afirma aquí una integración de un repo externo de grafos ni
  una sección de grafo en Android: en esta verificación la
  evidencia señalable es el paquete Go y su uso en desktop. Si la
  interfaz Android llega, se documenta cuando exista y se pruebe,
  no antes.

## Conteo de paquetes: existencia no es lo mismo que cableado

Al verificar esta página, `internal/` tenía **57 paquetes**: 53
directorios, cada uno con código Go y al menos un archivo
`*_test.go`. Ese es el número que declara el README.

Con la misma honestidad: existir no prueba estar cableado en el
binario. En esa verificación, 50 paquetes aparecían importados por
otro código Go del repo y 3 existían con pruebas pero sin `import`
encontrado fuera de su propio paquete:

- `internal/chartsvg` — gráficos SVG deterministas.
- `internal/storage` — limpieza acotada del estado.
- `internal/telemetry` — registro de falsos positivos.

Esos 3 no se anuncian como capacidad visible del binario hasta que
un `import` y una ruta de uso verificable los conecten.

Además, en la misma foto existía un directorio
`internal/research` con código Go pero todavía sin archivo de
pruebas ni `import` verificados: por eso **no** entra en el conteo
de 53 ni se anuncia como capacidad. El conteo se rehace en cada
ola; si el árbol cambia —por ejemplo, cuando `research` aterrice
con pruebas—, este mapa y el README se actualizan en el mismo
cambio.

## Lo que la ola 1 NO afirma

- Ningún otro repo Go del autor está integrado como dependencia:
  `go.mod` declara una sola, `lectura-web-universal`. Si mañana
  entra otra, entra con línea en `go.mod`, pruebas y fila nueva
  aquí.
- Los companions opcionales no van embebidos en el binario ni son
  requisito de instalación, setup o uso diario.
- El cerebro privado del autor no forma parte de Chase: no se
  copia, no se enlaza y ningún dato privado entra a este repo.
- Ninguna capacidad se anuncia por intención, por documento de
  diseño o por código en otro repo: solo por paquete, `import` o
  dependencia señalables en este árbol.

## Puerta para la siguiente ola

Un repo candidato entra a una ola posterior solo si pasa, en orden:

1. **Inventario y licencia**: repo, tecnología exacta y licencia
   verificadas; sin licencia abierta, solo ideas públicas, nunca
   código.
2. **Encaje Chase**: herramientas locales primero, 0 tokens en lo
   determinista, un solo binario, sin shell arbitrario, sin
   depender de servidor para existir.
3. **Forma de entrada declarada**: dependencia versionada propia,
   reimplementación Go, companion opcional o método — una sola, la
   que la evidencia sostenga.
4. **Código y pruebas en este repo** antes de anunciar: paquete o
   `import` señalable, `go vet` y `go test ./...` en verde.
5. **Documentación bilingüe en el mismo cambio**: esta página,
   [ESTADO.md](ESTADO.md) si cambia una capacidad, y la nota de
   versión correspondiente, en español e inglés.

Así la ola 1 queda cerrada como mapa verificado —una dependencia
Go, reimplementaciones señalables, un companion opcional y métodos
declarados como método— y la siguiente ola nace de evidencia, no
de entusiasmo.
