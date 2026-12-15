# Memoria semántica local y primera carpeta en 2 minutos

[English](memoria-semantica-primera-carpeta.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## Primera carpeta, sin comandos

Nadie tiene que aprender comandos ni slash. La primera experiencia
útil con una carpeta pesada de libros son dos frases normales:

1. **Minuto 1:** «mi primera carpeta es ~/Libros» — Chase indexa la
   carpeta recursiva (PDF, EPUB, DOCX, ODT, MD, TXT, CSV, XLSX, ODS,
   JSON, HTML), deduplica por SHA-256, declara los archivos con error
   sin bloquear el resto y responde la ficha con preguntas de ejemplo
   sacadas de los títulos reales de tus documentos.
2. **Minuto 2:** «busca abonado en mi carpeta» — sin repetir la ruta:
   Chase recuerda tu carpeta (`.chase-mi-carpeta.json` en el cerebro,
   permisos 600, solo la ruta) y responde con citas por archivo y
   página/capítulo/hoja, a 0 tokens.

También: «quiero empezar» / «¿cómo empiezo?» / «no sé comandos» dan
la guía de 2 minutos; «qué hay en mi carpeta» repite la ficha;
«olvida mi carpeta» borra solo el recuerdo, nunca tus archivos ni su
índice. En inglés igual: «my first folder is ~/Books», «search
fertilizer in my folder». Una pregunta genérica («qué es una
carpeta») o destructiva («borra la carpeta …») **no** indexa nada.

## Memoria semántica local para carpetas/libros pesados

BM25 es palabra exacta: «abonado» no encuentra un capítulo que solo
dice «fertilización». `Library.SearchHybrid` fusiona el ranking BM25
con un ranking semántico local (`internal/semsearch`: hashing
determinista ES/EN con rasgos de concepto curados —abonado =
fertilización = nutrition— y raíz ligera de 6 letras) mediante
fusión recíproca de rankings (RRF), la mezcla medida en el companion
turbovec del autor. Sin modelo que descargar, sin servicio, sin
tokens: nada sale de la máquina.

Reglas para carpetas pesadas:

- **Vectores int8 de 128 dimensiones:** 128 bytes por fragmento.
  50 000 fragmentos (una biblioteca de libros pesados) son ~6,4 MB,
  no los ~77 MB de float32 a 384 dimensiones.
- **Sidecar persistente** `.chase-library-semantic.bin` junto al
  índice JSON, permisos 600 y escritura atómica, amarrado por una
  huella SHA-256 de cada texto de fragmento + versión del embedder.
  Sidecar vencido, corrupto o de otra biblioteca nunca se cree: se
  reconstruye. Reabrir la carpeta no re-embebe nada.
- **Construcción perezosa y por lotes** en la primera búsqueda
  híbrida, con tope de 75 000 fragmentos embebidos; más allá, el
  resto sigue buscable por BM25 y el recorte se declara en
  `SemanticStats`, nunca en silencio.
- **Fragmentos con pinta de secreto** (clave/token/contraseña) quedan
  con vector cero: buscables por BM25 como hoy, jamás embebidos en
  el sidecar.
- **Índice JSON intacto no se reescribe:** si la carpeta no cambió,
  `Ensure` no toca el JSON multi-MB ni su fecha (`Report.SavedIndex`
  lo declara); solo un cambio real de contenido, rutas o errores
  guarda.

## Límites honestos

Esto es hashing de conceptos, **no** un embedding neuronal: los
sinónimos fuera de la tabla curada ES/EN siguen dependiendo de BM25,
y un PDF escaneado se declara sin OCR. El índice JSON sigue guardando
el texto extraído (trátalo como los documentos) y cargarlo en un
proceso nuevo sigue costando lo que pesa; lo que ya no se repite es
re-embebido ni reescritura. Verificación:
`go test ./internal/semsearch/ ./internal/library/ ./internal/agent/`
(sinónimo que BM25 no ve, sidecar reutilizado/corrupto/vencido,
secreto no embebido, índice intacto sin reescribir, onboarding
completo y no-secuestro de frases genéricas/destructivas).
