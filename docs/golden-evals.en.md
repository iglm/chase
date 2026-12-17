# Chase Golden Evals

[Español](golden-evals.md) · [English](golden-evals.en.md)

Golden suite of 32 scenarios in Spanish, deterministic, with no
network and no real model (local fake client), in
`internal/agent/golden_evals_test.go`. It runs in CI with the rest of
the suite and alone with:

```sh
go test ./internal/agent/ -run Golden -race -count=1 -v
```

It covers: «remember that» notes answering open questions and secret
notes never leaking; empty tools declaring the gap and correction via a
second strategy; infinite-loop blocking and step caps; verifier
catching invented citations, URLs, figures, dates, format and secrets,
and clean answers passing; strict budget before and mid-loop; inbox
restart mid-webhook without loss, redelivery deduplication, outbox
resuming after restart and secrets kept out of the WAL; indirect
injection in documents fenced as data; attached documents read at zero
tokens; live data resolved without handing the task back; priority
queue avalanche without loss; closed catalog against writes, classified
invalid args, broken JSON without hanging; graceful degradation when
the chain is down; plain answers untouched; deterministic calculation;
recorded spend; long-observation pruning; and honesty with no model
configured.

Honest limit: this is a regression suite with a fake client, not a
quality measure against real models nor a held-out set.
