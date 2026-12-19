# Chase 0.23 — Estructura general de flujo de documentos con evidencia

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Cosecha aprobada por Lucas el 2026-12-19, con su corrección expresa:
no es contabilidad, es la estructura. La herramienta descubrible
`flujo_evidencia` aplica a cualquier dominio la estructura general
del flujo de agente: bandeja de documentos local o texto pegado
separado por `---DOCUMENTO---`, extracción de campos con evidencia
por documento y línea, clasificación por categoría, conciliación de
diferencias y duplicados por referencia, datos faltantes declarados
sin inventar, vencidos y por vencer en 30 días, totales por
categoría con los documentos que aportan cada cifra, Excel con
fórmulas vivas SUMIF (prefijo `excel:` en la consulta), explicación
en español sencillo, puerta de aprobación humana y privacidad local
con secretos redactados y sin seguir enlaces simbólicos.

No es un módulo contable, no presenta nada ante terceros, no firma,
no paga y no envía: prepara el paquete y la persona decide.

Prueba sintética genérica de 50 documentos de dominios mezclados con
errores sembrados: 3 diferencias detectadas (1 duplicado y 2 que no
cuadran), 4 datos faltantes, 1 vencido, 1 por vencer, formato
numérico colombiano leído, secreto redactado y cero valores
inventados, en cerca de 1,3 milisegundos en la máquina de prueba.
