# Chase 0.22 — Race del cliente compartido reparado y compuerta en la release

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## El fallo

La v0.21 (commit `e855d491`) se publicó con el CI en rojo: `go vet`
y `go test ./...` en verde, pero `go test -race` en failure en las
corridas 50494130273 y 50494127393, en
`TestSwarmMixedMemoryCalcDeterministic` y `TestDedupReinforced`.

## Causa raíz

Desde los logs de GitHub Actions: un solo `model.Client` compartido
por el enjambre, la filita y los canales escribía sus campos
`LastUsed`, `LastFallback`, `LastReasoning`, `LastCostUSD` y
`LastAttempts` sin sincronizar al inicio y al cierre de cada llamada
(`internal/model/model.go`), mientras otros turnos concurrentes los
leían para el libro de gasto (`recordModel`) y el estado. No era
flaky: las dos corridas fallaron por el mismo par escritura/lectura.

## La corrección

Sin debilitar ninguna aserción: los campos `Last*` quedan bajo un
`sync.RWMutex` propio (`lastMu`), toda escritura dentro del paquete
pasa por helpers (`resetLast`, `setLastUsedFallback`, `addLastCost`,
`appendLastReasoning`, entre otros) y toda lectura externa pasa por
`LastSnapshot()`, que devuelve una foto consistente. Prueba nueva
`TestClientLastConcurrent`: 16 llamadas concurrentes contra un
servidor local mientras otros goroutines leen el snapshot.

## Compuerta mecánica

El job `test` de `release.yml` y de `release-linux.yml` ahora corre
también el subconjunto concurrente con `-race` (agent, missionqueue,
swarm, telegram, whatsapp, session y model, igual que CI). Como
`build` depende de `test` y `publish` depende de `build`, una release
ya no puede publicarse con el race en rojo.
