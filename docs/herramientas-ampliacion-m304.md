# Ampliación de herramientas locales de Chase (M-304)

[Español](herramientas-ampliacion-m304.md) · [English](herramientas-ampliacion-m304.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

La versión libre de Chase debe ser **completa y funcional**, no una
muestra recortada. Esta ampliación suma **60 herramientas locales
nuevas** en 12 familias de la vida real, encima del catálogo maestro
de 120, las universales, las avanzadas y las auxiliares locales que
ya existían. Todo corre en el binario, en Go con biblioteca estándar,
sin red, sin shell y a **0 tokens**: en un PC viejo, en Termux, en
Android, en la USB y en el servidor se comporta igual.

Uso: en lenguaje natural el agente las ofrece desde el catálogo; el
despacho determinista acepta `nombre: datos` y alias en español con
dos puntos, por ejemplo `escala receta: de=4, a=6 | arroz:400` (el
alias sin dos puntos es conversación y no se secuestra). Escribe
`catalogo ampliado` para ver la lista viva.

## Las 12 familias

| Familia | Herramientas | Para quién |
|---|---|---|
| Hogar, cocina y compras | `escalar-receta`, `comparador-precio-unitario`, `inventario-vencimientos`, `costo-porcion`, `lista-mercado-agrupada` | Quien cocina, mercar y no quiere botar comida ni plata |
| Campo, agua y terreno | `caudal-riego`, `lluvia-captacion-techo`, `mezcla-aspersora`, `area-poligono-coordenadas`, `pendiente-terreno` | Finca, huerta, riego y medición aproximada honesta |
| Negocio y ventas | `precio-venta-margen`, `punto-reorden`, `abc-inventario`, `cotizacion-items`, `conversion-ventas` | Tienda, emprendimiento y ventas sin hoja de cálculo |
| Datos y oficina | `csv-a-json`, `json-a-csv`, `ordenar-csv-columna`, `filtrar-csv-igual`, `perfil-csv-vacios` | Oficina, reportes y limpieza de tablas |
| Texto y documentos | `ordenar-lineas-texto`, `numerar-lineas`, `reemplazar-texto`, `iniciales-nombre`, `envolver-texto` | Redacción y documentos sin modelo |
| Código y web | `color-hex-rgb-hsl`, `contraste-wcag`, `subred-cidr`, `semver-comparar`, `query-string-parse` | Desarrollo y accesibilidad web |
| Tiempo y productividad | `pomodoro-plan`, `priorizar-ice`, `estimacion-pert`, `capacidad-semana`, `vencimientos-ordenados` | Agenda realista y prioridades |
| Finanzas personales | `presupuesto-503020`, `fondo-emergencia`, `suscripciones-anual`, `precio-hora-servicio`, `flujo-caja-simple` | Bolsillo, freelance y hogar |
| Educación y estudio | `nota-necesaria`, `asistencia-porcentaje`, `plan-repaso-espaciado`, `tiempo-lectura-libro`, `escala-notas` | Estudiantes y autodidactas |
| Viajes y movilidad | `distancia-coordenadas`, `reparto-combustible`, `costo-parqueadero`, `velocidad-tramos`, `presupuesto-peajes` | Ruta, carro y presupuesto de viaje |
| Seguridad y privacidad | `entropia-clave`, `enmascarar-pii`, `detectar-pii`, `permisos-unix`, `riesgo-url` | Compartir sin exponer datos |
| Energía y ambiente | `consumo-electrico`, `bateria-respaldo`, `panel-solar-estimado`, `agua-tanque-dias`, `huella-km-factor` | Casa, respaldo y consumo consciente |

## Formulación: todo lo que puede pasar

Una herramienta local de Chase debe sobrevivir a la vida real, no
solo al ejemplo bonito:

1. **Sin internet y sin plata:** lo frecuente se resuelve local; el
   modelo y la API son para lenguaje, no para sumar, convertir,
   ordenar, filtrar ni comparar.
2. **Equipo humilde:** sin dependencias nuevas, sin cgo, sin shell,
   entradas acotadas y resultados deterministas que se pueden probar.
3. **Persona que no sabe comandos:** el catálogo anuncia cada
   herramienta con ejemplo; el agente la escoge y pide solo el dato
   que falta, sin URLs ni sintaxis de programador.
4. **Datos imperfectos:** intención clara con dato inválido devuelve
   error humano con ejemplo; nunca inventa un número para salir del
   paso. Conversación normal no se secuestra.
5. **Privacidad:** ninguna herramienta de esta ampliación envía datos
   a la red. Las de PII enmascaran y cuentan sin guardar el texto; la
   de entropía no recibe ni repite la clave, solo su longitud y
   clases.
6. **Seguridad:** sin shell, sin abrir enlaces (`riesgo-url` solo
   mira señales locales), sin tocar archivos fuera de raíz autorizada
   en las herramientas que ya lo hacían.
7. **Honestidad de factores:** precios, tasas, factores de emisión,
   eficiencia y pérdidas los declara el usuario o se marcan como
   estimación. Chase no inventa el factor de huella ni la tarifa.
8. **Límites declarados:** área por coordenadas es aproximación
   plana, no lindero legal; mezcla en aspersora recuerda seguir la
   etiqueta; finanzas y presupuesto son guías, no asesoría; nada de
   esta ampliación diagnostica ni da consejo médico o legal.
9. **Limitaciones de formato declaradas:** en `reemplazar-texto` los
   textos de buscar/reemplazar no contienen comas ni `|`.
10. **Accesibilidad:** contraste WCAG calculado de verdad, texto que
   se puede envolver y numerar, salidas en español claro y listas
   cortas que caben en Telegram y en terminal.
11. **Idioma y región:** alias en español, números con coma o punto,
    unidades y ejemplos de finca y de hogar colombiano sin sesgar el
    producto: sirve igual en cualquier país.

## Estándar de aceptación de una herramienta nueva

- Nombre único frente a todo el catálogo, familia y ejemplo que se
  ejecuta en las pruebas.
- Determinista: mismo dato, misma salida; sin reloj oculto salvo que
  el usuario pueda fijar la fecha (`hoy=`, `inicio=`).
- 0 tokens, sin red, sin shell, biblioteca estándar; dependencia
  nueva solo con puerta de licencia.
- Error humano con ejemplo cuando falta o sobra un dato.
- No secuestra conversación normal: despacho por nombre o alias
  explícito.
- Documentada en español e inglés y anunciada en `Catalog()` para
  que desktop, Telegram, terminal y Android la conozcan igual.
- Entra a la siguiente versión estable con instaladores regenerados,
  `/update` probado y servidor actualizado; ningún cambio de binario
  se anuncia como entregado sin release.

## Candidatas siguientes, sin prometer fechas

OCR y transcripción locales cuando el motor propio los sostenga,
gráficos desde CSV en más formatos, calendario con festivos por país
declarado, conversor de monedas solo con tasa declarada o fuente
citada, y plantillas de documentos de hogar y negocio. Cada una pasa
por el mismo estándar de arriba antes de entrar.
