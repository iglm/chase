# Chase 0.15 — Cinco capacidades locales, ideas cosechadas a fondo

Lucas Mateo Tabares Franco aprobó el 2026-12-19 la cosecha de las
cinco capacidades de una publicación de X, con orden expresa de
revisar a fondo cada repositorio en su fuente real antes de
implementar. Se revisaron ripgrep (BurntSushi, Unlicense o MIT),
fd (sharkdp, MIT o Apache-2.0), ast-grep (MIT), tokei (MIT o
Apache-2.0) e hyperfine (sharkdp, MIT o Apache-2.0), licencias
verificadas en sus propios archivos. No se copió código ni se
metió ningún binario externo: las ideas se reimplementaron en Go
nativo, para que funcionen igual en Windows, Linux, macOS,
Termux y la APK, sin pedir instalaciones y a 0 tokens.

## Qué se entendió y qué se cosechó, repo por repo

**ripgrep** enseña que la velocidad viene de buscar sobre bytes
con prefiltros baratos, respetar `.gitignore` por niveles,
saltar binarios y devolver solo las líneas que coinciden.
Chase cosecha búsqueda rápida de texto en lenguaje natural
(«busca el texto "broca" en descargas»): literal por defecto,
expresión regular si se pide, smart-case, contexto corto de una
línea, cuadrilla acotada de trabajadores, reglas de exclusión
con negación, ocultos fuera salvo pedido y binarios omitidos
contados con honestidad. Se descarta su motor de regex en Rust
y sus tipos de archivo infinitos: Go busca bytes y basta.

**fd** enseña el recorrido paralelo del árbol con filtros por
nombre, extensión, tamaño y fecha, y orden determinista al
final. Chase cosecha el buscador de archivos («busca archivos
pdf de este mes en descargas», «archivos mayores de 100 KB»)
sobre el mismo recorrido. Se descarta ejecutar comandos sobre
cada resultado: en el celular del dueño eso es riesgo sin
ventaja.

**ast-grep** enseña a buscar por estructura y no por texto,
con patrones sobre el árbol sintáctico y reescritura segura.
Chase cosecha la búsqueda estructural para código Go con el
analizador nativo `go/parser` y `go/ast` («busca la función
Saluda en la carpeta proyecto», «llamadas a Saluda»): declara
funciones, métodos, tipos y llamadas sin adivinar. El renombre
masivo de una función va en dos pasos, plan primero sin tocar
nada y ejecución solo con confirmación expresa, con
verificación de formato y reversión total si algo falla. Se
descartan tree-sitter y sus gramáticas: meterlas en la APK
pesaría más que todo Chase.

**tokei** enseña la tabla declarativa de lenguajes y la máquina
de estados que distingue código, comentarios y blancos, con
comentarios anidados donde el lenguaje los permite. Chase
cosecha las estadísticas de carpeta («estadísticas de la
carpeta proyecto», «cuántas líneas de código hay») con unos
cuarenta lenguajes cercanos, conteo en paralelo sobre bytes y
honestidad que tokei no da: binarios, generados, minificados y
desconocidos se cuentan aparte y se declaran. Se descartan sus
333 lenguajes y sus formatos exóticos.

**hyperfine** enseña el método de medir: calentamiento que no
cuenta, repeticiones suficientes, mediana y variación en vez
de un número con suerte, y valores atípicos declarados. Chase
cosecha el medidor antes/después («mide 10 veces buscar
"broca" en la carpeta proyecto», «compara cuánto tarda
buscar…») solo sobre operaciones propias y seguras. Se
descarta medir comandos arbitrarios de shell: un agente en el
celular del dueño no ejecuta lo que sea para cronometrarlo.

## Medición con carpeta de miles de archivos

Corpus determinista de 6.000 archivos Go, 14.797.780 bytes, en
la máquina de medición con procesador compartido y limitado.
Buscar «broca» encontró 62 coincidencias en 62 archivos. El
tiempo de búsqueda quedó en paridad con la lectura secuencial
completa dentro del ruido de la máquina (medianas entre 123 y
253 ms según la corrida, con la secuencial entre 132 y 161 ms):
en un procesador así de limitado la cuadrilla no gana tiempo,
y se declara así. El ahorro que sí es enorme y estable es el
de tokens: si un modelo leyera los 62 archivos completos que
coinciden gastaría unos 38.300 tokens estimados, y si leyera
todo el árbol unos 3.699.445; la búsqueda devuelve solo las
líneas con contexto corto, unos 2.027 tokens estimados, unas
19 veces menos que leer los archivos que coinciden. Las
estadísticas de los 6.000 archivos tardaron 112 ms, el
buscador de archivos 24 ms y la búsqueda estructural Go
193 ms. Todo a 0 tokens de modelo.

## Seguridad y enrutamiento

Todo corre dentro de las carpetas autorizadas del dueño, con
la misma cerca de rutas sensibles de las manos locales. Buscar
en tus archivos jamás sale a la web: la ruta local gana antes
que cualquier buscador, en la línea de la 0.14. La conversación
normal y la búsqueda web explícita no se secuestran, probado
con frases reales.
