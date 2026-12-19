# Chase 0.22 — Shared-client race fixed and release gate added

Author: Lucas Mateo Tabares Franco · MIT License

## The failure

v0.21 (commit `e855d491`) shipped with CI red: `go vet` and
`go test ./...` green, but `go test -race` failing in runs
50494130273 and 50494127393, in
`TestSwarmMixedMemoryCalcDeterministic` and `TestDedupReinforced`.

## Root cause

From the GitHub Actions logs: one `model.Client` shared by the
swarm, the filita and the channels wrote its `LastUsed`,
`LastFallback`, `LastReasoning`, `LastCostUSD` and `LastAttempts`
fields unsynchronized at the start and end of every call
(`internal/model/model.go`), while other concurrent turns read them
for the spend ledger (`recordModel`) and status. Not flaky: both
runs failed on the same write/read pair.

## The fix

Without weakening any assertion: the `Last*` fields now sit under
their own `sync.RWMutex` (`lastMu`), every in-package write goes
through helpers (`resetLast`, `setLastUsedFallback`, `addLastCost`,
`appendLastReasoning`, among others) and every external read goes
through `LastSnapshot()`, which returns a consistent snapshot. New
test `TestClientLastConcurrent`: 16 concurrent calls against a
local server while other goroutines read the snapshot.

## Mechanical gate

The `test` job in `release.yml` and `release-linux.yml` now also
runs the concurrent subset with `-race` (agent, missionqueue,
swarm, telegram, whatsapp, session and model, same as CI). Since
`build` depends on `test` and `publish` depends on `build`, a
release can no longer ship with race red.
