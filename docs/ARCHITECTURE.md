# Arquitectura de Chase

[Español](ARCHITECTURE.md) · [English](ARCHITECTURE.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Guía modular de arquitectura. El detalle vivo sigue en
[arquitectura.md](arquitectura.md),
el mapa de integración de repos (en progreso) y
[tecnologias-del-autor.md](tecnologias-del-autor.md); esta página
es el mapa que los ordena y declara qué está probado.

## Principio: manos locales, boca escasa

Chase es un binario Go único (Go 1.23, biblioteca estándar) con
una sola dependencia propia,
[`lectura-web-universal`](https://github.com/iglm/lectura-web-universal).
La lógica determinista cuesta **0 tokens**; el modelo solo entra
cuando lo local no alcanza, con contexto recortado y presupuesto
duro por turno y por día.

## Capas

| Capa | Qué hace | Tokens |
|---|---|---|
| Router determinista (`internal/router`) | Clasifica la intención: hora, cálculo, memoria, estado, herramientas | 0 |
| Herramientas locales (`internal/tools`, `internal/localhands`) | Cálculo, conversiones, documentos, datos, archivos con permisos y confirmación | 0 |
| Memoria (`internal/memory`, `internal/semsearch`, `internal/graph`) | Cerebro Markdown, BM25 + semántico local (turbovec-companion reimplementado en Go), grafo de interconexiones | 0 |
| Planificación (`internal/plan`, `internal/goal`, `internal/missionqueue`) | Plan antes de ejecutar, pasos con evidencia, cola S/M/L | 0 |
| Investigación (`internal/research`) | Evidencia etiquetada, verificación de citas y retractaciones, puerta de citas | 0 en lo local |
| Modelo gestionado (`internal/model`) | Perfiles `tiny`/`frontier`, auxiliares por categoría, cadena de respaldo, ledger | Mínimos, medidos |
| Canales (`internal/desktop`, `internal/telegram`, `internal/whatsapp`, Android) | Mismo núcleo en terminal, escritorio, Android, Termux y bots opcionales | Según la tarea |
| Delegación opcional (`internal/delegate`, `internal/gembridge`) | Encargos a Gemini vía GemBridge con lease y verificación; Chase no depende de esto | Cuota del delegado |
| Finanzas seguras (`internal/binance`) | Binance Spot nativo, testnet y solo lectura por defecto, retiros bloqueados en código; entra en la próxima estable | 0 |

## Integración de tecnologías del autor

Chase reutiliza tecnologías de otros repositorios de
**Lucas Mateo Tabares Franco**, adaptadas a Go y a un solo
binario, con créditos explícitos:

- `lectura-web-universal`: única dependencia Go integrada.
- `turbovec-companion`: diseño medido reimplementado en Go puro
  en la memoria semántica (índice cuantizado, rerank exacto).
- Companions de lectura X/Facebook sin cuenta: idea integrada en
  lectura web/social, sin cookies.
- `gembridge-companion-go`: delegación opcional, nunca requisito.
- Cerebro público e investigación científica: método de
  continuidad e investigación, sin datos privados. El cerebro
  privado **no** entra en Chase ni en su documentación.
- Ola 1 del mapa de integración ya en código:
  `internal/research`, `internal/opsverify`,
  `internal/missionqueue` e `internal/recovery`.

Mapa canónico con estados (integrado / opcional / método /
en progreso) y licencias:
[tecnologias-del-autor.md](tecnologias-del-autor.md). El mapa de integración por olas se enlaza cuando entre en la versión estable.

## Seguridad por construcción

- Sin shell arbitrario, sin cookies de sesión, sin plugins
  descargables; anti-SSRF y allowlists que fallan cerrado.
- Estado atómico con permisos `0600`; secretos solo por entorno
  o Keystore de Android, nunca en el repo ni en el chat.
- Confirmación humana para acciones destructivas o
  consecuentes; papelera recuperable en vez de borrado.
- Sin filtros propios de temas: los límites propios son
  operativos (secretos, confirmación, anti-SSRF, shell
  encubierto); lo que el proveedor rechace se declara como
  decisión suya. Ver [sin-filtros-propios.md](sin-filtros-propios.md).

## Cómo extender Chase

1. Herramienta local nueva: paquete en `internal/` con pruebas,
   registro en el catálogo de `internal/tools` y ruta
   determinista en el router antes que cualquier modelo.
2. Proveedor nuevo: preset en `internal/model/providers.go` con
   URL base y variable de clave; la clave nunca se manda a otro
   host.
3. Conector/MCP/CLI: registro único en `internal/connectors`,
   visible en desktop, Android, Termux y Linux.
4. Todo cambio entra con `go vet ./...` y `go test ./...`
   verdes, documentación bilingüe ES/EN y nota de versión.

## Estado y veracidad

Versión en código: **0.19.6**. Lo que está en progreso se
etiqueta como tal y no se anuncia como disponible: motor
universal de trading (ver [TRADING.md](TRADING.md)) y canales
de donación pendientes de activar (ver README, «Apoya a Chase»).
Foto verificable completa: [ESTADO.md](ESTADO.md).
