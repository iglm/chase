# Protocolo de tandas verificables

[English](protocolo-tandas.en.md)

Toda expansión grande en Chase avanza por tandas acotadas con
puerta dura: no se abre la tanda siguiente hasta que la anterior
pase `go vet`, `go test` de sus paquetes y `CGO_ENABLED=0 go build
./...`, con documentación bilingüe en el mismo cambio.

| Tanda | Alcance | Puerta |
|---|---|---|
| A | Router guard + telemetría de falsos positivos | frases trampa de no-disparo verdes |
| B | UX humana (ráfagas + deshacer) + móvil/locks TTL | rollback y lock vencido verdes |
| C | Puente híbrido + recolector de basura | lista permitida y perímetro GC verdes |
| D | Cableado en flujo, compilación cruzada, docs | suite completa verde |

Reglas: biblioteca estándar, 0 tokens en lo local, sin shell
arbitrario, sin secretos en estado/logs, productor ≠ verificador.
