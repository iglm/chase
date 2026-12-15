# Cosecha de companions propios para NotebookLM local y datos

[Español](companions-notebooklm-datos.md) · [English](companions-notebooklm-datos.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT · 2026-12-15

Revisión de los repos propios `iglm/turbovec-companion`,
`iglm/muse-xkit-companion`, `iglm/facebook-companion`,
`iglm/gembridge-companion-go`, `iglm/lectura-web-universal` y el
cerebro Muse (público MIT; el privado solo aporta método, nunca
datos) para fundir ideas en el NotebookLM local de Chase
(`internal/library`, BM25 con citas) y en su manejo de datos.

## Qué ya estaba fundido (verificado en el código)

| Origen | Ya en Chase | Dónde |
|---|---|---|
| lectura-web-universal (MIT propio) | Lector de enlaces metadatos-primero, anti-SSRF, sin cookies, muro de login declarado | `internal/web` importa `github.com/iglm/lectura-web-universal/lector` |
| muse-xkit-companion (MIT propio; upstream muse-xkit de Jonnyhlkw, MIT) | Enlace X compartido vía FxEmbed, URL canonizada, texto no confiable | `internal/web`, `internal/social` |
| facebook-companion (MIT propio) | Enlace Facebook público sin cuenta; API oficial solo para la Página propia | `internal/web`, `internal/social` |
| gembridge-companion-go (MIT propio; GemBridge de mingzi206-gh, MIT) | Delegación opcional, presupuesto duro con ledger, falla cerrado | `internal/gembridge`, `internal/budget`, `internal/delegate` |
| cerebro Muse (método) | Memoria por fragmentos, índice <10 KB, productor ≠ verificador | `internal/memory`, `internal/packer` |

## Qué se fundió en esta tanda: `internal/semsearch`

De **turbovec-companion** (MIT propio; turbovec upstream de
RyanCodrai, MIT), reimplementado en Go puro, solo biblioteca
estándar, cero dependencias nuevas:

1. **Embeddings hashing ES/EN deterministas** (unigramas + bigramas,
   pliegue de acentos, stopwords): 0 tokens, sin modelo ni servicio.
   Es léxico, fuerte en entidades/nombres propios; no promete
   sinónimos.
2. **Un corpus por índice, nunca mezclados** (libros / cerebro /
   distrito / datos), con la privacidad como propiedad del corpus:
   un corpus `privado` **rechaza embedders no locales** (falla
   cerrado) y nunca se empaqueta para publicar.
3. **Ingesta honesta**: chunks que parecen secreto se rechazan y se
   cuentan; columnas PII tabulares (nombre, cédula, teléfono,
   correo, dirección…) nunca se embeben — clave para datos del
   distrito y hojas de cálculo en la biblioteca.
4. **Fusión híbrida RRF** (reciprocal-rank fusion, k=60): fusionar
   el ranking BM25 de `internal/library` con el ranking hashing (y
   mañana con un embedder semántico local) en vez de confiar en uno
   solo. Medido en turbovec-companion: P@10 0,5043 híbrido frente a
   0,3814 (semántico) y 0,3643 (hashing) por separado.
5. **Sidecar de cita**: cada `Doc` lleva `ID` estable, `Source` y
   `Title`, para citar fuente + página/capítulo/hoja como ya hace
   la biblioteca.

Punto de integración (siguiente paso, sin tocar la biblioteca en
construcción): `Library.Search` devuelve su ranking BM25,
`semsearch.Corpus.Search` el suyo sobre los mismos chunks, y
`semsearch.RRFFuse` produce el orden final con las citas intactas.
Un enlace leído con lectura-web-universal puede entrar como `Doc`
con la URL canonizada como `Source`, marcado dato no confiable.

## Qué NO se copió, y por qué

- **turbovec (Rust/Python) y fastembed/ONNX**: licencia MIT, pero
  dependencia nativa + descarga de modelo rompen el binario único
  liviano y abren superficie de cadena de suministro. La interfaz
  `Embedder` deja la puerta a un modelo local futuro bajo la misma
  guarda de privacidad, sin embebido hoy.
- **Scraping con cookies/sesión** (las "piernas riesgosas" que
  xkit-companion apaga: Tor, Nitter, sindicación…): inseguro y
  contra las reglas de las plataformas. Solo enlace compartido,
  metadatos públicos y APIs oficiales.
- **Datos del cerebro privado / distrito**: solo se cosecha el
  método; ningún dato personal entra a Chase ni a este repo.
- **48 herramientas MCP de gembridge-companion-go**: Chase ya tiene
  delegación y presupuesto; copiar la cola completa lo volvería el
  agente pesado que nació para no ser.

Verificación: `go vet ./internal/semsearch/` y
`go test ./internal/semsearch/` en verde (acentos/entidad, corpus
privado contra embedder externo, rechazo de secretos/PII, RRF).
