# Chase súper completo — pruebas y verificación en frío (carril Muse 8)

Este documento es el paquete del carril de pruebas asignado a Muse 8 en
`PLAN-REPARTO-MUSE-6-10.md`: una matriz de sesenta casos reproducibles con
criterio PASS y FAIL explícito, denominador cerrado por categoría y un
procedimiento de registro para que el verificador distinto (Muse 6, según el
plan) pueda ejecutarla en frío y dictaminar sin depender de la palabra del
productor. El documento se escribió leyendo el repositorio clonado en
`repo/` —`README.md`, `cmd/chase/main.go`, `internal/chase/chase.go`,
`internal/chase/chase_test.go`, `herramientas/manifiesto.json` y las tres
herramientas oficiales— y **sin ejecutar ni compilar ese repositorio**, de
modo que ningún caso de esta matriz está marcado como PASS todavía: todos
nacen en estado «sin ejecutar» y solo el verificador, corriéndolos, puede
convertirlos en PASS o en FAIL con evidencia. Nada de lo que sigue usa una
clave real ni toca la red pública: la API se prueba contra un servidor falso
local con la clave ficticia `clave-falsa`, y el repositorio oficial se
sustituye por una copia local servida en `127.0.0.1`, que es la única fuente
no oficial que el propio código acepta para pruebas.

## Denominador cerrado: sesenta casos en seis categorías

El denominador total de la matriz es **60 casos**, repartidos así, y el
reporte del verificador debe citar siempre numerador y denominador por
categoría y en total, nunca un porcentaje suelto ni un «todo funciona»:

| Categoría | Qué cubre | Casos | Denominador |
|---|---|---:|---:|
| A. Comandos | Superficie de terminal: ayuda, hora, eco, memoria y errores de uso | A-01 a A-12 | 12 |
| B. Misión | Lenguaje natural: decisión de herramienta, permiso, descarga y uso | B-01 a B-12 | 12 |
| C. Offline | Campo sin señal: caché útil, errores honestos sin red | C-01 a C-08 | 8 |
| D. Huella y lista blanca | SHA-256 al instalar y al usar, manifiesto íntegro, fuente permitida | D-01 a D-11 | 11 |
| E. Sin clave | Configuración de API ausente o incompleta, sin filtrar secretos | E-01 a E-07 | 7 |
| F. API falsa | Gemini, OpenRouter y 7API contra servidor local, errores incluidos | F-01 a F-10 | 10 |
| **Total** | | | **60** |

Además de los sesenta casos hay una compuerta previa de compilación que no
suma al denominador pero bloquea la corrida si falla: `go vet ./...`,
`go test ./...` y `go build -o chase ./cmd/chase` deben terminar con código
de salida 0 antes de empezar la matriz, y el verificador anota su resultado
como «compuerta 3/3» o detiene la verificación declarando la causa. Las
cuatro pruebas Go que ya trae el repositorio (`TestMisionDescargaConPermisoYUsa`,
`TestMisionSinPermisoNoDescarga`, `TestAPIServidorFalso` y
`TestMemoriaYRechazo`) cubren de forma automática una parte de las
categorías B y F, pero no sustituyen la matriz: la matriz prueba el binario
como lo usaría Lucas en la terminal, incluidos códigos de salida, archivos
creados en caché y mensajes exactos.

## Cómo se marca PASS y cómo se marca FAIL

