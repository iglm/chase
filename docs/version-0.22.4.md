# Chase 0.22.4 — Cambiar de API/modelo en un toque + algoritmos locales

[English](version-0.22.4.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Cambiar de proveedor y de modelo sin comandos (M-328):**
  si la API falla, ya no quedas atrapado. En lenguaje natural
  (terminal y Telegram): «qué modelo estás usando» dice el
  proveedor/modelo activo; «cambia de modelo», «cambia de
  proveedor» y «la API falló, cambia» dan opciones numeradas
  con cuáles ya tienen clave configurada, y respondes solo el
  número. «Usa el proveedor groq» cambia directo. En el
  desktop hay selector visible de proveedor y modelo con
  estado activo y botón «Probar conexión». Todo aplica en
  vivo, sin reiniciar, y queda guardado. Las claves nunca se
  pegan en el chat: solo se nombra la variable donde viven.
  Guía: [cambiar-proveedor-modelo.md](cambiar-proveedor-modelo.md).
- **Fallback automático con aviso claro (M-328):** si el
  proveedor/modelo principal falla (timeout, 401/403/429/5xx),
  Chase reintenta solo con el siguiente configurado o el
  modelo local y te avisa qué falló y quién respondió, sin
  perder tu mensaje. Si toda la cadena falla, el error trae la
  salida en un toque («cambia de proveedor»).
- **Arranque y desktop sobrios (corrección de Lucas):** fuera
  el spam de foto repetida en terminal, desktop e iconos; la
  foto oficial vive una sola vez en el repo y la página. Lo
  crucial es lo poderoso que es Chase.
- **Algoritmos locales desde cero (M-328):** paquete
  `internal/algoritmos`, biblioteca estándar pura, ideas de
  TheAlgorithms/Go (MIT) implementadas desde cero con pruebas:
  Aho-Corasick («busca estos términos: broca, roya en mi
  memoria»), Dijkstra («ruta más corta de casa a lote con
  tramos: casa-cruce 5, cruce-lote 2»), Levenshtein («corrige
  el tecleo», y el tecleo cercano se ejecuta) y caché LRU.
  Guía: [algoritmos-locales.md](algoritmos-locales.md).
- **Sin premium:** la versión libre sigue completa y funcional.
