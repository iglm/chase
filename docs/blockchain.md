# Blockchain en Chase: qué encaja, qué aporta y qué se rechaza

[English version](blockchain.en.md)

> **Veredicto en una frase:** de la tecnología blockchain, a Chase le sirve
> la **confianza verificable sin intermediario** —identidad firmada, cadena
> de hashes, anclaje público de raíces, pagos máquina a máquina y registro
> de agentes— y no le sirve la especulación: **sin token propio, sin NFT,
> sin datos personales en cadena y sin depender de ninguna red para
> funcionar**.

Chase nació para gastar casi nada y funcionar en equipos humildes, sin
servidor obligatorio. Cualquier pieza blockchain que entre tiene que pasar
esa misma puerta: gratis o casi gratis, apagada por defecto si toca la red,
sin custodia de plata ajena y con licencia que permita monetizar mañana
(ver [licencias-monetizacion.md](licencias-monetizacion.md)).

## El ejemplo de finca

Piensa en el libro de cuentas de la finca. Hoy una hoja se puede arrancar
y nadie nota nada. Con una **cadena de hashes**, cada renglón lleva la
huella (SHA-256) del renglón anterior: si alguien borra o cambia un
renglón viejo, todas las huellas siguientes dejan de cuadrar y el fraude
se ve al verificar. Eso no necesita blockchain ni internet: es matemática
local, a 0 tokens.

La blockchain aporta una sola cosa extra: **un testigo que nadie controla**.
De vez en cuando se toma la huella resumen de todo el libro (la raíz
Merkle) y se ancla en Bitcoin gratis con OpenTimestamps: miles de huellas
viajan en una sola transacción, así que cuesta cero y no hace falta
billetera ni gas. Después, ni el dueño del disco puede reescribir el libro
sin que se note, porque la huella vieja ya quedó en un bloque público.
Solo viaja una huella de 32 bytes con sal: **nunca el contenido, nunca
datos personales**.

## Qué se adopta, qué se experimenta y qué se rechaza

| Pieza | Veredicto | Para qué sirve en Chase | Costo |
|---|---|---|---|
| Cadena de hashes firmada (`internal/chainlog`) | ✅ Adoptar | Ledger de misiones, presupuesto y auditoría a prueba de edición/borrado silencioso; recibos de trabajo de subagentes y votos del swarm firmados | 0, local, offline |
| Identidad `did:key` Ed25519 | ✅ Adoptar | Cada instancia de Chase firma su trabajo con una identidad que se verifica sin servidor ni registro; base de recibos y reputación | 0, biblioteca estándar de Go |
| Anclaje OpenTimestamps en Bitcoin | ✅ Adoptar, opt-in | Testigo público y gratuito de la raíz del ledger, de un manuscrito o de una release; prueba de existencia en una fecha | Gratis, sin cuenta ni billetera |
| Tarjeta de agente ERC-8004 | ✅ Adoptar la tarjeta; registro en cadena después | Descubrimiento entre agentes: quién es Chase, qué servicios ofrece (MCP/A2A/web) y qué confianza soporta | Tarjeta gratis; registrar en cadena cuesta gas y exige aprobación del dueño |
| Pagos x402 (HTTP 402 + stablecoin) | 🧪 Experimentar con política | Que Chase pague centavos por un dato o una API sin abrir cuenta ni suscripción, y que un Chase de cliente cobre por petición | Micropagos reales: solo con techo preaprobado y confirmación |
| Reputación/validación ERC-8004 | 🧪 Experimentar | Señales públicas de clientes y validadores sobre un agente; útil cuando haya agentes gestionados para clientes | Gas por señal; riesgo Sybil, estándar aún en borrador |
| Procedencia C2PA + anclaje | 🧪 Experimentar | Manifiesto firmado dentro de libros/videos + huella anclada fuera: autoría y fecha sin depender de una plataforma | 0 con OpenTimestamps |
| Sigstore/Rekor para releases | 🧪 Experimentar | Transparencia de firma de instaladores, encima de los `SHA256SUMS` actuales | Gratis (infraestructura pública OpenSSF) |
| Token propio de Chase | ❌ Rechazar | No aporta función; aporta riesgo legal, especulación y distracción | — |
| NFT de libros o de identidad | ❌ Rechazar | La autoría se prueba con hash + firma + DOI/Zenodo; el NFT no prueba derechos y encarece | — |
| Inferencia descentralizada (Bittensor/Akash y similares) | ❌ Rechazar por ahora | Más latencia, sin SLA y calidad irregular frente a API barata o modelo local propio; contradice el norte de eficiencia | — |
| Memoria, datos personales o de campo en cadena | ❌ Rechazar siempre | Lo público es permanente: jamás nombres, fincas, códigos internos ni conversaciones en una cadena | — |
| Custodia/escrow con contratos inteligentes | ❌ Rechazar por ahora | Custodiar plata de clientes exige revisión legal y de seguridad que hoy no se justifica | — |
| DAO/gobernanza por token | ❌ Rechazar | Chase tiene dueño y criterio; no necesita votación de especuladores | — |