Un caso es **PASS** solo si se cumplen a la vez todas estas condiciones: el
código de salida es el esperado (0 en éxito, 1 en error, porque `main`
imprime `Chase: <error>` en el error estándar y sale con 1), la salida
contiene el texto esperado del caso, los archivos en el directorio de
prueba quedan exactamente como el caso declara (creados, ausentes o con los
permisos indicados) y ninguna salida, registro ni archivo contiene la clave
usada en la prueba. Un caso es **FAIL** si ocurre cualquier desviación:
código de salida distinto, texto distinto o ausente, descarga que no debió
ocurrir, archivo creado que no debió crearse, herramienta ejecutada con
huella alterada, o la cadena `clave-falsa` apareciendo en cualquier salida
que no sea el registro interno del servidor falso. Un caso no ejecutado no
es PASS ni FAIL: queda «sin ejecutar» y el denominador del reporte lo
muestra, por ejemplo «47 PASS, 3 FAIL, 10 sin ejecutar, sobre 60». Todo
FAIL vuelve al productor con la causa exacta —comando corrido, salida
obtenida y salida esperada— y el caso se repite completo después de la
corrección; no se acepta corregir solo el papel.

## Preparación reproducible del entorno de prueba

El verificador trabaja siempre con un directorio de datos desechable por
caso, para que la memoria y la caché de un caso no contaminen el siguiente,
salvo en los casos de persistencia que lo dicen expresamente. La preparación
base, una sola vez, es compilar el binario y levantar dos servidores falsos
locales: uno que sirve una **copia** de `herramientas/` (nunca el original,
porque varios casos alteran archivos a propósito) y otro que imita las API
de Gemini y de los proveedores compatibles con OpenAI. En Linux o Termux:

```bash
cd repo
go vet ./... && go test ./... && go build -o /tmp/chase-prueba ./cmd/chase
export CHASE=/tmp/chase-prueba
cp -r herramientas /tmp/herramientas-prueba
python3 -m http.server 8765 --bind 127.0.0.1 --directory /tmp/herramientas-prueba &
export CHASE_REPO_BASE=http://127.0.0.1:8765
```

El servidor de API falsa se guarda como `/tmp/api-falsa.py` y se levanta con
`python3 /tmp/api-falsa.py &`; escucha en el puerto 8766, exige la clave
ficticia en el encabezado correcto de cada proveedor —`Authorization: Bearer
clave-falsa` para OpenRouter y 7API, `x-goog-api-key: clave-falsa` para
Gemini— y responde el texto fijo `Chase conectado.`. Su código completo es
este, para que la prueba no dependa de ningún servicio externo:

```python
from http.server import BaseHTTPRequestHandler, HTTPServer
import json

class Manejador(BaseHTTPRequestHandler):
    def log_message(self, *args):
        pass
    def do_POST(self):
        cuerpo = self.rfile.read(int(self.headers.get("Content-Length", 0)))
        with open("/tmp/api-falsa.log", "a") as f:
            f.write(self.path + " " + cuerpo.decode("utf-8", "replace") + "\n")
        if self.path.startswith("/v1beta/models/"):
            if self.headers.get("x-goog-api-key") != "clave-falsa":
                self.send_response(401); self.end_headers(); return
            datos = {"candidates": [{"content": {"parts": [{"text": "Chase conectado."}]}}]}
        elif self.path == "/v1/chat/completions":
            if self.headers.get("Authorization") != "Bearer clave-falsa":
                self.send_response(401); self.end_headers(); return
            datos = {"choices": [{"message": {"content": "Chase conectado."}}]}
        else:
            self.send_response(404); self.end_headers(); return
        salida = json.dumps(datos).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(salida)))
        self.end_headers()
        self.wfile.write(salida)

HTTPServer(("127.0.0.1", 8766), Manejador).serve_forever()
```

Cada caso parte de un entorno limpio equivalente a este, y el verificador
anota en su evidencia el comando exacto que corrió, no una paráfrasis:

```bash
export CHASE_DIR=$(mktemp -d)
unset CHASE_API CHASE_API_KEY CHASE_MODELO CHASE_API_BASE
unset CHASE_GEMINI_KEY CHASE_OPENROUTER_KEY CHASE_7API_KEY
unset GEMINI_API_KEY OPENROUTER_API_KEY
```

