# Tecnologías de otros repos del autor en Chase

[Español](tecnologias-del-autor.md) · [English](tecnologias-del-autor.en.md)

Autor: **Lucas Mateo Tabares Franco** · Licencia MIT · Actualizado: 2026-12-15

Chase no nació aislado. Es el punto donde convergen tecnologías,
métodos y companions creados por el mismo autor en otros repositorios
de la cuenta [`iglm`](https://github.com/iglm), adaptados siempre a la
filosofía de Chase: **Go, un solo binario, herramientas locales
primero, 0 tokens en lo determinista, sin shell arbitrario y sin
depender de un servidor para existir**.

Este documento es el mapa canónico de esa procedencia. Distingue tres
cosas que no deben confundirse:

1. **Integrado**: ya vive en el código de Chase y se puede señalar el
   paquete o la dependencia exacta.
2. **Opcional / companion**: vive en otro repo del autor y Chase lo usa
   solo si el dueño lo conecta; sin eso, Chase sigue completo.
3. **Método / referencia**: aporta forma de trabajar, investigación o
   diseño, pero todavía no es código dentro del binario. No se afirma
   una integración que no exista.

> El cerebro privado del autor **no** forma parte de Chase ni de este
> repo: no se copia, no se enlaza como dependencia y ningún dato
> privado entra aquí. Del cerebro público solo se cosecha método
> genérico y publicable.

## Mapa de tecnologías del autor

| Repo del autor | Tecnología o método | Estado en Chase | Dónde vive / evidencia |
|---|---|---|---|
| [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) | Motor de lectura web metadatos-primero: anti-SSRF, sin cookies de sesión, muro de login declarado, feeds y texto citable | **Integrado como dependencia versionada**, la única dependencia Go de Chase | `go.mod` (`github.com/iglm/lectura-web-universal`), `internal/web`; detalle en [internet-social-cron.md](internet-social-cron.md) |
| [iglm/turbovec-companion](https://github.com/iglm/turbovec-companion) | Mejoras propias sobre turbovec: índice cuantizado 2/4-bit, IdMap estable, oversample + rerank exacto, guardas de dimensiones, fusión híbrida BM25 + semántica con RRF, rechazo de secretos/PII y corpus que nunca se mezclan | **Integrado, reimplementado en Go puro** para no romper el binario único | `internal/semsearch` (`TurboIndex`), `internal/memory`, `internal/library`; detalle en [turbovec-companion.md](turbovec-companion.md) y [companions-notebooklm-datos.md](companions-notebooklm-datos.md) |
| [iglm/turbovec](https://github.com/iglm/turbovec) | Fork limpio del upstream turbovec para recibir actualizaciones sin ensuciarlo con mejoras de la casa | **Referencia / actualización**: las mejoras viven en el companion, no en el fork | Protocolo de actualización abajo; crédito upstream en [turbovec-companion.md](turbovec-companion.md) |
| [iglm/muse-xkit-companion](https://github.com/iglm/muse-xkit-companion) | Lectura de enlaces públicos de X sin cuenta: URL canonizada, enlace compartido vía FxEmbed y contenido tratado como dato no confiable | **Integrado como idea reimplementada** en la lectura web/social | `internal/web`, `internal/social`; detalle en [internet-social-cron.md](internet-social-cron.md) |
| [iglm/facebook-companion](https://github.com/iglm/facebook-companion) | Lectura de enlaces públicos de Facebook sin cuenta y uso de API oficial solo para la Página propia | **Integrado como idea reimplementada** en la lectura web/social | `internal/web`, `internal/social`; detalle en [internet-social-cron.md](internet-social-cron.md) |
| [iglm/gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) | Companion Go de GemBridge: delegación opcional, encargos con lease/heartbeat, entrega con evidencia y hashes, verificación mecánica, presupuesto duro con ledger y fallo cerrado | **Opcional**: Chase funciona completo sin GemBridge, sin servidor y sin Gemini | `internal/gembridge`, `internal/delegate`, `internal/budget`; contrato en [contrato-chase-gembridge.md](contrato-chase-gembridge.md) |
| [iglm/cerebro-muse-publico](https://github.com/iglm/cerebro-muse-publico) | Método público y bilingüe de continuidad: memoria por fragmentos, índice corto, productor ≠ verificador, evidencia antes de cerrar, reglas duras y transferencia de contexto sin degradación | **Método integrado** en memoria, planificación, verificación y `/context-transfer`; ningún dato privado | `internal/memory`, `internal/packer`, `internal/plan`, `internal/transfer`; detalle en [context-transfer.md](context-transfer.md) |
| [iglm/investigacion-cientifica-eficiente](https://github.com/iglm/investigacion-cientifica-eficiente) | Método de investigación: fuentes reales abiertas y leídas, citas verificables, fuerza de evidencia etiquetada, control de retractaciones y estilo de citación según destino/disciplina | **Método de referencia** para respuestas citadas e investigación; no es una dependencia del binario | Puerta de citas e internet citado en `internal/web`; la integración profunda sigue el inventario de repos del autor |
| Repos y sistemas propios del autor (creados por Lucas, no solo forks) | Herramientas, motores, companions y sistemas que el autor vaya creando o mejorando | **Inventario e integración por tandas**: primero se clasifica tecnología, licencia y encaje; luego se adapta a Go solo si refuerza la filosofía de Chase | Este mapa se actualiza cuando una integración se verifica en código; lo no verificado queda como referencia, no como promesa |

## Cómo se adapta una tecnología del autor a Chase

Que un repo sea del mismo autor no significa copiarlo entero. La
adaptación sigue siempre el mismo filtro:

1. **Herramientas locales primero.** Si la tarea se resuelve con Go
   determinista a 0 tokens, no se llama a ningún modelo ni servicio.
2. **Binario único.** Nada que exija runtime nativo, descarga de
   modelos o instaladores frágiles entra al binario. Si la tecnología
   original es Rust/Python/Node, se reimplementa el diseño medido en
   Go stdlib o queda como companion opcional fuera del binario.
3. **Dependencia solo si es propia, versionada y liviana.** Hoy la
   única dependencia Go es `lectura-web-universal`, del mismo autor y
   MIT. Todo lo demás es biblioteca estándar.
4. **Privacidad por construcción.** Corpus separados, secretos nunca
   embebidos ni registrados, claves solo por entorno/Keystore, estado
   atómico 0600 y fallo cerrado ante rutas o permisos dudosos.
5. **Opcional de verdad.** Servidor, GemBridge, Gemini, Telegram y
   WhatsApp son manos o canales opcionales. Quitarlos no amputa a
   Chase.
6. **Evidencia antes de anunciar.** Una tecnología se marca
   «integrada» solo con paquete, prueba o dependencia señalable en el
   repo. Si solo es idea o método, se dice así.

## Cuando el autor actualiza un companion, Chase se entera

Los companions del autor evolucionan en sus propios repos. Para que
Chase no quede desfasado ni copie a ciegas, el protocolo es:

1. El companion publica su mejora con documentación y prueba en su
   repo (ejemplo: `docs/CHASE.md` en `turbovec-companion`).
2. En Chase se revisa el cambio contra este mapa: qué mejora, qué
   licencia, qué rompe y si sigue cabiendo en Go/binario único.
3. Se adapta solo la parte que refuerza a Chase, con pruebas de
   regresión del caso real y documentación bilingüe ES/EN.
4. Se actualiza este mapa y la nota de versión correspondiente; el
   usuario lo recibe por `/update` con informe de mejoras.
5. Si la mejora no encaja (peso, licencia, dependencia nativa o
   gasto de tokens), queda registrada como referencia o companion
   opcional, con el porqué escrito. No se fuerza.

Así, actualizar un companion del autor alimenta a Chase sin convertirlo
en un monolito: cada repo sigue siendo dueño de su tecnología y Chase
toma la versión adaptada, probada y documentada.

## Créditos y licencias

- Chase y los repos propios citados son de **Lucas Mateo Tabares
  Franco**, licencia MIT salvo que un repo declare otra cosa.
- Cuando un companion del autor mejora un proyecto de terceros, el
  crédito upstream se conserva explícito y no se disfraza de propio:
  turbovec es de RyanCodrai (MIT), GemBridge es de mingzi206-gh (MIT)
  y muse-xkit es de Jonnyhlkw (MIT). El companion del autor aporta las
  mejoras de la casa sobre esa base.
- De proyectos sin licencia abierta solo se toman ideas públicas,
  nunca código ni texto. De licencias copyleft fuertes (AGPL/GPL) no
  se embebe código en Chase; como mucho, servicio externo opcional
  separado.
- La cosecha de ideas de agentes de terceros (Hermes, OpenClaw,
  OpenCode, Claude Code, PicoClaw, jcode y otros) está documentada
  aparte en [cosecha.md](cosecha.md), para no mezclarla con las
  tecnologías propias del autor de este mapa.

## Qué no entra, aunque sea del autor

- El cerebro privado, datos personales, datos de distrito, claves,
  tokens o cualquier secreto.
- Scraping con cookies/sesión, evasión de filtros o rutas que pongan
  en riesgo cuentas del dueño.
- Dependencias nativas o descargas que rompan Windows, Android,
  Termux o el binario único.
- Funciones que quemen tokens por diseño: historial completo en cada
  turno, skills siempre cargadas o modelo para lo que una herramienta
  local ya resuelve exacto.

Chase es, en resumen, la casa donde las tecnologías del autor se
encuentran ya adaptadas: lectura web universal, memoria semántica
turbovec-companion, companions sociales sin cuenta, delegación
opcional GemBridge y método público de continuidad e investigación,
todo cosido en Go liviano y verificable.
