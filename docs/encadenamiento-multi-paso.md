# Encadenamiento multi-paso: problemas serios sin modelo

[Español](encadenamiento-multi-paso.md) · [English](encadenamiento-multi-paso.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

El benchmark profesional del 2026-12-15 dejó una foto honesta:
lo ejecutable por una herramienta local salía exacto y gratis,
pero las 25 tareas serias multi-paso (finanzas, regresión,
dosis/café) salían 0/25 sin modelo, porque cada respuesta es una
**cadena** de cálculos dependientes —densidad → plantas →
mortalidad → resiembra; cereza → pergamino → cargas → ingreso;
cuota → total → intereses → saldo— y ninguna herramienta de un
solo paso podía reclamar el problema completo. Este documento
describe el encadenamiento que cierra esa brecha: los mismos
problemas se resuelven ahora **en el binario, a 0 tokens, sin
modelo y sin red**, con cada paso y su verificación a la vista.
Diseño de fondo: [herramientas-locales.md](herramientas-locales.md)
· benchmark: [benchmark-profesional.md](benchmark-profesional.md).

## Qué se encadena hoy

Todo vive en `internal/tools` (`chain.go` motor y extracción,
`chain_finance.go`, `chain_stats.go`, `chain_agro.go`), solo
biblioteca estándar de Go, y entra al APK con el mismo binario en
la siguiente versión estable, sin recompilar por este cambio.

| Familia | Cadenas |
|---|---|
| Finanzas | Crédito en cuotas iguales (anualidad: cuota → total → intereses → saldo tras la cuota k); VPN con VP por año, criterio VPN>0 y recuperación simple interpolada; tasa real exacta de Fisher → monto nominal → poder de compra; punto de equilibrio (margen → cargas → cargas/ha → kg); flujo de caja mes a mes → saldo mínimo → crédito mínimo; matriz de utilidad rendimiento×precio−costo celda por celda + rendimiento de equilibrio; depreciación lineal → costo/hora → costo anual; recolectores (techo) → costo diario/total → costo por kg; precio por carga bolsa+diferencial+TRM con ajuste por factor de rendimiento |
| Regresión y estadística | Mínimos cuadrados x/y (medias → Sxx/Sxy → pendiente → intercepto → r y R² → predicción, con la advertencia de que correlación no prueba causalidad); estadística descriptiva (media → desviación muestral → error estándar → IC 95%); binomial (esperado, P(exactamente k), P(al menos 1)); AUDPC por trapecios → relativo → aumento diario; programación lineal de 2 variables por vértices factibles |
| Dosis y café | Nutrientes N/P2O5/K2O → kg/ha de cada fuente comercial → kg totales → bultos enteros hacia arriba → costo total; densidad → plantas sembradas → vivas tras mortalidad → resiembra; cereza → pergamino seco → cargas → ingreso bruto y precio/kg; monitoreo de broca → infestación → exceso sobre umbral → pérdida estimada; dilución C1V1=C2V2 → agua → plantas → hectáreas; riego lámina→volumen neto/bruto→horas; secado en base húmeda con materia seca constante; café+plátano intercalado → producción → ingreso; lote trapezoidal → área útil → plantas; tanque de aplicación → caldo → tanques → ingrediente activo; conversión múltiple kg→cargas/arrobas/sacos/quintales con enteros y sobrante |

## Pasos verificables, no solo el resultado

Cada respuesta trae el encabezado «cálculo encadenado local,
0 tokens, sin modelo», los pasos numerados con la fórmula y los
números ya sustituidos, notas de criterio cuando aplican
(VPN>0, umbral superado o no, correlación ≠ causalidad) y una
línea final de **Verificación** que cierra el circuito por el
camino inverso: amortizar la cuota devuelve el saldo a ≈0, la
recta de regresión pasa por (x̄, ȳ), vivas + resiembra =
siembra inicial, saldo mínimo + crédito mínimo = 0, bultos
comprados alcanzan para los kg necesarios. Si un eslabón está
mal, se ve en qué paso y con qué números, como en el cuaderno de
un extensionista.

El formato sigue lo pedido: «con 2 decimales y punto decimal»
sale así, sin separadores de miles; «como enteros» sale entero;
sin instrucción de formato, números en español (miles con punto,
decimal con coma).

## Cuándo reclama y cuándo no

Regla estricta, más que la de las herramientas de un paso: un
resolvedor reclama el mensaje **solo si** las señales de su
dominio están presentes **y** todos los datos que necesita se
extrajeron limpios del texto en lenguaje natural (números con
coma o punto decimal, miles en formato colombiano, listas entre
corchetes). Si falta un dato o la pregunta es de recomendación
(«¿qué fertilizante me recomiendas?», «¿conviene pedir un
crédito?»), el encadenamiento no toca el mensaje y la pregunta
abierta sigue su ruta normal hacia el modelo. Si los datos están
completos pero son matemáticamente imposibles (varianza cero en
la regresión, k>n en la binomial, diluir para concentrar, precio
que no supera el costo variable), responde el error en lenguaje
llano a 0 tokens en vez de dejar que el modelo improvise una
cifra. Ninguna constante se asume en silencio: cada equivalencia
usada (125 kg por carga, 10 m³ por mm·ha, densidad 1 kg/L)
aparece en la fórmula del paso que la usa, y las equivalencias
que el propio ejercicio declara mandan sobre las de la casa.

En el router, el encadenamiento va **primero** dentro de
`tools.Try`: un problema completo se encadena entero, nunca lo
reclama a medias una herramienta de un paso (solo la densidad,
solo un porcentaje). Lo frecuente sigue costando 0 tokens y el
modelo solo entra en pregunta abierta o síntesis, como manda el
diseño tool-first.

## Ejemplo

> Un crédito cafetero de 18000000 COP se paga en 36 cuotas
> mensuales iguales con interés de 1.4% mensual vencido, sin
> seguros ni comisiones. Calcula cuota mensual, total pagado,
> intereses totales y saldo después de pagar la cuota 12.
> Resultados con 2 decimales y punto decimal.

```text
Crédito en cuotas iguales (anualidad) (cálculo encadenado local, 0 tokens, sin modelo):
1. Cuota mensual: P·i/(1−(1+i)^−n) = 18000000·0.014/(1−(1+0.014)^−36) = 639958.86 COP
2. Total pagado (capital + intereses): cuota·n = 639958.86·36 = 23038519.10 COP
3. Intereses totales: total − capital = 23038519.10 − 18000000 = 5038519.10 COP
4. Saldo después de la cuota 12: P(1+i)^k − cuota·((1+i)^k−1)/i, k=12 = 12968751.90 COP
Verificación: amortizando esa cuota las 36 veces el saldo final es 0.00 COP (≈ 0).
```

Si el crédito trae seguro, nunca se ignora en silencio: «seguro de
vida de 15000 COP mensual» (fijo) o «seguro de 0,05% mensual sobre
el saldo» (decreciente, simulado mes a mes) entran como pasos
propios —seguro total, cuota con seguro y total pagado con
seguro— y se declara que el seguro no amortiza capital.

## Cómo se verifica

`internal/tools/chain_test.go` corre las 25 tareas serias del
benchmark profesional tal cual están en
`benchmarks/benchmark-profesional-2026-12-15/tareas-serias-matematicas.json`
y exige que cada valor esperado (`espera[]`, normalizando
separadores de miles como manda el propio benchmark) aparezca en
la respuesta, con pasos numerados, verificación y declaración de
0 tokens: hoy 25/25, frente al 0/25 registrado antes del
encadenamiento. Variantes con números distintos prueban que los
resolvedores calculan desde los datos y no reconocen prompts;
casos incompletos/de recomendación prueban que no secuestran
preguntas abiertas; casos imposibles prueban el error declarado.
`go vet ./internal/tools/` y `go test ./internal/tools/` en verde
sin romper las pruebas existentes del paquete.

Límites honestos: el parser es de patrones sobre español/inglés
básico, no un motor de lenguaje natural; una redacción muy
distinta de los datos etiquetados puede no reclamar y caer al
modelo, que es el fallo seguro. Las tareas serias de **datos**
(CSV, carpeta, PDF) del benchmark son otra tanda: este
encadenamiento cubre la familia matemática/financiera/cafetera.