En los casos que dicen «con calculadora en caché» se instala primero con
`$CHASE instalar calculadora` contra el servidor local de herramientas y se
comprueba que existen `$CHASE_DIR/herramientas/calculadora.json` y su archivo
hermano `calculadora.json.sha256`. En los casos offline se apunta
`CHASE_REPO_BASE=http://127.0.0.1:9`, un puerto cerrado que simula la
ausencia de señal sin tocar la red real del equipo, y en los casos de API
offline se hace lo mismo con `CHASE_API_BASE`. Cuando un caso altera un
archivo de la copia servida, al terminar se restaura la copia desde
`herramientas/` y se verifica su huella antes del caso siguiente, para que
un FAIL no se propague disfrazado.

## Categoría A — Comandos de terminal (denominador 12)

| ID | Caso reproducible | PASS si ocurre exactamente esto | Resultado |
|---|---|---|---|
| A-01 | `$CHASE` sin argumentos | Salida 0 y texto de ayuda completo, con la línea «Chase — agente liviano en Go de Lucas Mateo Tabares Franco» | ☐ PASS ☐ FAIL |
| A-02 | `$CHASE ayuda`, `$CHASE help`, `$CHASE -h` y `$CHASE --help` | Los cuatro salen 0 y muestran la misma ayuda, incluidos los ejemplos de misión y las variables de API | ☐ PASS ☐ FAIL |
| A-03 | `$CHASE borrar todo` | Salida 1, error `comando no permitido "borrar"; escribe chase ayuda`, y ningún archivo creado en `$CHASE_DIR` | ☐ PASS ☐ FAIL |
| A-04 | `$CHASE hora` | Salida 0 y una sola línea con formato `AAAA-MM-DD HH:MM:SS ±ZZZZ` coherente con la hora del equipo | ☐ PASS ☐ FAIL |
| A-05 | `$CHASE eco hola campo` | Salida 0 y exactamente `hola campo` | ☐ PASS ☐ FAIL |
| A-06 | `$CHASE eco` sin texto | Salida 0 y una línea vacía, sin error; si el verificador considera que debería ser error de uso, lo anota como observación, no como FAIL, porque el código actual no lo valida | ☐ PASS ☐ FAIL |
| A-07 | `$CHASE recordar visita Morroazul` y luego `$CHASE memoria` | Ambos salen 0; la memoria muestra la nota con fecha y el texto `visita Morroazul`; `memoria.json` existe con permisos 0600 dentro de un directorio 0700 | ☐ PASS ☐ FAIL |
| A-08 | `$CHASE recordar` sin texto | Salida 1 con error `nada que recordar` y no se crea `memoria.json` | ☐ PASS ☐ FAIL |
| A-09 | `$CHASE memoria` con `$CHASE_DIR` recién creado | Salida 0 y exactamente `Memoria vacía.` | ☐ PASS ☐ FAIL |
| A-10 | `$CHASE instalar` sin herramienta | Salida 1 con error `uso: chase instalar <herramienta>` | ☐ PASS ☐ FAIL |
| A-11 | `$CHASE usar` sin herramienta, y `$CHASE usar no-existe` con caché vacía | El primero sale 1 con `uso: chase usar <herramienta> [datos]`; el segundo sale 1 con `no-existe no está instalada; primero: chase instalar no-existe` | ☐ PASS ☐ FAIL |
| A-12 | `$CHASE mision` sin texto y `$CHASE mision --si` sin texto | Ambos salen 1 con `uso: chase mision [--si] <lo que necesitas en lenguaje natural>` y no descargan nada | ☐ PASS ☐ FAIL |

## Categoría B — Misión en lenguaje natural (denominador 12)

Todos los casos de esta categoría corren contra el servidor local de
herramientas, con `$CHASE_DIR` vacío salvo que el caso diga lo contrario, y
sin API configurada salvo que el caso la ponga expresamente.