## Cómo encaja en cada parte del sistema

```mermaid
flowchart LR
    subgraph Local["En tu equipo, offline, 0 tokens"]
        ID[Identidad did:key<br/>Ed25519] --> LOG[Cadena de hashes<br/>misiones · presupuesto · auditoría]
        SW[Swarm y subagentes] -->|recibos firmados| LOG
        PL[Plásmidos/habilidades] -->|hash + firma| LOG
        LOG --> ROOT[Raíz Merkle]
    end
    ROOT -->|solo huella con sal, opt-in| OTS[OpenTimestamps<br/>anclaje en Bitcoin, gratis]
    ID --> CARD[Tarjeta ERC-8004<br/>descubrimiento entre agentes]
    CARD -.->|registro futuro, con aprobación| REG[Registro en cadena<br/>identidad · reputación]
    X[x402: oferta HTTP 402] --> POL[Política de gasto<br/>techo + confirmación]
    POL -.->|nunca paga solo| PAY[Pago stablecoin<br/>con recibo en la cadena]
```

- **Ledger y misiones:** cada misión cerrada, gasto de presupuesto y
  acción consecuente deja un renglón firmado. Verificar la cadena es
  local y detecta edición, borrado y reordenamiento.
- **Swarm y subagentes:** cada subagente entrega un recibo firmado
  (tarea, hash del resultado, rol). El quorum bacteriano ya vota; ahora
  el voto queda con prueba de quién dijo qué, y eso alimenta reputación
  sin inventar un token.
- **Diseño bacteriano:** un plásmido (habilidad que viaja entre Chase)
  viaja con hash y firma del emisor: si alguien cambia la habilidad por
  el camino, la firma deja de cuadrar. Es la defensa contra el
  *rug pull* de habilidades y conectores.
- **Libros y obra:** huella del manuscrito anclada con OpenTimestamps +
  DOI en Zenodo + firma del autor. Complementa, no reemplaza, el registro
  legal (DNDA/ISBN cuando el autor lo decida). La cadena prueba que ese
  archivo exacto existía en esa fecha; no prueba por sí sola la autoría
  legal ni la verdad del contenido.
- **Releases:** la raíz de los `SHA256SUMS` de cada versión se puede
  anclar igual, y Sigstore/Rekor puede registrar la firma de los
  instaladores en un log de transparencia público.
- **Donaciones:** ya existen canales cripto publicados por decisión del
  autor. Blockchain aquí no cambia nada: solo se documenta y se declara
  como corresponde (ver nota Colombia abajo).
- **Agentes gestionados para clientes (futuro):** tarjeta ERC-8004 para
  que un cliente descubra y evalúe el agente, recibos firmados de cada
  trabajo y, solo con revisión legal, cobro por petición con x402.
- **Trabajo de campo y trazabilidad:** la huella de un lote o de un
  documento de entrega puede anclarse para probar fecha e integridad
  **sin publicar ningún dato**: ni nombres, ni fincas, ni códigos
  internos salen del equipo. La huella con sal no revela el contenido.

## Lo que ya quedó construido y probado

Paquete `internal/chainlog`, solo biblioteca estándar de Go, cero
dependencias nuevas:

- Identidad Ed25519 con `did:key` que se resuelve sin red.
- Cadena JSONL firmada: verificar detecta edición, borrado,
  reordenamiento y firma falsificada; abrir una cadena alterada falla en
  voz alta en vez de seguirla.
- Raíz Merkle y pruebas de inclusión: probar un renglón sin revelar los
  demás.
- Cliente OpenTimestamps: envía solo el digest de 32 bytes a los
  calendarios públicos gratuitos y guarda las pruebas parciales.
