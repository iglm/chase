# Presupuesto de tokens (ejemplo ficticio)

El agente liviano responde lo frecuente con scripts deterministas que
gastan cero tokens: hora, fecha, estado del presupuesto y búsqueda en
memoria. Solo las preguntas abiertas llegan al modelo, con un prompt
empacado bajo presupuesto cerrado y salida máxima fijada.

Cada llamada al modelo queda registrada en un ledger JSONL con tokens
de entrada y salida. Si el presupuesto del día se agota, el agente se
niega a llamar al modelo y sigue respondiendo lo determinista.