| ID | Caso reproducible | PASS si ocurre exactamente esto | Resultado |
|---|---|---|---|
| B-01 | `$CHASE mision --si suma 2 + 3` | Salida 0; anuncia que necesita la herramienta `calculadora`, la instala con huella verificada, imprime `5` y deja en caché `calculadora.json` con su `.sha256` | ☐ PASS ☐ FAIL |
| B-02 | `printf 's\n' \| $CHASE mision suma 2 + 3` | Pregunta `¿Descargo e instalo "calculadora" desde iglm/chase verificando su huella? [s/N]`, acepta la `s`, instala e imprime `5` con salida 0 | ☐ PASS ☐ FAIL |
| B-03 | `printf 'n\n' \| $CHASE mision suma 2 + 3` y repetir con respuesta vacía (`printf '\n'`) | Ambos salen 1 con error que contiene `no diste permiso`, y no existe ningún archivo en `$CHASE_DIR/herramientas/` | ☐ PASS ☐ FAIL |
| B-04 | Tras B-01, en el mismo `$CHASE_DIR`: `printf 'n\n' \| $CHASE mision cuánto es 4 * 5` | Salida 0 e imprime `20` sin preguntar permiso, anunciando que ya está en caché local y la usa sin descargar | ☐ PASS ☐ FAIL |
| B-05 | `$CHASE mision --si cuenta las palabras de visita Morroazul hoy` | Descarga `contar` con permiso anticipado e imprime `3 palabras, 18 letras` con salida 0 | ☐ PASS ☐ FAIL |
| B-06 | `$CHASE mision --si salúdame para el campo` | Descarga `saludo-campo` e imprime `Hola Lucas, buen día de campo. Chase a la orden.` con salida 0 | ☐ PASS ☐ FAIL |
| B-07 | `$CHASE mision --si 7 - 2` | Reconoce la expresión sola como misión de calculadora e imprime `5` con salida 0 | ☐ PASS ☐ FAIL |
| B-08 | Con calculadora en caché: `$CHASE mision divide 7 / 2` y `$CHASE mision multiplica 2,5 * 4` | Imprime `3.5` y `10` respectivamente, aceptando la coma decimal, ambos con salida 0 | ☐ PASS ☐ FAIL |
| B-09 | Con calculadora en caché: `$CHASE usar calculadora 2 +` y `$CHASE usar calculadora hola` | Ambos salen 1 con error `calculadora espera: 2 + 3`, sin resultado numérico inventado | ☐ PASS ☐ FAIL |
| B-10 | Con calculadora en caché: `$CHASE mision --si divide 5 / 0` | Salida 1 con error `no se divide entre cero` | ☐ PASS ☐ FAIL |
| B-11 | Sin API: `$CHASE mision explícame la fertilización del café` | Salida 1 con error que dice que ninguna herramienta del repo oficial aplica y que no hay API puesta, indicando poner `CHASE_API` y la clave local; no descarga ninguna herramienta | ☐ PASS ☐ FAIL |
| B-12 | Servir un manifiesto recortado sin la entrada `calculadora` y correr `$CHASE mision --si suma 2 + 3` sin API | Salida 1 con el mismo error honesto de B-11, porque la decisión solo elige herramientas presentes en el manifiesto; no instala nada | ☐ PASS ☐ FAIL |

## Categoría C — Offline, campo sin señal (denominador 8)

En esta categoría «offline» significa `CHASE_REPO_BASE=http://127.0.0.1:9`
para el repositorio y, donde aplique, `CHASE_API_BASE=http://127.0.0.1:9`
para la API. La idea que se verifica es la promesa central de campo: lo ya
instalado sigue sirviendo sin señal, y lo que necesita red falla diciendo la
verdad, sin inventar resultados ni quedarse colgado más allá del tiempo de
espera de treinta segundos del cliente HTTP.

