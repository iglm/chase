# TOON, Rustyard y cosecha de rendimiento

[Español](toon-rustyard-rendimiento.md) · [English](toon-rustyard-rendimiento.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Pedido de Lucas (2026-12-22): «ambos con ambos mejoremos chase» —
TOON y Rustyard dentro de Chase — y la cosecha de cinco
herramientas de rendimiento y tokens (RTK, Headroom, Caveman,
Context Mode y TOON), contrastadas contra lo que Chase ya tenía
(techo de salida de herramienta, poda de observaciones,
compactación) para no duplicar. Todas las cifras de esos
proyectos son afirmaciones suyas: aquí solo se afirman mediciones
propias, en bytes, con la estimación de tokens bytes/4 declarada
como estimación. Menos salida no es proporcionalmente menos
costo.

## TOON en Go (`internal/toon`)

Codificador y decodificador TOON (Token-Oriented Object Notation,
especificación v4.4, MIT) en Go con solo biblioteca estándar:
objetos con indentación, arrays primitivos inline
(`tags[3]: a,b,c`), arrays tabulares uniformes
(`items[2]{id,qty}:` con una fila por elemento), grupos anidados
uniformes (`orders[2]{id,customer{name,country},total}:`),
objetos tabulares con clave (`users[2:]{age,city}:` con filas
`alice: 30,Berlin`), listas con guion para lo no uniforme, arrays
y primitivos raíz. El citado es solo cuando hace falta: cadenas
que parecen número, booleano o null, vacías, con espacios en los
bordes, con coma, dos puntos, corchetes, llaves, comillas, barra
invertida o controles, o que empiezan por `-` o `#`. La ida y
vuelta JSON → TOON → JSON no pierde datos ni orden de claves, y
la decodificación estricta exige que longitudes y anchos de fila
coincidan con el encabezado.

TOON es capa de prompt, no reemplazo: JSON sigue en APIs,
almacenamiento y contratos. Los resultados uniformes que pasan
al modelo (resultados web, sesiones anteriores) van en TOON solo
si miden menos que el JSON compacto equivalente.

Mediciones propias (casos de Chase, en las pruebas del paquete):

| Caso | JSON compacto | TOON | Ahorro medido |
| --- | ---: | ---: | ---: |
| Tabla de precios (5 filas) | 539 bytes | 288 bytes | 46,6 % |
| Gestión, movimientos (6 filas) | 524 bytes | 289 bytes | 44,8 % |
| Diagnóstico de servicios (4 filas) | 303 bytes | 149 bytes | 50,8 % |
| Ejemplo de clima del README de TOON | 451 bytes | 286 bytes | 36,6 % |

Superficies: `/toon {json}` y «toon estado» en el chat,
`chase toon [archivo.json]` y `chase toon --desde-toon` en la
terminal, y la herramienta del modelo `herramienta_toon`
(`json: {...}`, `medir: {...}`, `toon: <texto>`).

## Rustyard como capacidad (`internal/rustyard`)

Rustyard es la tienda y gestor de apps Rust (MIT; CLI estática
que corre en Alpine, MCP local `rustyard mcp`, instalación
verificada por checksum por el propio Rustyard). Chase detecta
la CLI en PATH (o `CHASE_RUSTYARD_BIN`) y, si falta, lo explica
en humano con cómo obtenerla, sin instalar nada por su cuenta.

- Buscar y comparar es lectura libre: «busca alternativa rust
  para grep», «compara rust zed helix», `/rustyard buscar grep`,
  `chase rustyard buscar grep`, herramienta del modelo
  `herramienta_rustyard` con `estado`, `buscar <programa>` y
  `comparar <app> <app>`.
- Instalar exige la frase exacta del dueño con la app nombrada,
  como el freno de SMS y llamada: «confirmo instalar ripgrep con
  rustyard». Sin esa frase, o con la de otra app, no corre nada.
  Por herramienta del modelo no se instala jamás, para que el
  modelo nunca instale en silencio. En CLI:
  `chase rustyard instalar <app> --confirmo "confirmo instalar <app> con rustyard"`.
- La instalación se asienta antes de despachar en el registro de
  efectos inciertos de la 0.44 cuando hay WAL; lo incierto va a
  cuarentena y no se reintenta a ciegas.
- Ruta MCP gobernada: Chase ya trae conectores MCP stdio, así
  que Rustyard se declara como plantilla `mcp-rustyard`
  (comando `rustyard`, args `[mcp]`, desactivada por defecto) en
  el catálogo de conectores. No hay un segundo cliente MCP
  duplicado.

## Cosecha de rendimiento (`internal/compresion`)

Ideas propias en Go, sin copiar código: el compresor de RTK es
Apache-2.0 pero su proxy es BUSL-1.1 y esa parte no se adopta;
de Headroom, Caveman y Context Mode se toman las ideas con
licencia verificada antes de adoptar código, y aquí la
implementación es de la casa.

- **Compresión por familia (idea RTK):** salidas de tests, git,
  logs y builds se reducen a fallos, resumen y evidencia antes de
  entrar al contexto del modelo. Garantías: nunca más grande que
  el original, código de salida intacto en el encabezado, omisión
  declarada con conteo, bypass disponible y original completo
  recuperable por puntero («recuperar <puntero>»).
- **Herramientas, JSON y logs (idea Headroom):** JSON uniforme
  pasa por TOON sin pérdida; logs se deduplican con conteo y los
  errores quedan íntegros. La pérdida, cuando la hay, se declara
  y el original queda guardado.
- **Contexto aislado (idea Context Mode):** una salida grande se
  procesa fuera del contexto y solo entra el resumen con
  evidencia (conteos, líneas de error, coincidencias con la
  consulta, cabeza y cola) y el puntero al original.
- **Concisión interna (idea Caveman, adaptada):** solo
  razonamiento interno y mensajes entre agentes. Regla de Lucas:
  cero comunicación telegráfica con el usuario; la respuesta a
  Lucas va en oraciones completas y naturales, siempre.
- **Tablero de ahorro «gain»:** suma solo mediciones reales de
  esta casa, por familia. Se consulta con «ahorro de tokens»,
  `/gain`, `chase gain` o `herramienta_compresion` con `gain`.
  Comprimir a mano: `chase comprimir [familia]` lee la salida
  por stdin. En el bucle de herramientas, toda observación
  grande se comprime por familia antes de entrar al contexto,
  sobre el techo y la poda que ya existían: esto conserva los
  fallos que la poda cabeza/cola perdía.

Mediciones propias de los casos de prueba del paquete (salidas
realistas construidas para la prueba, declaradas como tales):

| Familia | Antes | Después | Ahorro medido |
| --- | ---: | ---: | ---: |
| tests (120 que pasan, 1 fallo) | 6.178 bytes | 263 bytes | 95,7 % |
| git diff (80 líneas) | 4.005 bytes | 486 bytes | 87,9 % |
| logs (100 repetidas, 1 error) | 5.253 bytes | 233 bytes | 95,6 % |
| build (60 pasos, 1 error) | 1.898 bytes | 1.655 bytes | 12,8 % |
| JSON tabular por TOON | 155 bytes | 72 bytes | 53,5 % |
| contexto aislado (200 líneas) | 10.731 bytes | 871 bytes | 91,9 % |

Medición con salida real de esta casa: el `go test -v` de los
tres paquetes nuevos (3.299 bytes, 65 líneas) comprimido con
`chase comprimir tests` quedó en 309 bytes (90,6 % medido),
conservando los tres `ok` y el original recuperable por puntero.

El tablero «gain» en producción acumula las mediciones reales
de cada compresión que Chase haga en uso; esas son las cifras
que valen, no las de esta tabla ni las de ningún proyecto ajeno.

## Límites honestos

Sin probar aún en el Reno7 real. Rustyard solo actúa si su CLI
está instalada en el equipo; Chase no la instala por su cuenta.
La compresión con pérdida declara lo omitido y guarda el
original, pero el resumen no sustituye leer el original cuando
la evidencia importa. ChaseOS se actualiza en su propio frente
a la versión que se publique aquí; hasta entonces sigue en su
versión anterior, declarada en cada parte.
