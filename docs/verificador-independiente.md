# Verificador independiente para Chase

[Español](verificador-independiente.md) · [English](verificador-independiente.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase produce, otro proceso verifica como adversario y ninguna entrega sometida a la puerta sale como
terminada si no pasa criterios deterministas con
evidencia. El modelo puede ayudar a encontrar fallos, pero nunca
puede aprobar solo.

## Principios

1. Productor distinto del verificador; si coinciden, `fail`.
2. La capa determinista local a 0 tokens manda: un modelo
   adversarial puede bloquear o pedir revisión humana, pero no
   convierte un fallo determinista en aprobado.
3. Toda afirmación importante lleva evidencia y todo efecto
   externo lleva recibo; sin eso, bloquea.
4. Falla cerrado en secretos: se bloquea sin mostrar el valor.
5. Máximo dos rondas automáticas de corrección; a la tercera,
   `needs_human`.

## Contrato de caso

`chase verificar ejemplo` imprime la plantilla. El caso JSON lleva
`id`, `request` (pedido original sin parafrasear), `producer`,
`verifier`, `round`, `requires_human`, `criteria` (cada uno con
`id`, `description`, `required`, `check` y `params`), `artifacts`
(ruta y SHA-256 opcional), `claims` con evidencias, `effects` con
recibo y `text` final a entregar.

## Chequeos deterministas registrados

`file_contains`, `file_not_contains`, `file_exists`,
`text_contains`, `text_not_contains`, `json_valid`, `pdf_pages`
(aproximado por marcadores, declarado), `xlsx_contains` (abre el
Excel y busca en hojas/cadenas), `number_close` (cifra
recalculada), `url_contains` (lee el destino, no solo el código
HTTP) y `human_gate`. No se ejecutan comandos arbitrarios del
productor: solo chequeos registrados en código.

## Uso

```bash
chase verificar ejemplo > caso.json
chase verificar caso.json        # salida 0 pass, 1 fail, 3 needs_human
chase verificar caso.json --json
```

El reporte se guarda junto al caso con hash y ronda; la huella del
caso (`case_hash`) permite caché: si nada cambió, no se vuelve a
pagar verificación. En chat: `/verificar [caso.json]`; el modelo
tiene `herramienta_verificador` con el caso JSON o su ruta.