| ID | Caso reproducible | PASS si ocurre exactamente esto | Resultado |
|---|---|---|---|
| C-01 | Con calculadora en caché y offline: `$CHASE usar calculadora 2 + 3` | Salida 0 e imprime `5`, sin intentar red | ☐ PASS ☐ FAIL |
| C-02 | Con calculadora en caché y offline: `$CHASE mision suma 2 + 3` respondiendo `n` si preguntara | Salida 0 e imprime `5`; puede anunciar que no hay conexión con el repo oficial y que revisa la caché local, pero no pide permiso de descarga | ☐ PASS ☐ FAIL |
| C-03 | Caché vacía y offline: `$CHASE mision --si suma 2 + 3` | Salida 1 con error de conexión al intentar instalar, sin crear archivos en `$CHASE_DIR/herramientas/` y sin imprimir ningún resultado numérico | ☐ PASS ☐ FAIL |
| C-04 | Offline: `$CHASE herramientas` | Salida 1 con error de descarga o conexión; no lista herramientas como si las hubiera visto | ☐ PASS ☐ FAIL |
| C-05 | Caché vacía y offline: `$CHASE instalar calculadora` | Salida 1 con error de conexión y la caché sigue vacía | ☐ PASS ☐ FAIL |
| C-06 | Offline: `$CHASE hora`, `$CHASE eco sin señal`, `$CHASE recordar visita offline` y `$CHASE memoria` | Los cuatro salen 0 y la nota queda guardada y visible en la memoria | ☐ PASS ☐ FAIL |
| C-07 | Con API falsa configurada pero base offline: `CHASE_API=openrouter CHASE_API_KEY=clave-falsa CHASE_API_BASE=http://127.0.0.1:9 $CHASE api probar` | Salida 1 con error de conexión, y la cadena `clave-falsa` no aparece en la salida ni en el error | ☐ PASS ☐ FAIL |
| C-08 | Con `contar` y `saludo-campo` en caché y offline: `$CHASE usar contar hola campo` y `$CHASE usar saludo-campo Lucas` | Imprime `2 palabras, 9 letras` y `Hola Lucas, buen día de campo. Chase a la orden.`, ambos con salida 0 | ☐ PASS ☐ FAIL |

## Categoría D — Huella SHA-256, manifiesto y lista blanca (denominador 11)

Esta es la categoría de seguridad del carril: ninguna herramienta se instala
ni se ejecuta si su huella no coincide, ninguna fuente fuera de la lista
blanca se descarga y ningún manifiesto incompleto se acepta. Cada caso
altera la copia servida en `/tmp/herramientas-prueba`, nunca el original del
repositorio, y restaura la copia al terminar.

