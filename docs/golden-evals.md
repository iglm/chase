# Golden Evals de Chase

[Español](golden-evals.md) · [English](golden-evals.en.md)

Suite dorada de 32 escenarios en español, deterministas, sin red ni
modelo real (cliente falso local), en
`internal/agent/golden_evals_test.go`. Corre en CI con el resto de la
suite y sola con:

```sh
go test ./internal/agent/ -run Golden -race -count=1 -v
```

Cubre: nota «recuerda que» en pregunta abierta y nota secreta que no
filtra; herramienta vacía que declara el hueco y corrección con segunda
estrategia; bucle infinito bloqueado y tope de pasos; verificador de
cita, URL, cifra, fecha, formato y secreto inventados, y respuesta
limpia que pasa; presupuesto estricto antes y a mitad del bucle; inbox
con reinicio a mitad de webhook sin pérdida, deduplicación de
re-entregas, outbox que reanuda tras reinicio y secreto fuera del WAL;
inyección indirecta en documento cercada como dato; documento adjunto
leído sin tokens; dato en vivo resuelto sin devolver la tarea;
avalancha en la filita con prioridades y sin pérdida; catálogo cerrado
contra escritura, args inválidos clasificados, JSON roto sin cuelgue;
degradación con la cadena caída; respuesta plana intacta; cálculo
determinista; gasto registrado; observación larga podada; y honestidad
sin modelo configurado.

Límite honesto: es una suite de regresión con cliente falso, no una
medida de calidad contra modelos reales ni un conjunto retenido.
