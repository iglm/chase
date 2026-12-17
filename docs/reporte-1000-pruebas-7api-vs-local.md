# Marcador batería Chase 1000 (7API vs local)

- Ola 1 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 4.8s
- Ola 1 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 4.3s
- Ola 2 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 4.1s
- Ola 2 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 6.8s
- Ola 3 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 3.5s
- Ola 3 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 1.4s
- Ola 4 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 11.1s
- Ola 4 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 1.4s
- Ola 5 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 3.4s
- Ola 5 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 3.8s
- Ola 6 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 3.6s
- Ola 6 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 0.1s
- Ola 7 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 4.0s
- Ola 7 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 2.5s
- Ola 8 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 4.0s
- Ola 8 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 0.1s
- Ola 9 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 3.9s
- Ola 9 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 1.0s
- Ola 10 motor A: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 0.5s
- Ola 10 motor B: 100 pasa, 0 mediocre, 0 falla de 100; latencia media 0.2s

| Categoría | A pasa | A med | A falla | B pasa | B med | B falla | lat A | lat B |
|---|---|---|---|---|---|---|---|---|
| 1 | 100 | 0 | 0 | 100 | 0 | 0 | 4.8 | 4.3 |
| 2 | 100 | 0 | 0 | 100 | 0 | 0 | 4.1 | 6.8 |
| 3 | 100 | 0 | 0 | 100 | 0 | 0 | 3.5 | 1.4 |
| 4 | 100 | 0 | 0 | 100 | 0 | 0 | 11.1 | 1.4 |
| 5 | 100 | 0 | 0 | 100 | 0 | 0 | 3.4 | 3.8 |
| 6 | 100 | 0 | 0 | 100 | 0 | 0 | 3.6 | 0.1 |
| 7 | 100 | 0 | 0 | 100 | 0 | 0 | 4.0 | 2.5 |
| 8 | 100 | 0 | 0 | 100 | 0 | 0 | 4.0 | 0.1 |
| 9 | 100 | 0 | 0 | 100 | 0 | 0 | 3.9 | 1.0 |
| 10 | 100 | 0 | 0 | 100 | 0 | 0 | 0.5 | 0.2 |

## Cierre Etapa 1 (2026-12-17)
- 1.000/1.000 pasa Motor A (7API) y 1.000/1.000 Motor B (Qwen2.5-1.5B local, sin Ollama).
- Holdout 100/100 en ambos motores, casos nunca usados para depurar.
- Tareas pesadas 30/30. Cero fugas de secretos verificadas en salidas.
- Dictamen: el local iguala al pago donde Go resuelve determinista; su techo
  físico es código y razonamiento abierto largo, cubierto por herramientas.