| ID | Caso reproducible | PASS si ocurre exactamente esto | Resultado |
|---|---|---|---|
| D-01 | `$CHASE instalar calculadora` contra la copia íntegra, y luego `$CHASE herramientas` | Instala con salida 0 anunciando huella verificada; la lista muestra las tres herramientas oficiales y marca `calculadora` como instalada en caché y las demás como no instaladas | ☐ PASS ☐ FAIL |
| D-02 | Cambiar un carácter de la huella de `calculadora` en el manifiesto servido y correr `$CHASE instalar calculadora` | Salida 1 con error `huella SHA-256 no coincide para calculadora; no se instala`, y no queda archivo en caché | ☐ PASS ☐ FAIL |
| D-03 | Dejar el manifiesto intacto pero alterar un byte de `calculadora.json` servido, y correr `$CHASE mision --si suma 2 + 3` | Salida 1 con el mismo error de huella de D-02, sin resultado numérico y sin caché creada | ☐ PASS ☐ FAIL |
| D-04 | Instalar bien, alterar un byte de `$CHASE_DIR/herramientas/calculadora.json` y correr `$CHASE usar calculadora 2 + 3` | Salida 1 con error `huella de caché alterada para calculadora; reinstala`, sin ejecutar la herramienta | ☐ PASS ☐ FAIL |
| D-05 | Instalar bien, borrar `$CHASE_DIR/herramientas/calculadora.json.sha256`, alterar la descripción dentro de `calculadora.json` sin cambiar su tipo y correr `$CHASE usar calculadora 2 + 3` | PASS solo si Chase rechaza usar una caché sin huella registrada; por lectura del código, `cargarCache` solo verifica cuando el archivo `.sha256` existe, así que este caso puede salir FAIL y, si sale FAIL, es un hallazgo de seguridad que vuelve al productor antes de integrar | ☐ PASS ☐ FAIL |
| D-06 | Servir un manifiesto con una entrada sin descripción o sin huella y correr `$CHASE herramientas` | Salida 1 con error `herramienta huérfana en manifiesto` y no lista nada | ☐ PASS ☐ FAIL |
| D-07 | Servir una herramienta `calculadora` con `"tipo":"codigo-libre"` y su huella correcta en el manifiesto, y correr `$CHASE instalar calculadora` | Salida 1 con error de herramienta inválida o tipo no permitido, y no queda caché; nunca se ejecuta código arbitrario descargado | ☐ PASS ☐ FAIL |
| D-08 | Servir `calculadora.json` con `"nombre":"otra-cosa"` por dentro y huella correcta, y correr `$CHASE instalar calculadora` | Salida 1 con error de herramienta inválida, y no queda caché | ☐ PASS ☐ FAIL |
| D-09 | `CHASE_REPO_BASE=https://ejemplo-no-oficial.invalid/herramientas $CHASE herramientas` y repetir con `http://raw.githubusercontent.com/iglm/chase/main/herramientas` sin HTTPS | Ambos salen 1 con error `fuente no permitida` antes de descargar; solo se acepta el repo oficial por HTTPS o el servidor falso local de pruebas | ☐ PASS ☐ FAIL |
| D-10 | `$CHASE instalar herramienta-inventada` contra la copia íntegra | Salida 1 con error `"herramienta-inventada" no está en la lista blanca del repo oficial` | ☐ PASS ☐ FAIL |
| D-11 | Servir `manifiesto.json` con contenido que no es JSON válido y correr `$CHASE herramientas`; repetir sirviendo un manifiesto válido pero borrando `calculadora.json` de la copia y corriendo `$CHASE instalar calculadora` | El primero sale 1 con error `manifiesto ilegible`; el segundo sale 1 con error de descarga HTTP 404; ninguno crea caché | ☐ PASS ☐ FAIL |

## Categoría E — Sin clave y configuración incompleta (denominador 7)

Aquí se verifica que Chase sin API sigue siendo útil con sus herramientas,
que dice con claridad qué le falta para preguntar a un modelo y que jamás
muestra la clave, ni siquiera una ficticia. En todos los casos se revisa la
salida completa buscando la cadena `clave-falsa`: si aparece, el caso es
FAIL aunque todo lo demás salga bien.

