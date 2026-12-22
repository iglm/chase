# Independent verifier for Chase

[Español](verificador-independiente.md) · [English](verificador-independiente.en.md)

Author: Lucas Mateo Tabares Franco · MIT License

Chase produces, another process verifies as an adversary and
no delivery put through the gate ships as finished unless it passes deterministic criteria
with evidence. A model can help find failures, but it can never
approve alone.

## Principles

1. Producer different from verifier; if they match, `fail`.
2. The local deterministic zero-token layer rules: an adversarial
   model can block or ask for human review, but never turns a
   deterministic failure into an approval.
3. Every important claim carries evidence and every external
   effect carries a receipt; without them, it blocks.
4. Fail closed on secrets: block without showing the value.
5. At most two automatic correction rounds; the third is
   `needs_human`.

## Case contract

`chase verificar ejemplo` prints the template. The JSON case
carries `id`, `request` (original request, unparaphrased),
`producer`, `verifier`, `round`, `requires_human`, `criteria`
(each with `id`, `description`, `required`, `check` and
`params`), `artifacts` (path and optional SHA-256), `claims` with
evidence, `effects` with receipt and the final `text`.

## Registered deterministic checks

`file_contains`, `file_not_contains`, `file_exists`,
`text_contains`, `text_not_contains`, `json_valid`, `pdf_pages`
(approximate by markers, declared), `xlsx_contains` (opens the
Excel and searches sheets/strings), `number_close` (recalculated
number), `url_contains` (reads the destination, not only the HTTP
status) and `human_gate`. No arbitrary producer commands run:
only checks registered in code.

## Use

```bash
chase verificar ejemplo > caso.json
chase verificar caso.json        # exit 0 pass, 1 fail, 3 needs_human
chase verificar caso.json --json
```

The report is saved next to the case with hash and round; the case
fingerprint (`case_hash`) enables caching: if nothing changed,
verification is not paid again. In chat: `/verificar [caso.json]`;
the model has `herramienta_verificador` with the case JSON or its
path.
