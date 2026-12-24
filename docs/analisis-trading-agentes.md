# Trading con agentes para Chase: TradingAgents y AutoHedge verificados

Fecha: 2026-12-24. Misión M-415. Autor de la cosecha: Lucas Mateo Tabares Franco.

## Veredicto en una frase

Sí se mete a Chase, pero como **investigación financiera y riesgo en papel**, nunca como ejecución autónoma con dinero real: TradingAgents hoy es una terminal de investigación seria y cosechable, y de AutoHedge se cosecha la tubería de agentes con veto de riesgo, rechazando su ejecución en Solana con llave privada de billetera.

## Verificación en la fuente (API de GitHub, 2026-12-24)

### TauricResearch/TradingAgents — verificado, existe tal cual

- https://github.com/TauricResearch/TradingAgents — 127.202 estrellas, 24.242 forks, 186 asuntos abiertos, creado 2024-12-28, último empuje 2026-12-23.
- Licencia **Apache-2.0** verificada en el archivo LICENSE y en la API: cosecha con crédito reimplementando en Go propio es legal y amplia. Las fuentes de la casa traen además licencias OFL separadas en `licenses/`, que no tocamos.
- Hoy no es el marco Python del artículo arXiv:2412.20138: es una terminal TypeScript de investigación (283 archivos, 8,5 MB, `src/` con cli/tools/data/compute/engine/agents/contracts), versión v1.0.4 publicada 2026-12-23 con binarios y SHA256SUMS, 9 flujos de CI. No se encontraron archivos de prueba en el árbol; la verificación visible es build, typecheck, lint y smoke.
- Lo que hace de verdad: el agente principal planea la investigación, lee datos con herramientas, calcula con herramientas de cómputo y delega en agentes especialistas en contexto propio (Equity, Macro, Quant, Risk), con skills en Markdown (snapshot de empresa, DCF, valoración relativa, escenarios, revisión de cartera, evaluación de riesgo, revisión de tesis). Cada cifra de la respuesta lleva su fuente y lista numerada de fuentes. Modo plan con Shift+Tab. Proveedores: Tauric, OpenAI, Anthropic, Google, DeepSeek, OpenRouter, vLLM/Ollama locales.
- No ejecuta operaciones: es investigación. Eso encaja exacto con Chase seguro.

### AutoHedge — el repositorio real es The-Swarm-Corporation/AutoHedge

- La búsqueda por nombre devolvió 42 resultados; el real y grande es https://github.com/The-Swarm-Corporation/AutoHedge — 6.827 estrellas, 994 forks, Python, licencia **MIT** verificada.
- Tubería Director → Quant → Risk Manager → Execution, con agentes de sentimiento, prompts largos y herramientas Jupiter/Polygon/Yahoo/Exa. Último empuje de código 2026-05-11; los flujos recientes visibles son el de asuntos viejos fallando a diario.
- Señales de fragilidad verificadas: 58 archivos pero 37 MB porque trae dos CSV de registro de operaciones de 30 MB y 6,8 MB dentro del repo; 21 flujos de CI para 17 archivos Python y sin archivos de prueba en el árbol; el README enlaza `CONTRIBUTING.md`, que no existe (404 verificado).
- Lo peligroso: promete fondo autónomo que opera en Solana y pide `WALLET_PRIVATE_KEY`. Eso se rechaza completo para Chase: ninguna llave de billetera, ninguna ejecución real, ninguna promesa de rentabilidad.

## Cosecha aplicada a Chase (conceptos reimplementados en Go puro)

Prototipo probado en esta carpeta (`trading.go`, `trading_test.go`): `go vet` limpio y `go test -race` en verde con 4 pruebas.

1. **Agentes especialistas con contexto propio** (de TradingAgents): equity, macro, quant y riesgo como roles separados; el de riesgo puede vetar y no lo aprueba quien propone la tesis.
2. **Cada cifra con su fuente** (de TradingAgents): una tesis sin fuentes se rechaza por código; sin invalidación y sin fecha de revisión también.
3. **Riesgo calculado, no opinado** (de ambos): volatilidad anual y de 20 sesiones, drawdown máximo y si recuperó, VaR y ES históricos de un día al 95 %, Sortino y beta contra benchmark, declarando la ventana porque lo histórico describe, no pronostica.
4. **Tamaño de posición con doble tope** (de AutoHedge, endurecido): riesgo por operación y tope por posición, sin margen ni apalancamiento; veto automático si volatilidad o drawdown superan límites; interruptor de emergencia.
5. **Solo papel por construcción**: `DineroReal=true` se rechaza siempre, falta de aprobación humana por pieza se rechaza, sin efectivo en papel no hay orden. Diario de tesis con invalidación para revisar después si el agente acertó o se engañó.
6. **Skills de investigación en Markdown** para la próxima versión: snapshot, DCF, escenarios, revisión de cartera y de tesis, en español y con fuentes, siguiendo el patrón de specs sin copiar su texto.
7. **Modo plan antes de investigar** y exportación de informe, que Chase ya conoce de otras cosechas.

## Rechazado con motivo

- Ejecución autónoma en Solana/Coinbase y llave privada de billetera: dinero real sin freno humano, fuera de Chase.
- Promesas de fondo autónomo rentable: sin evidencia verificable de resultados; el registro CSV del repo no es auditoría.
- Copiar prompts o texto de cualquiera de los dos: se reimplementa en palabras propias aunque la licencia lo permitiera, para que Chase hable español de finca y no herede sesgos.
- Datos de mercado sin fuente ni fecha: toda cifra entra con origen y ventana.

## Pull request

Fricción real verificada en AutoHedge: el README enlaza `CONTRIBUTING.md` y el archivo no existe. Se prepara pull request mínimo añadiendo esa guía con los pasos que el propio README ya describe. En TradingAgents no apareció fricción propia verificada en esta vuelta, así que no se manda pull request de relleno.

## Límites honestos

No se ejecutó código de ninguno de los dos ni se instalaron paquetes; "real" significa código, licencias, versiones y CI que lo sostienen. Esta vuelta no tocó el código de Chase, así que no hay versión nueva: el módulo entra en la próxima versión con instaladores completos, datos de mercado con fuente verificada y medición en equipo real. Nada de esto es recomendación de inversión.
