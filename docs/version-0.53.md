# Chase 0.53 — emparejamiento seguro con GemBridge

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Patrón cosechado de la auditoría de SecondPhone (MIT, 68/100) e implementado por orden de Lucas el 2026-12-22, sin instalar SecondPhone en el teléfono principal.

- `chase emparejar conectar <url-de-tu-GemBridge>`: registro dinámico OAuth2, PKCE S256, aprobación del dueño en su propio GemBridge y recurso `/mcp/ro` de solo lectura por defecto. Nadie copia ni pega tokens.
- Estado local `0600` (`CHASE_GEMBRIDGE_STATE` o `~/.config/chase/gembridge-pairing.json`), acceso con vencimiento y refresco con rotación serializada entre procesos.
- `chase emparejar estado|pausar|reanudar|revocar`: pausa local que corta el puente sin depender de la red y revocación que borra la conexión guardada.
- Política de categorías protegidas: banca, pagos, salud, gobierno, correo y mensajería principales, autenticadores y contraseñas se niegan; enviar, llamar, comprar, instalar, borrar o compartir exige aprobación; solo lectura en lo demás.
- Auditoría JSONL `0600` con hash y decisión, sin tokens, pantalla, portapapeles ni texto libre.

Límite honesto: la primera conexión contra un GemBridge real es la prueba que falta; las pruebas usan un GemBridge falso exigente con PKCE, state, rotación y pausa.
