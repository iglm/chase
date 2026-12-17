# Matriz de canales y paridad

[Español](matriz-canales.md) · [English](matriz-canales.en.md)

Todos los canales hablan con el mismo agente (`AnswerInSession`):
lo que cambia es la puerta, no el cerebro. La paridad prometida
se prueba con **la misma batería** (`internal/canal.Bateria`,
6 casos: saludo, cálculo local, hilo por sesión, aislamiento
entre sesiones, «no sé» de memoria y ayuda a 0 tokens) corriendo
contra tres superficies en CI:

| Superficie | Prueba | Cómo entra la batería |
|---|---|---|
| API OpenAI-compatible | `TestParidadAPI` (`internal/desktop`) | `POST /v1/chat/completions` con Bearer y sesión por `user` |
| CLI agente | `TestParidadCLI` (`cmd/chase`) | JSON Lines de `chase agent`, sesión por línea |
| Canal simulado | `TestParidadCanalSimulado` (`internal/canal`) | En proceso, con allowlist, dedup, reenviado cercado y troceo |

Telegram y WhatsApp reales no corren en CI (cuentas y red de por
medio): su semántica de canal —allowlist antes de gastar tokens,
dedup/replay, reenviado como dato no confiable, sesión por
remitente, troceo— es la que el canal simulado reproduce y
prueba. La prueba viva de cada canal sigue siendo con la cuenta
real; esta matriz no la finge.

## Matriz

| Canal | Entrada | Sesión | Quién entra | Voz/adjuntos | Salida | Diferencias a propósito |
|---|---|---|---|---|---|---|
| Terminal (`chase`) | Texto interactivo o prompt por stdin/args | `terminal:local` | Quien tiene la terminal | — | Texto + ruta/tokens en stderr | `salir` cierra; un prompt por stdin entra completo, sin corte por línea |
| CLI agente (`chase agent`) | JSON Lines stdin (o línea plana) | `cli:<session>` por línea | Quien lanza el proceso | — | Una línea JSON por turno (`reply/route/input/output/session` o `error`) | Un error de línea no mata el loop; stdout solo JSON |
| API (`chase api`) | `POST /v1/chat/completions`, `GET /v1/models` | `api:<user/session/X-Chase-Session>` | Bearer `CHASE_AGENT_API_TOKEN`; sin token, solo loopback | — | Forma OpenAI (`choices/usage`) + `chase_route/chase_session`; SSE si `stream` | Modelo estricto (`chase`, `chase-strong`); el stream es transporte, la respuesta se verifica completa antes de enviar |
| Desktop (`chase desktop`) | UI web en loopback con token | Principal + chats paralelos | Token de la UI, solo loopback | Foto en el chat | JSON `text/route/input/output` | Los canales (Telegram/WhatsApp/API) se ven, no se responden desde desktop: nadie suplanta otro canal |
| Telegram | Bot (polling) | `telegram:<chat>`; grupo con alcance separado | Allowlist + emparejamiento; comandos de dueño solo del dueño | Voz, audio, documento, foto con caption | Mensajes troceados al límite de Telegram, vía filita | Grupos apagados por defecto y con cuatro candados; `/api` jamás en grupo ni a no-dueños; reenviado cercado como dato |
| WhatsApp | Webhook (Cloud API o Evolution) | `whatsapp:<número>` | Allowlist de números + firma del webhook (falla cerrado sin secreto) | Nota de voz | Mensajes troceados, vía filita | Ventana anti-replay y dedup antes de gastar tokens; reenviado cercado como dato |
| Simulado (`internal/canal`) | En proceso (`Recibir`) | `simulado:<remitente>` | Allowlist en memoria (vacía = nadie) | — | Trozos al límite configurado (4096 por defecto) | Solo para pruebas de paridad y frenos; no es un canal de usuario |

## Contrato común (lo que la batería garantiza)

- El mismo mensaje determinista responde lo mismo en API, CLI y
  simulado: saludo, cálculo local a 0 tokens y ayuda.
- El hilo es por sesión en todos: «¿de qué hablamos?» recuerda
  en la misma sesión y no filtra a otra.
- Un dato personal sin memoria de primera mano responde «no sé»
  en todos; ningún canal lo busca en la web ni lo inventa.
- Los errores de formato son del canal (JSON inválido, modelo
  inválido, línea rota) y no tumban el agente ni las demás
  sesiones.

## Memoria y procedencia (frente 4)

- `Search` devuelve solo memoria de primera mano (cerebro y
  notas del dueño), cada fragmento con su procedencia
  (`cerebro`, `nota-del-dueno`, `skill-del-dueno`) visible en el
  prompt citado.
- Un hecho externo marcado (`[externo]`, `procedencia: externo…`,
  carpeta `cuarentena/` o `importado/`, reenvío) queda en
  cuarentena: no entra en `Search` ni en el índice semántico.
  Si es lo único que hay, Chase lo declara como externo sin
  confirmar y no lo cita como hecho.
- El banco `TestBancoRecall5` mide recall@5 sobre 24 hechos con
  distractores (compuerta ≥ 0,92); el número real se imprime en
  cada corrida.