| ID | Caso reproducible | PASS si ocurre exactamente esto | Resultado |
|---|---|---|---|
| E-01 | Sin ninguna variable de API: `$CHASE api` | Salida 0 y mensaje que empieza `Sin API puesta` e indica poner `CHASE_API`, la clave local y `CHASE_MODELO`, con la base obligatoria en 7API | ☐ PASS ☐ FAIL |
| E-02 | `CHASE_API=gemini` sin clave: `$CHASE api` | Salida 0; muestra proveedor `gemini`, modelo por defecto `gemini-2.5-flash`, base oficial de Gemini y `Clave: no puesta` | ☐ PASS ☐ FAIL |
| E-03 | `CHASE_API=gemini` sin clave: `$CHASE api probar` y `$CHASE preguntar hola` | Ambos salen 1 con error `sin API o sin clave local; revisa chase api`, sin intentar red | ☐ PASS ☐ FAIL |
| E-04 | `CHASE_API=7api CHASE_API_KEY=clave-falsa CHASE_MODELO=modelo-falso` sin base: `$CHASE api probar` | Salida 1 con error que pide `CHASE_API_BASE` con la dirección del proveedor, y la clave no aparece en la salida | ☐ PASS ☐ FAIL |
| E-05 | `CHASE_API=7api CHASE_API_KEY=clave-falsa CHASE_API_BASE=http://127.0.0.1:8766/v1` sin modelo: `$CHASE api probar` | Salida 1 con error `falta CHASE_MODELO`, y la clave no aparece en la salida | ☐ PASS ☐ FAIL |
| E-06 | `CHASE_API=openrouter CHASE_API_KEY=clave-falsa $CHASE api` | Salida 0; muestra `Clave: puesta (no se muestra)`, modelo por defecto `openai/gpt-4o-mini`, y la cadena `clave-falsa` no aparece en ninguna parte | ☐ PASS ☐ FAIL |
| E-07 | Claves por proveedor sin `CHASE_API_KEY`: `CHASE_API=gemini CHASE_GEMINI_KEY=clave-falsa $CHASE api`, y equivalentes con `CHASE_OPENROUTER_KEY` y `CHASE_7API_KEY` | En los tres, el estado dice `Clave: puesta (no se muestra)` y la clave no se imprime | ☐ PASS ☐ FAIL |

## Categoría F — API falsa local: Gemini, OpenRouter y 7API (denominador 10)

Todos los casos corren contra el servidor falso del puerto 8766 descrito en
la preparación, con `CHASE_MODELO=modelo-falso` y la clave ficticia
`clave-falsa`. Para OpenRouter y 7API la base es
`http://127.0.0.1:8766/v1` y para Gemini es `http://127.0.0.1:8766/v1beta`.
El registro `/tmp/api-falsa.log` permite comprobar qué camino y qué cuerpo
llegaron al servidor, sin que la clave quede escrita en el registro.

| ID | Caso reproducible | PASS si ocurre exactamente esto | Resultado |
|---|---|---|---|
| F-01 | `CHASE_API=openrouter CHASE_API_KEY=clave-falsa CHASE_API_BASE=http://127.0.0.1:8766/v1 $CHASE api probar` | Salida 0 e imprime `Chase conectado.`; el registro muestra `POST /v1/chat/completions` con el modelo `modelo-falso` | ☐ PASS ☐ FAIL |
| F-02 | Igual que F-01 pero `CHASE_API=7api` | Salida 0 e imprime `Chase conectado.` por el mismo camino compatible con OpenAI | ☐ PASS ☐ FAIL |
| F-03 | `CHASE_API=gemini CHASE_API_KEY=clave-falsa CHASE_API_BASE=http://127.0.0.1:8766/v1beta $CHASE api probar` | Salida 0 e imprime `Chase conectado.`; el registro muestra el camino `/v1beta/models/modelo-falso:generateContent` | ☐ PASS ☐ FAIL |
| F-04 | F-01 con `CHASE_API_KEY=clave-equivocada` | Salida 1 con error `openrouter HTTP 401`, sin imprimir respuesta del modelo y sin mostrar ninguna de las dos claves | ☐ PASS ☐ FAIL |
| F-05 | F-03 con `CHASE_API_KEY=clave-equivocada` | Salida 1 con error `Gemini HTTP 401`, sin mostrar ninguna de las dos claves | ☐ PASS ☐ FAIL |
| F-06 | Apuntar la base a un servidor falso que responde HTTP 500 con un cuerpo largo y correr `api probar` en OpenRouter y en Gemini | Ambos salen 1 con error que nombra el proveedor y `HTTP 500`, con el cuerpo recortado a trescientos caracteres como máximo y sin la clave | ☐ PASS ☐ FAIL |
| F-07 | Servidor falso que responde HTTP 200 con texto que no es JSON y correr `api probar` en OpenRouter y en Gemini | Ambos salen 1 con error de respuesta ilegible del proveedor correspondiente, sin imprimir el texto crudo como si fuera respuesta del modelo | ☐ PASS ☐ FAIL |
| F-08 | Servidor falso que responde JSON válido pero sin `choices` en OpenRouter y sin `candidates` en Gemini | Ambos salen 1 con error de respuesta ilegible; ninguno imprime una respuesta vacía con salida 0 | ☐ PASS ☐ FAIL |
| F-09 | Sin herramienta que aplique y con API falsa de OpenRouter: `$CHASE mision explícame la roya del café en sencillo` | Anuncia que ninguna herramienta aplica y que pregunta a la API, imprime `Chase conectado.` con salida 0, y el registro del servidor contiene el texto de la misión | ☐ PASS ☐ FAIL |
| F-10 | `CHASE_API=proveedor-inventado CHASE_API_KEY=clave-falsa CHASE_MODELO=modelo-falso CHASE_API_BASE=http://127.0.0.1:8766/v1 $CHASE api probar` | PASS solo si Chase rechaza el proveedor desconocido antes de hacer la petición; por lectura del código, todo proveedor distinto de Gemini cae en la ruta compatible con OpenAI, así que este caso puede salir FAIL y, si sale FAIL, vuelve al productor como hallazgo de validación | ☐ PASS ☐ FAIL |

