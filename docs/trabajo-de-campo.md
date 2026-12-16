# Trabajo de campo: SICA, Excel, programación de visitas y viáticos

Chase maneja el trabajo diario de un extensionista agrícola con
herramientas locales determinísticas a **0 tokens**: bases de
fincas/lotes/caficultores (exportes tipo SICA), Excel operativos
(compromisos/productos, kardex de entregas, nuevas siembras),
programación mensual de visitas y viáticos. Todo corre en tu
equipo sobre la carpeta que autorices; ningún dato del distrito
sale de la máquina ni va a un modelo.

## Reglas que Chase respeta

- **El código manda, el nombre no.** Todo cruce se hace por código
  de finca. Si un Excel operativo trae un nombre distinto para el
  mismo código, Chase avisa y muestra el nombre vigente del
  registro; nunca «corrige» un código ni crea una finca por nombre.
- **Programación S/N.** Realizada = `S`, no realizada = `N`, en
  blanco = sin marcar. Chase no adivina marcas.
- **Viáticos.** Días pagables = días con al menos una visita
  realizada + días especiales que declares (entrega, evento,
  actividad grupal). El kilometraje es la ruta real del día:
  Chase pre-llena una estimación por lugar desde tu tabla y la
  marca como estimada para que corrijas solo lo que no cuadre.
  Sin valor día configurado, Chase reporta días y km sin inventar
  dinero.
- **Tu Excel original no se toca.** Los libros macro/formateados
  se leen; Chase propone tablas CSV para pegar en tu plantilla.
- **Seguimientos de entrega.** Por defecto chapola a 15 y 90 días
  y colino a 30 días; configurable por material.

## Uso en lenguaje natural

Fija la carpeta una vez con `CHASE_FIELDWORK_DIR=/ruta/distrito`
(o `CHASE_SICA_DIR`) o dilo en cada mensaje:

- «estado sica» — tablas, fincas, lotes, hectáreas, códigos
  huérfanos y nombres desactualizados.
- «programación de visitas» — programadas / S / N / sin marcar,
  área renovada y conteo por objetivo.
- «viáticos» — días pagables, km estimados marcados, total según
  tu valor día y tabla CSV para tu plantilla.
- «pendientes de campo» — seguimientos vencidos y pendientes de
  compromisos/entregas.
- «finca 1000000001» — todo lo cruzado por ese código, con fuente.
- «busca finca <nombre>» — encuentra el código aunque el nombre
  operativo esté viejo.

Acepta `.csv`, `.tsv`, `.json`, `.xlsx` y `.ods`, detecta la fila
de encabezados aunque el libro traiga títulos encima y clasifica
cada hoja por nombre y columnas. No sigue enlaces que escapen de
la carpeta autorizada.

## Configuración (`viaticos.json` en la carpeta)

```json
{
  "valor_dia": 0,
  "valor_dia_especial": 0,
  "km_por_lugar": {"Vereda Demo": 25},
  "dias_especiales": [
    {"fecha": "2026-12-05", "lugar": "Ciudad Demo", "km": 300,
     "valor": 0, "nota": "evento"}
  ],
  "seguimiento_dias": {"chapola": [15, 90], "colino": [30]}
}
```

Pon tus valores reales solo en tu carpeta local, nunca en un
repositorio público. Alternativa para el valor día:
`CHASE_VIATICOS_DIA`.
