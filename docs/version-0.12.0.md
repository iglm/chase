# Chase 0.12.0 — Herramientas universales

[English](version-0.12.0.en.md)

Paquete de Gemini evaluado y aplicado: 15 herramientas universales deterministas en Go (solo biblioteca estándar, 0 tokens): estadística de series, finanzas, matemática avanzada, unidades SI/IEC, zonas horarias y epoch, plazos y días hábiles, legibilidad, diff, extracción de patrones, normalización de texto, validación de formatos, consulta tabular, cripto/JWT/ULID, inspección segura de archivos dentro de raíz autorizada y diagnóstico de red anti-SSRF.

Integradas en `tools.TryIn` y en el catálogo `herramientas`; inspección de archivos raíz = cerebro autorizado, sin raíz deniega. Correcciones al paquete: colisión de prueba renombrada, alias de catálogo, parseo `timestamp … a fecha en Bogotá` e inspección sin raíz honesta.

Verificación: `go vet ./...` y `go test ./...` verdes en servidor, binario `Chase 0.12.0`.