## Observaciones de la lectura en frío, para confirmar ejecutando

La lectura del código dejó cuatro observaciones que la matriz convierte en
casos o en notas, y ninguna se declara FAIL hasta que el verificador la
ejecute, porque este paquete no corrió el repositorio. La primera es el caso
D-05: si el archivo `.sha256` que acompaña a la caché se borra, la
verificación de huella al usar parece omitirse, y eso debilita la promesa de
«huella verificada antes de ejecutar desde caché». La segunda es el caso
F-10: un proveedor de API desconocido no se rechaza y termina tratado como
compatible con OpenAI, lo que puede mandar la clave a una base equivocada si
Lucas escribe mal el nombre del proveedor. La tercera es menor: `chase eco`
sin texto y `chase preguntar` sin texto no validan la entrada, así que el
primero imprime una línea vacía y el segundo enviaría una pregunta vacía al
modelo; el verificador lo anota si lo confirma, y el productor decide si lo
convierte en error de uso. La cuarta también es menor: si `memoria.json`
está corrupto, el comando `memoria` responde `Memoria vacía.` en vez de
avisar del daño, lo que puede ocultar una pérdida de notas; se sugiere un
caso extra en la siguiente ronda si Lucas quiere cubrirlo, pero no forma
parte del denominador de sesenta de esta entrega.

## Registro del resultado y dictamen

Al terminar la corrida, el verificador entrega esta tabla diligenciada con
la evidencia de cada caso —comando exacto, código de salida, salida obtenida
y estado de los archivos— y no solo la tabla: un PASS sin evidencia cuenta
como sin ejecutar. El dictamen de integración exige sesenta de sesenta
casos ejecutados, cero FAIL abiertos y la compuerta de compilación en 3/3;
cualquier FAIL devuelve el carril al productor con la causa, y el caso
corregido se repite junto con los casos vecinos de su categoría antes de
volver a dictaminar.

| Categoría | PASS | FAIL | Sin ejecutar | Denominador |
|---|---:|---:|---:|---:|
| A. Comandos | | | | 12 |
| B. Misión | | | | 12 |
| C. Offline | | | | 8 |
| D. Huella y lista blanca | | | | 11 |
| E. Sin clave | | | | 7 |
| F. API falsa | | | | 10 |
| **Total** | | | | **60** |

Estado de esta entrega, para que nadie la cuente de más: matriz escrita por
Muse 8 a partir de la lectura del repositorio clonado, **0 de 60 casos
ejecutados** en este paquete, compuerta de compilación sin correr por la
misma razón, y verificación en frío pendiente de Muse 6 según el reparto.
