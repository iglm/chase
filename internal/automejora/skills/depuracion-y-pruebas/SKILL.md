---
name: depuracion-y-pruebas
description: Depura fallos con reproducción mínima, go test -race y evidencia nombrada de comando y código de salida
trigger: depurar fallo, arregla este test, corre pruebas, race condition, stack trace
---

# depuracion-y-pruebas

Identifica el error real con `buscar codigo:` y `inspeccionar git diff`, escribe una prueba mínima que reproduzca el fallo, aplica el cambio más pequeño posible y valida con `go vet` y `go test -race`.

## Ejemplos

«depura por qué falla TestCompactPrioritizesErrorsAndPaths»

## Límites

Nunca declares algo arreglado sin correr la prueba y citar el resultado real; si falta SDK o red en el equipo, decláralo como pendiente.
