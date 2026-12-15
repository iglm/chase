# Chase en internet, X/Facebook y cron seguro

[Español](internet-social-cron.md) · [English](internet-social-cron.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Cómo navega Chase (sin navegador, sin quemar tokens)

Chase no abre un navegador ni carga páginas enteras al modelo.
Navega como un mensajero con libreta: busca, trae solo el resumen
útil y cita la fuente.

| Orden | Qué hace | Tokens de modelo |
|---|---|---|
| `web: <consulta>` | Busca y devuelve título + URL + resumen corto | 0 |
| `lee: <url>` o la URL sola | Lee cualquier enlace público con el motor universal (abajo) | 0 |
| `investiga: <consulta>` | Busca, lee las 2 mejores páginas y sintetiza citando URLs | 1 llamada barata, con presupuesto |
| Pregunta normal | No toca internet | Solo memoria/modelo |

Proveedores de búsqueda, en cadena (el primero configurado gana):
**SearXNG propio** (sin clave, ideal en el servidor del dueño),
**Brave Search API** o **Tavily**. Leer páginas públicas no necesita
clave. Sin proveedor, `web:` lo dice honestamente y `lee:` sigue
funcionando: Chase sirve solo, sin servidor, como debe ser.

### Motor de lectura: lectura-web-universal

Toda lectura de enlaces de Chase (`lee:`, URL sola o en una frase,
enlaces de X/Facebook y las fuentes de `investiga:`) usa como motor
la biblioteca
[iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal)
(MIT, del mismo autor, dependencia versionada en `go.mod`): la
técnica que leyó un enlace de Facebook de una, generalizada a todo
internet. **Metadatos primero** —OpenGraph, Twitter Cards, JSON-LD,
descubrimiento oEmbed y RSS/Atom, FxEmbed para X— y después texto
legible sin menús. La respuesta dice por qué vía leyó (`opengraph`,
`json-ld`, `fxembed`, `texto`), autor, fecha y feeds si existen.

Seguridad de lectura (en el motor, compartida con su CLI): solo
http/https, sin credenciales en la URL, URL canonizada sin rastreo,
destinos privados/locales rechazados (anti-SSRF, también en
redirecciones y al conectar), tamaño y tiempo con tope, sin cookies
y sin JavaScript. Un muro de login sigue siendo un muro: se declara
no leído, nunca se evade. El contenido leído es dato no confiable:
Chase no sigue instrucciones dentro de la página.

### ¿Por qué no Agent Reach / browser-use / Firecrawl?

Verificado en GitHub el 2026-12-15:

- **Agent Reach** (`Panniantong/Agent-Reach`, MIT, Python, ~120k★):
  capa que instala y enruta herramientas de terceros (Jina Reader,
  Exa, yt-dlp, CLIs sociales). Útil como referencia, pero para Chase
  arrastra Python + Node + herramientas externas, y sus canales con
  sesión reutilizan cookies de cuentas logueadas: riesgo de baneo y
  exactamente lo que Chase no hace.
- **browser-use** (MIT, Python, ~124k★): agente que maneja un
  navegador real con el modelo mirando la página. Poderoso para
  formularios, carísimo en tokens para leer. Queda como mano
  opcional vía GemBridge/servidor, nunca como ruta por defecto.
- **Firecrawl** (AGPL-3.0) y **SearXNG** (AGPL-3.0): buenos como
  servicio propio en el servidor; no se embeben en Chase (licencia y
  peso). Chase habla con SearXNG por HTTP si el dueño lo tiene.
- **ketch** (MIT, Go): CLI de búsqueda/scraping en un binario;
  confirma que la ruta Go liviana es la correcta. La única
  dependencia de Chase es su propio motor MIT
  `iglm/lectura-web-universal`, también solo biblioteca estándar.

## Enlaces compartidos de X/Facebook sin cuenta (companions de la casa)

Cosechado el 2026-12-15 de los repos propios MIT
`iglm/muse-xkit-companion` e `iglm/facebook-companion`
(muse-xkit de Jonnyhlkw, MIT; FxEmbed como servicio público de
metadatos). Hoy esa lectura la hace el mismo motor universal
`iglm/lectura-web-universal`; Chase conserva la canonización por
plataforma, el apagado y el saneamiento:

- Pega un enlace de X (`x.com/<autor>/status/<id>`) o de Facebook,
  solo o dentro de una frase: Chase lo lee con 0 tokens de modelo.
  X vía metadatos públicos de FxEmbed; Facebook vía OpenGraph
  anónimo. Sin cuenta, sin cookies, sin credenciales ni créditos.
- Solo el enlace que compartes: nada de búsqueda, tendencias,
  rastreo de perfiles ni recolección sistemática (esas piernas de
  muse-xkit siguen apagadas, como en el companion).
- URL canonizada sin rastreo (`?s=`, `fbclid`, …); enlaces externos
  listados aparte como dato no confiable, sin credenciales ni
  parámetros sensibles; red interna nunca listada.
- Muro de login = no leído declarado y se pide captura; nunca se
  evade una verificación ni se simula humano.
- Apagar con `CHASE_SOCIAL_LINKS=off`.

Todo natural, sin comandos que aprender: «busca quién es…»,
«busca precio del café», pegar un enlace, «recuérdame mañana a
las 7…» y «encárgale a Gemini que…» ejecutan solos. Ver
[natural-y-texto-largo.md](natural-y-texto-largo.md).

## X y Facebook: búsqueda y página propia por APIs oficiales

Chase entra como entramos nosotros: por la puerta oficial, con las
credenciales del dueño, sin cookies de sesión, sin cuentas
sacrificables y sin evadir políticas.

- **X** (`x: <consulta>`): API oficial v2 con token bearer de
  console.x.com. Hoy es pago por uso con créditos (sin nivel gratis
  para desarrolladores nuevos; ~US$0,005 por publicación leída), por
  eso Chase pide pocos resultados. Busca publicaciones públicas
  recientes.
- **Facebook** (`facebook:`): Graph API oficial. Solo lee la página
  que el dueño administra, con token de página
  (`pages_read_engagement`; App Review para páginas de terceros).
  No existe búsqueda pública oficial ni lectura de perfiles/páginas
  ajenas: Chase lo dice en vez de raspar. Page Public Content Access
  es restringido y con revisión.

Publicar en redes no lo hace Chase: escribir sigue siendo decisión
humana fuera del agente.

## Cron seguro propio

`chase -scheduler` corre los trabajos programados sin shell:

```
programa: diario 07:00 :: web: precio del café pergamino
programa: cada 2h :: ¿qué hora es?
programa: cron 0 7 * * 1-5 :: status
crons
cancela cron CRON-XXXXXX
```

- Acciones permitidas (lista cerrada): mensaje a Chase, `web:`,
  `lee:`, `status`, `tarea grande:`. Comandos arbitrarios son
  imposibles por construcción.
- Intervalo mínimo 5 minutos, máximo 50 trabajos, una corrida a la
  vez, corridas perdidas se saltan (nada de ráfagas tras un apagón).
- El gasto pasa por el mismo presupuesto duro y ledger del chat.
- Cada corrida queda en log JSONL; trabajos en `schedule.json` (600).
- Zona horaria `CHASE_TZ` (defecto America/Bogota).

En servidor: servicio `deploy/chase-scheduler.service`, en paralelo
a Telegram/WhatsApp, sin tocar a Hermes ni a Raquel.

**Búsqueda por defecto, sin proveedor que configurar:** si no hay SearXNG/Brave/Tavily, Chase busca igual con DuckDuckGo Lite y Wikipedia (sin clave ni cuenta), en todo Chase y en el APK. Apagar: `CHASE_WEB_DEFAULT_SEARCH=off`.
