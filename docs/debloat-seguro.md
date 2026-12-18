# Debloat seguro por ADB

[English](debloat-seguro.en.md)

Paquete `internal/debloat`: quitar el relleno de un Android sin
root y sin riesgo de dejarlo inservible.

## Reglas

- **Nunca se desinstala.** Solo `pm disable-user --user 0` y su
  inverso `pm enable`: reversible, sin perder datos de la app.
- **Catálogo verde/rojo.** Verde: relleno y opcionales del fabricante
  (Bixby, publicidad de Xiaomi, preinstalados de música/video…).
  Rojo: sistema, telefonía, pantalla de inicio, teclado, permisos,
  servicios de Google, y por patrón toda familia
  `com.android.providers.*`, `*.systemui`, `*.launcher`, teclados y
  controladores de permisos. Lo que no está en el catálogo es
  desconocido y se bloquea igual que lo rojo. Reactivar sí admite
  paquetes rojos: volver al estado normal es la vía de recuperación.
- **Plan con hash.** El plan (serial, acción, pasos, inventario de
  partida) lleva SHA-256; solo se ejecuta si la persona escribe
  `CONFIRMO <primeros 12 del hash>`. Un plan editado no cuadra con su
  hash, y aunque se recalcule, cada paso se reclasifica antes de
  tocar el equipo.
- **Compuerta de respaldo e inventario.** Antes de ejecutar: inventario
  fresco (≤24 h) del mismo equipo, íntegro contra su hash guardado, y
  respaldo verificado (≤7 días, con SHA-256) que cubra fotos,
  contactos, documentos y chats. Cada bloqueo se explica en llano.
  Sin compuerta no se llama a ADB ni una vez.
- **Fallo a mitad de camino:** se detiene en el primer error, reporta
  lo ya aplicado y `Revertir` reactiva exactamente eso, en orden
  inverso. La salida de `pm` debe declarar el nuevo estado; un exit 0
  sin esa línea no cuenta como hecho.

## Batería: pruebas antes que debloat

`DiagnosticarBateria` analiza lecturas (de `dumpsys battery` con
`ParsearDumpsysBattery`, o anotadas a mano) y detecta:

- **Prueba de la noche:** drenaje en reposo con pantalla apagada.
  Sano 0,3–1 %/h; más de 2 %/h es alto. `ProtocoloPruebaNoche` da los
  pasos sin instrumentos y `EvaluarNoche` juzga el par de lecturas.
- **Saltos de nivel:** caída ≥5 % o subida ≥3 % en ≤20 min sin cargar
  → medidor descalibrado o celda dañada.
- **Drenaje con pantalla:** más de 20 %/h es alto (típico 8–15 %/h).
- **Salud e hinchazón:** salud distinta de `good`, temperatura
  ≥45 °C (alta) o ≥55 °C (crítica), y batería hinchada declarada por
  quien tiene el equipo en la mano. Un informe crítico **bloquea la
  compuerta**: con la batería dañada no se experimenta; primero
  técnico, después debloat.

## Uso desde Go

```go
runner := debloat.ADBRunner{}
inv, _ := debloat.CapturarInventario(ctx, runner, serial, time.Now())
plan, _ := debloat.ConstruirPlan(serial, debloat.Desactivar, pedidos, inv, time.Now())
fmt.Print(plan.Resumen()) // mostrar y pedir la confirmación exacta
res, err := debloat.Ejecutar(ctx, runner, plan, confirmacionEscrita, compuerta)
```

Pruebas: `go test ./internal/debloat/` (catálogo, plan, hash,
compuerta, ejecución con runner falso, reversión, batería y parseo).
