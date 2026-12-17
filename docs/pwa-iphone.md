# Chase en el iPhone como PWA (pantalla de inicio, sin tienda)

[Español](pwa-iphone.md) · [English](pwa-iphone.en.md)

Chase Desktop es una **PWA**: se instala en la pantalla de inicio
del iPhone desde Safari, sin App Store, sin cuenta y sin APK/IPA.
El manifest, el service worker y el icono salen del mismo
binario de Chase; no hay CDN ni servidor de terceros.

## Cómo se instala

1. Deja Chase corriendo donde vive (tu PC o servidor) de forma
   alcanzable desde el iPhone. La vía recomendada es HTTPS con
   tu red privada, por ejemplo Tailscale Serve apuntando al
   puerto de Chase, o tu propio proxy HTTPS. Escuchar fuera de
   loopback exige token de API:

   ```bash
   CHASE_AGENT_API_TOKEN=<tu-token> CHASE_API_ADDR=0.0.0.0:8765 \
   CHASE_DESKTOP_ALLOW_HOSTS=<tu-host.tailnet-o-proxy> chase api
   ```

   Al arrancar fuera de loopback, Chase imprime en tu terminal
   la URL `Desktop/PWA (iPhone)` con su token. **Esa URL es una
   llave: no la compartas** ni la pegues en chats.

2. Abre esa URL en **Safari** del iPhone (debe ser Safari; en
   iOS los demás navegadores no instalan PWA).
3. Toca **Compartir → Añadir a pantalla de inicio → Añadir**.
4. Queda el icono **Chase** como una app más: abre directo al
   chat, a pantalla completa, sin barra de Safari.

## Qué hace y qué no hace el service worker

- Cachea **solo el icono**. La página lleva tu token embebido y
  el chat es en vivo: nada de eso se cachea jamás.
- Si Chase está apagado o fuera de alcance, la PWA muestra un
  aviso honesto («Chase no responde… enciéndelo y vuelve») en
  vez de un chat falso. Tu cerebro vive en el PC/servidor y no
  se pierde.
- iOS solo registra service workers en **contexto seguro**
  (HTTPS o localhost). Por HTTP en tu LAN el acceso a pantalla
  de inicio funciona igual, pero sin caché ni aviso offline:
  por eso se recomienda HTTPS (Tailscale Serve o proxy propio).

## Seguridad

- El manifest solo se sirve a quien ya tiene el token del
  desktop, porque su `start_url` lleva ese token para abrir
  directo al chat. Sin token: 403, igual que la página.
- Un sitio ajeno no puede usar tu PWA: el guard anti
  DNS-rebinding sigue prohibiendo Hosts no locales **aun con
  token**. La única excepción es el host que tú declaras tuyo
  en `CHASE_DESKTOP_ALLOW_HOSTS` (tu proxy HTTPS o nombre
  tailnet) y solo con token válido; sin declarar, cerrado.
- Si pierdes el iPhone o compartiste la URL por error, reinicia
  Chase: el token del desktop cambia en cada arranque y la URL
  vieja deja de servir.