- Tarjeta de agente ERC-8004 generada desde la identidad.
- Parser de ofertas x402 + política de gasto: la política en cero
  **nunca paga**; todo vuelve para confirmación del dueño, como cualquier
  acción consecuente en Chase.

Estado honesto: el paquete está probado como biblioteca y viaja en la
próxima release conjunta con instaladores regenerados; todavía no está
cableado en el flujo diario de misiones ni ancla nada por su cuenta.
Nada de esto gasta plata, mueve fondos ni publica datos.

## Riesgos y límites, sin maquillaje

- **La cadena prueba integridad y fecha, no verdad.** Un dato falso
  registrado sigue siendo falso (el problema del oráculo). Por eso la
  verificación contra la fuente sigue mandando.
- **Clave perdida = identidad perdida.** La semilla Ed25519 se guarda
  como una clave API: archivo 0600, respaldo del dueño, nunca en GitHub
  ni en el chat.
- **Lo anclado es permanente.** Solo huellas con sal; jamás contenido ni
  datos personales. Ni siquiera un hash sin sal de un dato adivinable.
- **ERC-8004 es un borrador joven.** La tarjeta es útil ya; el registro
  en cadena espera a que el estándar se asiente y a una decisión expresa
  del dueño, porque cuesta gas y la reputación abierta sufre ataques
  Sybil (cuentas falsas inflándose entre sí).
- **x402 mueve plata de verdad.** Techo por petición, redes permitidas,
  confirmación sobre el umbral y recibo firmado de cada pago. Sin
  política preaprobada, Chase pregunta siempre.
- **Colombia:** los criptoactivos no son moneda de curso legal; la DIAN
  los trata como activos intangibles que forman parte del patrimonio y
  cuya venta puede generar renta o ganancia ocasional según el tiempo de
  tenencia. Recibir donaciones o pagos en stablecoin se declara como
  cualquier ingreso. Esto es información general, no asesoría tributaria.

## Hoja de ruta con puertas

1. **Fase 0 (hecha):** biblioteca probada + esta documentación.
2. **Fase 1:** cablear la cadena al ledger real de misiones/presupuesto
   en la release conjunta; comando en lenguaje natural «verifica mi
   cadena» a 0 tokens; anclaje manual opt-in «ancla mi cadena».
3. **Fase 2:** recibos firmados de subagentes/swarm y plásmidos firmados;
   tarjeta ERC-8004 servida desde la vitrina; anclaje de manuscritos y
   de raíces de release.
4. **Fase 3 (solo con adopción y revisión legal):** registro ERC-8004 en
   cadena, reputación pública y cobro/pago x402 para agentes de
   clientes. Puerta: uso real demostrado, no entusiasmo.

Métricas que mandan: costo por anclaje (meta: 0), tiempo de verificación
local, cero datos personales fuera del equipo y cero pagos sin
confirmación fuera del sobre preaprobado.

## Fuentes consultadas (2026-12-16)

- ERC-8004 Trustless Agents, borrador y tres registros:
  https://eips-wg.github.io/EIPs/8004/ ·
  https://www.alchemy.com/overviews/erc-8004
- x402, protocolo abierto Apache-2.0 de micropagos HTTP:
  https://rnwy.com/learn/what-is-x402 ·
  https://www.spark.money/research/x402-protocol-ai-agent-payments
- OpenTimestamps, anclaje gratuito en Bitcoin:
  https://www.spark.money/tools/bitcoin-timestamp-server-explained ·
  https://research.dnzn.dev/technology/anchoring/
- Logs de transparencia frente a blockchain (Sigstore/Rekor, CT):
  https://www.findas.org/blogs/articles/the-role-of-blockchain-in-cybersecurity ·
  https://agledger.ai/tamper-evident-logging/
- Identidad DID y credenciales verificables W3C:
  https://www.bitatlas.com/blog/agent-identity-blockchain-did-standards
- Procedencia C2PA y su relación con DLT/NFT:
  https://spec.c2pa.org/specifications/specifications/1.2/guidance/_attachments/Guidance.pdf
- Inferencia descentralizada, costos y confiabilidad:
  https://www.misar.blog/@synor/articles/what-is-decentralized-ai
- Colombia/DIAN, tratamiento tributario de criptoactivos:
  https://cryptonizate.com/impuestos/declarar-criptomonedas-dian-colombia/ ·
  https://ligalabogados.com/es/criptoactivos-declarar-renta-patrimonio-colombia
