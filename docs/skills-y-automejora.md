# Skills y automejora de Chase

Chase es para cualquier persona y cualquier oficio; la agricultura es
un dominio más. Todo lo nuevo queda cableado y documentado: alcanzable
en palabras ordinarias, en el catálogo, en la ayuda, en el desktop y
en todos los canales, y el GitHub actualizado y verificado en destino.

## Skills de la casa

Una skill es una carpeta con `SKILL.md` (frontmatter
`name`/`description`/`trigger`) y manifiesto `plasmid.json` firmado
por hash. En reposo solo vive el índice de una línea por skill; el
cuerpo carga bajo demanda cuando el mensaje coincide, dentro del
presupuesto. El pack embebido trae 16 skills: contabilidad-negocio,
notas-y-contactos, excel-de-precios, busqueda-web-verificada,
documentos-y-datos, estadistica-y-ciencia, memoria-y-rag,
comandos-y-estado, automejora-hermes, campo-y-finca,
negocio-y-mercado, educacion-y-estudio, programacion,
salud-informativa, hogar-y-vida-diaria y editorial-y-doi. Cada una
declara ejemplos en palabras ordinarias y límites honestos. Se
instalan en `<cerebro>/skills/` sin pisar ediciones del dueño.

## Automejora estilo Hermes, con frenos

Ciclo real, no declarado: observar → proponer → probar → aprobar →
aplicar → curar → revertir.

1. **Observar.** Todo fallo y toda corrección del dueño quedan en un
   registro append-only redactado sin secretos, con cadena de hashes
   verificable al releer.
2. **Proponer.** La mejora nace como propuesta con caso originario y
   prueba. Lo prohibido (aflojar seguridad, tocar secretos, borrar
   memoria o ledger, subir presupuesto, instalar sin firma, modificar
   el verificador, saltar aprobación) nace en cuarentena.
3. **Probar.** Puerta de regresión con evidencia nombrada: sin prueba
   que pase, cuarentena declarada.
4. **Aprobar.** Solo con la palabra del dueño y solo desde probada.
5. **Aplicar.** Instala la skill con manifiesto plásmido y respaldo
   del estado anterior.
6. **Curar.** Curaduría periódica: obsoleta a los 14 días sin uso,
   archivada a los 30, cada cambio declarado y registrado.
7. **Revertir.** Rollback por hash restaura el respaldo o retira la
   skill, dejando evento en el registro.

Nunca reescritura silenciosa: ningún comportamiento cambia sin
propuesta registrada, prueba, aprobación y evento. `/status` y las
palabras ordinarias («qué has aprendido», «qué hay en cuarentena»)
responden con el parte real del registro, no con texto enlatado.
