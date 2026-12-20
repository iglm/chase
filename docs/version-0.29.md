# Chase 0.29 — Ciencia de datos también sin modelo

Autorización del dueño (2026-12-20): integrar, publicar y desplegar
la oleada 1 de ciencia de datos. La 0.28 salió publicada y
desplegada, y la prueba viva con cerebro temporal sin modelo
encontró el fallo que esta versión repara de raíz.

## El fallo vivo

Con cerebro temporal sin modelo, la frase exacta
«haz una prueba t: A: 10 12 11 13; B: 14 15 13 16» respondió
«Modo degradado: no tengo modelo configurado…» por la ruta
`degraded` a 0 tokens, sin reclamar la ruta local. La prueba
unitaria de `cienciaDatosAnswer` sí reclamaba: el respaldo
existía, pero era inalcanzable sin modelo.

## Causa

En `answerInner`, la rama sin modelo
(`Client == nil || !Client.Available()`, sin fast-path exacto)
cortaba directo a `answerModelFirst`, que sin modelo degrada
declarado. `cienciaDatosAnswer` vive mucho más abajo en la
cascada, detrás de `templateAllowed`, y esa cascada nunca se
alcanzaba sin modelo. `templateAllowed` ya devolvía `true` sin
modelo; el orden, no la compuerta, era la causa. En degradado
con modelo presente (reserva agotada o fallo local) la cascada
sí se alcanzaba, pero `templateAllowed` bloqueaba el respaldo
porque la frase no trae marcador de `structuredRequest`.

## Arreglo mínimo

- Sin modelo, antes del degradado declarado, se intenta
  `cienciaDatosAnswer`: solo reclama verbo explícito con datos
  completos en el mismo mensaje. Es sintaxis cerrada con datos,
  no interpretación de charla.
- En la cascada, la compuerta del respaldo admite también
  `reservaBloqueada` y `modeloFalloLocal`.
- Con modelo sano nada cambia: modelo-primero corre antes que
  la cascada y `templateAllowed` sigue mandando; el modelo
  decide si invoca las herramientas de ciencia de datos y
  sintetiza. Charla, opinión, seguimiento y verbo sin datos
  completos no se secuestran (negativos en prueba).

## Evidencia

- Regresión `TestCienciaDatosSinModeloNoDegrada` por la puerta
  completa (`Answer` sin cliente) con la frase exacta: ruta
  `ciencia-datos`, p bilateral en el texto, 0 tokens, sin
  «Modo degradado»; negativos de opinión, charla y verbo sin
  datos no reclaman.
- Prueba viva CLI sintética con cerebro temporal sin modelo:
  la frase exacta responde «Prueba t de dos muestras Welch…:
  A media 11,5 (n=4), B media 14,5 (n=4), diferencia -3,
  t(6)=-3,2863, p bilateral=0,0167, IC 95% [-5,2337, -0,7663];
  con α=0,05 se rechaza la hipótesis nula» por la ruta
  `ciencia-datos` a 0+0 tokens, y «qué opinas de la prueba t»
  sigue degradando declarado sin modelo, como debe.
- Compuertas: `go vet ./...`, `go test ./...` y subconjunto
  `-race` de release en verde antes de publicar; la release
  compila exactamente el tag y repite vet+test+race en CI.

## Fuera declarado

Sin cambios de herramientas, catálogo ni doctrina: no entran
capacidades nuevas, solo el orden de enrutamiento del respaldo.
La ISO ChaseOS 0.29 se publica en la misma versión; sigue sin
probar en hardware real. Termux en el Reno7 real y la prueba
de Lucas en Linux y Telegram siguen siendo la compuerta.
