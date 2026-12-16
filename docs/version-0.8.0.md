# Chase v0.8.0 — versión estable

[Español](version-0.8.0.md) · [English](version-0.8.0.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase v0.8.0 recompila todo en una versión estable: herramientas
locales embebidas, citas con fuentes y plataformas universales, sin
perder su norte: capaz y económico por sí solo, sin servidor ni
GemBridge obligatorios, lo frecuente a 0 tokens, presupuesto duro y
lenguaje natural sin comandos que aprender. El preset de entonces era un
proveedor compatible (hoy el recomendado es OpenRouter); la API de Google con tier gratis oficial es solo opción de
compatibilidad y respaldo.

## Novedades

- 17 herramientas locales embebidas en Go a 0 tokens: calculadora,
  conversiones con arroba y carga de café, fechas, porcentaje,
  interés, densidad de siembra, dosis de fertilizante, regla de
  tres, promedio, texto, hash, UUID, contraseña, JSON, base64 y
  URL. Di «herramientas» y Chase lista el catálogo.
- Router tool-first: herramienta local primero, luego web citada,
  luego modelo. Lo frecuente no quema tokens.
- Citas tipo Perplexity por defecto, con puerta determinista que
  bloquea citas inventadas o ausentes, y modo «solo fuentes: <tema>»
  a 0 tokens.
- Endurecimiento: cercado system/user anti-inyección, truncamiento
  como fallo reintentable y fallback automático en cadena al
  siguiente modelo más barato.
- Plataformas sin desgastar Android: sus límites del APK se
  documentan honestos sin imponerlos a Linux, Mac, Windows ni
  Termux. Reto móvil universal con iPhone futuro y sin depender de
  Google Play; el tamaño del archivo no importa, el presupuesto de
  tokens sí.

## Instalación y actualización

Descarga el paquete de tu sistema o `Chase.apk` desde
[Releases](https://github.com/iglm/chase/releases/tag/v0.8.0), o usa
el instalador por terminal de [instalacion.md](instalacion.md).
Verifica `SHA256SUMS.txt`. El APK requiere Android 8.0+ y va
firmado con la clave local del proyecto.

## Límites honestos

iPhone está diseñado y documentado, no construido: exige Mac con
Xcode para compilar y firmar. WhatsApp necesita número y ruta
propios. La voz sigue configurable y debe probarse contra la API
real de cada dueño.
