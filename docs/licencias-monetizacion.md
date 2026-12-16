# Licencias y monetización sin demandas — puerta permanente

[Español](licencias-monetizacion.md) · [English](licensing-monetization.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT · Revisado 2026-12-16

> Regla de Lucas (2026-12-16): todo lo que usemos debe permitir
> monetizar libremente en el futuro, sin demandas ni problemas con
> nadie. Esto no es asesoría legal; es la puerta técnica que se
> verifica antes de adoptar, empaquetar o vender cualquier pieza.

## Veredicto de la auditoría

| Pieza | Licencia | ¿Monetizable? | Condición |
|---|---|---|---|
| Chase y ChaseOS (código propio) | MIT | Sí | Conservar aviso de copyright y licencia |
| lectura-web-universal (dependencia Go propia) | MIT | Sí | Igual |
| GemBridge y gembridge-companion-go | MIT | Sí | Igual; Chase nunca depende de GemBridge |
| Kernel Rust ChaseOS | MIT, cero crates externos | Sí | Igual |
| Qwen2.5 0.5B / 1.5B (modelos recomendados) | Apache-2.0 | Sí | Avisos/NOTICE si se redistribuyen los pesos |
| **Qwen2.5 3B** | **Qwen Research (no comercial)** | **No** | **Excluido del catálogo desde v0.21.12** |
| llama.cpp, Ollama, GPT4All, LocalAI | MIT | Sí | Avisos si se redistribuyen |
| Jan, vLLM, Tesseract/tessdata | Apache-2.0 | Sí | Avisos/NOTICE si se redistribuyen |
| LM Studio | Propietario | Solo usar, no redistribuir | Chase solo se conecta; nunca se empaqueta |
| Alpine: kernel Linux, BusyBox, apk-tools | GPL-2.0 | Sí, vender permitido | Si distribuimos binarios/USB: código fuente correspondiente u oferta escrita, y avisos |
| musl | MIT | Sí | Aviso |
| APIs de terceros (OpenRouter, etc.) | Términos del proveedor | Según su contrato | La clave es del usuario; no revender acceso sin permiso |

Hallazgo que motivó el arreglo: la familia Qwen2.5 no es toda
Apache-2.0. El 3B es solo investigación/evaluación. Estaba en la
recomendación de 8 GB+ y salió del catálogo; en 8 GB+ se recomienda
el 1.5B, el mayor probado con uso comercial libre, hasta probar en
español un modelo mayor Apache-2.0/MIT.

## Puerta de licencia (antes de adoptar cualquier pieza)

1. Leer la licencia del artefacto exacto (pesos, binario, fuente de
   datos), no la de la familia ni la del repo vecino.
2. Permitidas sin fricción: MIT, Apache-2.0, BSD, ISC, CC0.
3. Copyleft (GPL/LGPL/AGPL): solo como servicio/proceso separado o
   con cumplimiento completo de fuente y avisos; AGPL nunca embebido.
4. Prohibidas en la ruta por defecto: no comercial, solo
   investigación, sin licencia, propietarias para redistribuir, y
   licencias con tope de usuarios o aprobación previa.
5. Registrar en `THIRD_PARTY_NOTICES.md`: pieza, versión, licencia,
   origen y si se redistribuye o solo se usa/conecta.
6. Si un día se vende USB preconfigurada o instalador con terceros
   dentro: incluir licencias, avisos y oferta de fuente GPL antes
   de cobrar, no después.
7. Marcas: no usar logos/nombres de terceros como si fueran propios;
   nombrar para compatibilidad sí, aval no.
8. Contenido del usuario y datos de campo nunca se venden ni se
   mezclan con la licencia del programa.

## Monetización compatible

Donaciones, soporte, instalación asistida, agentes gestionados, USB
preconfigurada, cursos y libros: todo compatible con MIT/Apache-2.0
y con GPL si se cumple su fuente. Lo que se cobra es el trabajo y
el servicio, no encerrar el código.
