# 1.000 pruebas de Chase: errores encontrados y corregidos

[Español](pruebas-1000.md) · [English](pruebas-1000.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT · 2026-12-15

Batería reproducible de 1.000 casos contra el CLI real de Chase,
offline, sin claves y sin red: cada caso exige respuesta no vacía,
0+0 tokens y el valor esperado calculado de antemano (no basta con
que «responda algo»). Arnés y datos crudos en
`benchmarks/pruebas-1000-2026-12-15/`
(`correr_1000.py`, `resultados-antes.csv`, `resultados-despues.csv`).

## Resultado

- Antes: **729/1.000** aciertos.
- Después de corregir: **1.000/1.000**, con `go vet ./...` y
  `go test ./...` verdes en los 39 paquetes.

Categorías: aritmética y lenguaje natural (250), conversiones
(150), agro/finanzas (120), fechas/texto/hash/codificación (110),
router/seguridad/identidad (150), notas/listas/tareas/proyecto/
agenda/documentos (150), archivos/biblioteca (40) y adversarial
(30).

## Errores reales que salieron (271 fallas, 17 clases)

1. La búsqueda web secuestraba «que puedes hacer» y «que modelo
   eres»: el router determinista ahora va antes que la web, y la
   búsqueda explícita en memoria no se reclama como presupuesto.
2. Vocativos apilados («oye chase, herramientas») rompían las
   intenciones ancladas; ahora se retiran en bucle.
3. Sin negativas deterministas para shell, «borra todo», apagar el
   servidor, envíos masivos/publicar a terceros y revelar claves.
4. Cálculo natural incompleto: «dividido entre», «multiplicado
   por», «elevado a», «7 a la 3» y «√144» caían al modelo.
5. Unidades de tiempo desconocidas (minutos, horas, días, semanas,
   años) en conversiones.
6. Dosis solo en `kg/ha`: «200 kilos por hectarea para 2
   hectareas» se rechazaba.
7. «cuenta las palabras de…», «base64 de…» y «json formatea…»
   no se reconocían.
8. Fechas en español («25 de diciembre», «dentro de 10 días»,
   rangos con meses escritos) caían a web/modelo.
9. «que notas tienes», «mis notas», «muestra la lista de mercado»,
   «lista documentos» y «que documentos tienes» no consultaban la
   bóveda local.
10. «crea un proyecto llamado X» se rechazaba por falta de
    objetivo; ahora se crea y el objetivo queda por definir.
11. «agenda mañana a las 10…» creaba un recordatorio cron en vez
    de un evento de agenda.
12. «lee el archivo datos.csv» solo buscaba en el directorio del
    proceso; ahora resuelve en el espacio de Chase (cerebro y
    estado).
13. Emoji solo o mensajes de una letra caían a búsqueda/memoria;
    ahora responden con una guía amable a 0 tokens.
14. Identidad incompleta: «cual es tu nombre» y «eres hermes» no
    respondían como Chase.

## Cómo repetirlo

```sh
go build -o /tmp/chase ./cmd/chase
python3 benchmarks/pruebas-1000-2026-12-15/correr_1000.py /tmp/chase /tmp/resultados.csv
```

Límite honesto: es una batería offline de lo determinista; no mide
calidad de síntesis del modelo ni canales en vivo (Telegram ya se
prueba en producción por separado).
