# Tanda 2 — tramo núcleo (Productor B)

Go stdlib (`package nucleo`, go.mod propio) + JS/CSS en `web/`. Sin push,
sin claves reales, sin gasto. Estado honesto: núcleo probado ≠ cableado
a la UI/agente real; eso lo integra el coordinador.

Pruebas: `node --test web/nucleo.test.mjs` → 5/5 en verde (Node v24.22.1).
`go test` NO corrido: no hay toolchain Go en esta VM (verificado, `go`
ausente en PATH y /usr/local, /opt, ~). Tests Go escritos en
`nucleo_test.go` (5 funciones) para correr donde haya Go.

| Idea | Qué quedó | Falta / límite |
|---|---|---|
| 61 | `boveda.go`: AES-256-GCM por fragmentos de 64 KiB, PBKDF2-HMAC-SHA256 210k, desbloqueo con verificador, `LeerFragmento` sin descifrar el resto, export/import solo cifrado, bloqueo borra clave | Cablear a memorias/audios reales y UI de frase |
| 67 | `sandbox.go`: firma Ed25519 verificable sobre manifiesto canónico + SHA256 payload, permisos cerrados, riesgo alto exige confirmación por pieza, límites CPU/RAM/red, `ResolverDentro` anti-`../` | Ejecutor aislado real (proceso/contenedor) y clave de autor de Lucas |
| 2 | `motores.go` STT: interfaz + registro + elección offline/verificado/RAM/idioma; sin motor verificado, error declarado | Motor/modelo real descargado y verificado en equipo (palabra de Lucas) |
| 4 | TTS: misma regla de registro/elección + `TrocearTTS` por frases | Motor TTS local real y prueba <3 s |
| 6 | Banco etiquetado: formato con fuente/consentimiento/SHA256, validación, mínimo por clase, split estratificado determinista, métricas/confusión | Recolectar banco real y entrenar clasificador |
| 28 | Dron: importación CSV/JSON validada, interfaz `Contador`, conteo manual declarado, dedupe por radio (haversine) | Dron real y detector de visión |
| D11/D55 | `desktop.go` SSE token a token con Flush por token, evento fin/error, `primer_texto_ms` y meta <2 s; JS `chatStreaming` con AbortController y medición | Cablear generador del agente real a `/api/chat` y medir en equipo |
| D83 | Modo ligero explícito ≤4 GB (contexto/concurrencia/animaciones/miniaturas) + `Medir` heap/sys/goroutines/arranque con presupuesto 256 MB | Medición declarada en equipo 4 GB real |
| D96 | Reduced-motion (media query + clase), letra grande 1.0–2.0, contraste alto, focus-visible, ratio WCAG; CSS+JS espejo | Prueba con lector de pantalla real |
| D97 | Interfaz `Llavero` + descriptor por plataforma (Secret Service/Keychain/Credential Manager, secreto por stdin nunca argv) + memoria solo-pruebas declarada | Implementación real por SO; claves las pone Lucas |
| D17 | Mini-apps: manifiesto validado (sin riesgo alto), iframe `sandbox="allow-scripts"` sin same-origin, ejemplo fertilizante calculado | Panel que las monte y catálogo |
| D31 | Cita web verificable: URL http/https, selección obligatoria, SHA256, formato con fecha | Navegador/captura en desktop |
| D34 | Diff LCS línea a línea, aplicar/revertir comprobados, HTML escapado | UI con botones aceptar/revertir y pruebas del repo |
| D36 | Difuminado box-blur por rectángulos sobre copia; fuera del rectángulo no toca píxeles | Captura de pantalla del SO y OCR |
| D37 | Permisos finos app/carpeta/sitio: gana el más específico, empate/vencida/sin regla = denegar | UI de gestión y cableado a herramientas |
| D39 | Simulación previa correo/calendario/nube: efectos declarados, antes/después sobre copia, `ejecutado:false` siempre, bloqueos | Conectores reales tras la simulación aprobada |

Archivos: `boveda.go`, `sandbox.go`, `motores.go`, `desktop.go`,
`miniapps.go`, `nucleo_test.go`, `web/nucleo.js`, `web/nucleo.css`,
`web/nucleo.test.mjs`.
