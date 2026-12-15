# Chase 0.13.0 — Catálogo maestro de 120 herramientas

[English](version-0.13.0.en.md)

Catálogo maestro de Lucas Mateo Tabares Franco & Gemini evaluado y aplicado como ampliación (la segunda copia completa, no duplicado): 120 herramientas deterministas en Go, solo biblioteca estándar, 0 tokens, en 12 familias de 10: contexto/memoria, razonamiento y decisión, búsqueda local, código/DevOps, datos, documentos/citación, tiempo/agenda, finanzas, salud de referencia (no médico), viajes/logística, aprendizaje y seguridad local.

Contrato: despacho solo por nombre explícito «nombre: datos» vía `TryMasterCatalog120`, salida «Resultado `nombre`: …», errores «Error en `nombre`: …» y listado numerado con «catalogo 120». No secuestra conversación normal ni «herramientas». Sin shell, sin red, sin dependencias nuevas; inspección de rutas solo dentro de raíz autorizada con symlinks resueltos y falla cerrada; detector de secretos nunca muestra valores; entrada acotada a 8.000 runas; números ES/EN con listas por comas.

Verificación: `TestAll120ToolsExecuteDeterministically` ejecuta las 120 con su ejemplo, IDs 1–120 sin duplicados, `ZeroCost` y despacho; `go vet ./...` y `go test ./...` verdes en los 42 paquetes en servidor.

Instaladores actualizados en esta versión estable por orden de Lucas Mateo Tabares Franco (2026-12-15): Linux amd64/arm64/armv7/armv6/386/riscv64/ppc64le/s390x, paquetes `.deb` amd64/arm64/armhf/i386, Windows amd64, macOS Intel/Apple Silicon, Termux/Android ARM64 y APK Android nativo con voz/OCR, todos con `SHA256SUMS.txt`. El APK usa `versionCode` 1300 para actualizar sobre versiones anteriores.
