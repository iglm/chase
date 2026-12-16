# Chase 0.19.6 — maratón de pruebas, 20 idiomas y sin filtros propios

[Español](version-0.19.6.md) · [English](version-0.19.6.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Maratón de pruebas reales:** 353 tareas en cuatro frentes
  (router, manos locales y seguridad, CLI/setup/desktop y
  batería final), a 0 tokens y sin claves. Los fallos
  encontrados se corrigieron con pruebas de regresión: cálculo
  con errores de tecleo y operaciones en palabras, unidades,
  mercado/notas/agenda sin secuestros entre listas, lectura de
  Descargas y de archivos por ruta, búsqueda sin filtrar
  archivos sensibles, no ejecutar scripts por ruta, «muéstrame
  qué hay en Downloads» / «list files in Downloads» y «qué
  versión eres» determinista.
- **Setup en 20 idiomas:** español, inglés, portugués, francés,
  alemán, italiano, neerlandés, ruso, chino, japonés, jemer,
  coreano, hindi, árabe, vietnamita, tailandés, indonesio,
  turco, polaco y ucraniano, más otro idioma declarado por su
  código ISO. La elección se guarda (`CHASE_LANG`) y se aplica
  al chat, a los mensajes principales del router y a la
  instrucción al modelo. Español con Enter sigue siendo el
  defecto intacto.
- **Sin filtros propios de contenido:** Chase no bloquea temas
  ni sermonea; quedan solo los guardarraíles de seguridad
  operativa y legalidad real (secretos, confirmación de
  acciones destructivas, anti-SSRF, sin shell encubierto). Si
  el proveedor o el modelo elegido rechaza algo, Chase lo
  declara como decisión de ese proveedor/modelo y prueba el
  siguiente modelo de respaldo cuando existe. Detalle en
  [sin-filtros-propios.md](sin-filtros-propios.md).
- **OpenRouter recomendado primero** en setup y Android, con
  APIs oficiales y modelos locales como alternativas sugeridas;
  la compatibilidad con configuraciones ya existentes sigue
  funcionando en silencio, sin recomendarlas.
- Consolidación del árbol completo (herramientas locales,
  modelos auxiliares por categoría, desktop, texto largo,
  actualización en Windows y documentos bilingües) con
  `go vet ./...` y `go test ./...` completos en verde antes de
  publicar. Instaladores Linux, Windows, macOS, Termux, paquetes
  .deb y APK Android con checksums SHA-256; un Chase instalado
  se actualiza con `/update`.
