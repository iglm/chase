# Chase — operación y empaquetado

Documento del carril de operación y empaquetado (Muse 10) para Chase, el agente liviano en Go de Lucas Mateo Tabares Franco. Este texto es el procedimiento completo para compilar los binarios de Termux, Linux y Windows, generar el manifiesto de binarios con sus huellas SHA-256, llevar la bitácora de operación, respaldar y restaurar los datos locales, y actualizar las herramientas descargables sin romper la caché ni exponer claves.

## Estado honesto de partida

Este procedimiento se escribió leyendo el repositorio tal como está el 2027-01-01: módulo Go `github.com/iglm/chase`, Go 1.22 según `go.mod`, solo biblioteca estándar, sin dependencias, solo terminal, sin Rust y sin Blood. Lo que el núcleo actual ya hace y este documento da por existente es lo siguiente: guarda la memoria local en `~/.chase/memoria.json` con permisos `0600` dentro de un directorio `0700` (o en la ruta que indique la variable `CHASE_DIR`), descarga herramientas solo desde la lista blanca del manifiesto oficial `herramientas/manifiesto.json` del repositorio `iglm/chase`, verifica la huella SHA-256 de cada herramienta antes de guardarla en la caché `~/.chase/herramientas/` y vuelve a verificarla contra el archivo lateral `.sha256` antes de usarla desde caché, y lee la clave de API solo desde variables de entorno locales sin mostrarla nunca.

Lo que el núcleo actual todavía no hace, y por tanto este documento trata como procedimiento externo o como especificación pendiente de integrar y probar, es igualmente importante decirlo en claro: Chase no tiene comando de autoactualización del binario, no tiene bitácora automática de operación, no compara la huella de la herramienta en caché contra el manifiesto recién descargado cuando una misión la encuentra ya instalada, y no existe todavía un canal de distribución publicado y verificado para los binarios. Nada de eso se cuenta como hecho hasta que un verificador distinto del productor lo pruebe en cada plataforma y quede registrado con su denominador de casos.

## Artefactos oficiales y nombres canónicos

Cada entrega se empaqueta en un directorio de versión `dist/vX.Y.Z/` y contiene exactamente estos archivos, con estos nombres, para que el README, la guía de instalación y el manifiesto hablen siempre de lo mismo:

| Artefacto | Plataforma destino | GOOS | GOARCH | Obligatorio |
|---|---|---|---|---|
| `chase-android-arm64` | Termux en el Redmi de Lucas | `android` | `arm64` | Sí |
| `chase-linux-amd64` | Servidor Linux x86-64 | `linux` | `amd64` | Sí |
| `chase-linux-arm64` | Servidor o equipo Linux ARM | `linux` | `arm64` | Solo si hay equipo ARM que lo necesite |
| `chase-windows.exe` | Windows en el HP de Lucas, desde PowerShell | `windows` | `amd64` | Sí |
| `manifiesto-binarios.json` | Manifiesto de la entrega con huellas y tamaños | — | — | Sí |
| `SHA256SUMS` | Huellas en formato texto verificable con herramientas estándar | — | — | Sí |
| `LICENSE` | Licencia MIT del proyecto | — | — | Sí |

La versión vive en el nombre del directorio de entrega y en el manifiesto, no en el nombre de cada binario, porque el README ya enseña a ejecutar `~/chase`, `./chase-linux-amd64` y `.\chase-windows.exe`, y cambiar los nombres por versión obligaría a reescribir la guía en cada entrega. El núcleo actual tampoco expone una variable de versión inyectable al compilar, así que no se usa ningún `-ldflags -X` de versión: la trazabilidad de qué código produjo cada binario la da el manifiesto, que registra el commit exacto, la versión de Go y los comandos de compilación usados.

## Compilación reproducible de los binarios

La compilación la hace una sola persona o agente por entrega, desde un árbol limpio del repositorio, y solo Muse 1 sube el resultado o el código a GitHub, conforme a la regla de la casa. Antes de compilar se confirma que no hay cambios sin registrar que vayan a colarse en el binario sin quedar en el commit anotado, porque un binario que no corresponde al commit del manifiesto no se puede reproducir ni auditar después.

Requisitos previos: Go 1.22 o superior instalado en la máquina que compila, el repositorio clonado y ubicado en el commit de la entrega, y ninguna clave de API en el entorno de compilación, porque el binario no debe llevar secretos incrustados de ninguna clase. La compilación cruzada de Go no necesita compilador de C para este proyecto, y se fuerza `CGO_ENABLED=0` para obtener binarios estáticos y portables entre Termux, Linux y Windows sin depender de bibliotecas del sistema destino.

Primero se corre la verificación del código fuente, y si algo falla no se empaqueta nada hasta corregirlo:

```bash
go vet ./...
go test ./...
```

Después se compila cada perfil con las mismas banderas de reproducibilidad. La bandera `-trimpath` evita que las rutas absolutas de la máquina que compila queden dentro del binario, `-buildvcs=false` evita que el estado del control de versiones altere el resultado entre compilaciones del mismo commit, y `-ldflags="-s -w"` reduce el tamaño quitando la tabla de símbolos y la información de depuración, que un agente liviano de terminal no necesita en producción.

```bash
mkdir -p dist/vX.Y.Z

CGO_ENABLED=0 GOOS=android GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/vX.Y.Z/chase-android-arm64 ./cmd/chase
CGO_ENABLED=0 GOOS=linux   GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/vX.Y.Z/chase-linux-amd64   ./cmd/chase
CGO_ENABLED=0 GOOS=linux   GOARCH=arm64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/vX.Y.Z/chase-linux-arm64   ./cmd/chase
CGO_ENABLED=0 GOOS=windows GOARCH=amd64 go build -trimpath -buildvcs=false -ldflags="-s -w" -o dist/vX.Y.Z/chase-windows.exe     ./cmd/chase

cp LICENSE dist/vX.Y.Z/
```

Dos advertencias de operación que conviene no olvidar. La primera es que el binario de Termux se compila con `GOOS=android`, no con `GOOS=linux`, porque Android usa su propio enlazador y su propio resolvedor, y el binario de Linux puede fallar en el celular aunque la arquitectura coincida. La segunda es que compilar sin error no prueba que el binario corra en el equipo destino: cada artefacto se prueba en su plataforma real, o se declara sin probar en la bitácora de la entrega, antes de contar la entrega como completa.

## Manifiesto de binarios y huellas SHA-256

Terminado de compilar, y antes de mover ningún archivo a otro equipo, se genera el manifiesto de la entrega. El manifiesto es un archivo JSON llamado `manifiesto-binarios.json` dentro del mismo directorio `dist/vX.Y.Z/`, y registra para cada artefacto su nombre, su sistema y arquitectura destino, su tamaño exacto en bytes y su huella SHA-256 en minúsculas. También registra el contexto de producción completo, porque una huella sin contexto solo prueba que el archivo no cambió, pero no dice de qué código salió.

```json
{
  "producto": "chase",
  "version": "vX.Y.Z",
  "commit": "<hash completo del commit compilado>",
  "fecha_utc": "<AAAA-MM-DDTHH:MM:SSZ>",
  "go_version": "<salida de go version en la máquina que compiló>",
  "banderas": "CGO_ENABLED=0 -trimpath -buildvcs=false -ldflags=-s -w",
  "artefactos": [
    {
      "nombre": "chase-android-arm64",
      "goos": "android",
      "goarch": "arm64",
      "bytes": 0,
      "sha256": "<64 caracteres hexadecimales en minúscula>"
    },
    {
      "nombre": "chase-linux-amd64",
      "goos": "linux",
      "goarch": "amd64",
      "bytes": 0,
      "sha256": "<64 caracteres hexadecimales en minúscula>"
    },
    {
      "nombre": "chase-windows.exe",
      "goos": "windows",
      "goarch": "amd64",
      "bytes": 0,
      "sha256": "<64 caracteres hexadecimales en minúscula>"
    }
  ]
}
```

Junto al manifiesto se genera el archivo `SHA256SUMS` en el formato clásico de dos columnas, huella y nombre de archivo, para que cualquier persona pueda verificar la entrega con herramientas estándar sin necesidad de interpretar el JSON. En Linux y en Termux se genera y se verifica así, siempre desde dentro del directorio de la entrega para que los nombres queden relativos:

```bash
cd dist/vX.Y.Z
sha256sum chase-android-arm64 chase-linux-amd64 chase-windows.exe > SHA256SUMS
sha256sum -c SHA256SUMS
wc -c chase-android-arm64 chase-linux-amd64 chase-windows.exe
```

En Windows, desde PowerShell, la verificación equivalente de un artefacto es la siguiente, y el resultado debe coincidir carácter por carácter, sin importar mayúsculas, con la huella registrada en el manifiesto y en `SHA256SUMS`:

```powershell
Get-FileHash .\chase-windows.exe -Algorithm SHA256
(Get-Item .\chase-windows.exe).Length
```

La regla de oro de las huellas es que se calculan sobre el archivo final ya compilado y no se vuelven a tocar después: si un binario se recompila, se renombra con cambios de contenido, se comprime y se descomprime con alteración, o se copia por un canal que lo modifique, la huella cambia y hay que regenerar manifiesto y `SHA256SUMS` completos, nunca corregir una sola línea a mano. También hay que tener claro el límite de lo que una huella prueba: la huella SHA-256 garantiza integridad frente al manifiesto, es decir, que el archivo recibido es idéntico al que se midió, pero no garantiza autenticidad si el manifiesto y el binario viajaron juntos por el mismo canal comprometido. Mientras no exista firma criptográfica de entregas, el manifiesto debe viajar o confirmarse por un canal distinto y confiable, por ejemplo el repositorio oficial o un mensaje directo de Muse 1 con la huella escrita, y esa limitación queda declarada en cada entrega en vez de disimularse.

## Instalación y actualización del binario en cada plataforma

Como el núcleo actual no se autoactualiza, la actualización del binario es manual, verificada y reversible en las tres plataformas. El orden nunca se invierte: primero se recibe el archivo nuevo junto a su huella esperada, después se verifica la huella, solo entonces se reemplaza el binario anterior, y el anterior se conserva renombrado hasta que el nuevo pasa la prueba de humo. Si la huella no coincide, el archivo nuevo se borra o se aparta sin ejecutar, se anota el hecho en la bitácora y se pide de nuevo por el canal confiable, porque ejecutar un binario cuya huella no coincide es exactamente el fallo que todo este procedimiento existe para evitar.

En Termux, en el Redmi, el binario vive en el directorio personal y se actualiza así:

```bash
sha256sum chase-android-arm64
# comparar contra el manifiesto; si coincide:
cp ~/chase ~/chase.anterior 2>/dev/null || true
cp chase-android-arm64 ~/chase
chmod +x ~/chase
~/chase ayuda
~/chase hora
```

En Linux, en el servidor, el mismo cuidado con permisos de ejecución y conservación del anterior:

```bash
sha256sum chase-linux-amd64
cp ./chase-linux-amd64 ./chase-linux-amd64.anterior 2>/dev/null || true
cp chase-linux-amd64 ./chase-linux-amd64.nuevo
chmod +x ./chase-linux-amd64.nuevo
./chase-linux-amd64.nuevo ayuda
mv ./chase-linux-amd64.nuevo ./chase-linux-amd64
./chase-linux-amd64 hora
```

En Windows, desde PowerShell en el HP, teniendo en cuenta que un ejecutable en uso no se puede sobrescribir, por lo que primero se cierra cualquier Chase corriendo:

```powershell
Get-FileHash .\chase-windows.exe -Algorithm SHA256
Copy-Item .\chase-windows.exe .\chase-windows.exe.anterior -ErrorAction SilentlyContinue
.\chase-windows.exe ayuda
.\chase-windows.exe hora
```

La prueba de humo mínima después de cada actualización, en la plataforma que sea, consta de estos casos y se anota con su denominador, por ejemplo 6 de 6, sin inflar el resultado: `ayuda` muestra el texto de uso, `hora` responde con fecha y hora, `eco hola campo` devuelve el texto, `recordar` y `memoria` funcionan contra un `CHASE_DIR` temporal de prueba para no ensuciar la memoria real, `api` informa el estado sin mostrar ninguna clave, y una misión con herramienta ya en caché, como `mision suma 2 + 3`, responde sin red. Si un caso falla, se restaura el binario `.anterior`, se verifica que el restaurado responde, y la entrega queda marcada como fallida en la bitácora con la causa exacta, en vez de dejar el equipo a medias.

## Bitácora de operación

La bitácora es el registro escrito de qué se hizo con Chase en cada equipo: qué versión se instaló, con qué huella, qué herramientas se descargaron o actualizaron, qué respaldos se tomaron y qué falló. Su propósito es que cualquier problema se pueda reconstruir después sin depender de la memoria de nadie, y que el verificador de una entrega pueda revisar el denominador real de casos probados.

Como el núcleo actual no escribe bitácora automática, la bitácora de hoy es un archivo de texto que lleva la persona o el agente que opera, y la especificación para cuando se integre en el núcleo es la siguiente. La ruta propuesta es `~/.chase/bitacora.log`, dentro del mismo directorio protegido `0700` y con permisos `0600`, igual que la memoria. Cada línea registra fecha y hora con zona, equipo o plataforma, versión o commit del binario, evento, resultado y, cuando aplique, nombre de la herramienta con los primeros doce caracteres de su huella. Un ejemplo de líneas válidas sería:

```text
2027-01-01T19:50:00-05:00 termux-redmi vX.Y.Z instalacion-binario ok sha256=0123456789ab bytes=0000000
2027-01-01T19:52:10-05:00 termux-redmi vX.Y.Z herramienta calculadora instalada ok sha256=e380a040934c
2027-01-01T20:05:31-05:00 linux-servidor vX.Y.Z respaldo ok destino=respaldo-chase-2027-01-01.tar.gz sha256=abcdef012345
2027-01-01T20:11:02-05:00 windows-hp vX.Y.Z prueba-humo fallo caso=api causa=sin-clave-configurada
```

Hay datos que la bitácora nunca debe contener, ni en la versión manual ni en la automática futura: claves de API completas o parciales, el texto íntegro de misiones que puedan llevar información privada de Lucas o de terceros, notas de la memoria, ni rutas con nombres personales innecesarios. Cuando haga falta referirse a una misión, se anota su tipo general, por ejemplo misión de cálculo o misión de API, y no su contenido. La rotación propuesta, para que la bitácora no crezca sin límite en el celular, es conservar como máximo cinco archivos de un megabyte cada uno, renombrando el actual a `bitacora.log.1` y así sucesivamente al llegar al tope, y esa rotación también debe probarse antes de contarse como existente. Mientras la bitácora automática no esté integrada y probada por un verificador distinto, cada entrega y cada actualización dejan su registro manual con los mismos campos, y la ausencia de bitácora automática se declara como pendiente, no se disimula.

## Respaldo y restauración de los datos locales

Lo que vale la pena respaldar de Chase no es el binario, que se puede recompilar o volver a copiar verificando su huella, sino el directorio de datos local: `~/.chase/memoria.json` con las notas, y `~/.chase/herramientas/` con las herramientas en caché junto a sus archivos laterales `.sha256`, que permiten seguir trabajando sin red en el campo. El respaldo nunca incluye claves de API, porque las claves viven solo en variables de entorno del equipo y no deben viajar en ningún archivo de respaldo, ni siquiera cifrado sin necesidad.

En Termux y en Linux el respaldo se toma así, con fecha en el nombre y huella del propio respaldo calculada al terminar:

```bash
tar -czf respaldo-chase-$(date +%F).tar.gz -C ~ .chase
sha256sum respaldo-chase-$(date +%F).tar.gz
```

En Windows, desde PowerShell, el equivalente con compresión del directorio de datos, que por defecto vive en el perfil del usuario:

```powershell
Compress-Archive -Path "$env:USERPROFILE\.chase" -DestinationPath "respaldo-chase-$(Get-Date -Format yyyy-MM-dd).zip"
Get-FileHash "respaldo-chase-$(Get-Date -Format yyyy-MM-dd).zip" -Algorithm SHA256
```

Tres cuidados de operación hacen la diferencia entre un respaldo útil y una falsa tranquilidad. El primero es el destino: el respaldo se guarda fuera del equipo cuando sea posible, o al menos fuera del directorio que respalda, y en Termux no se deja en el almacenamiento compartido del celular si las notas de memoria son privadas, porque ese almacenamiento lo pueden leer otras aplicaciones. El segundo es la verificación: un respaldo no se cuenta como bueno hasta que se restaura en un directorio temporal de prueba, apuntando `CHASE_DIR` a ese directorio, y se comprueba que `memoria` lee las notas y que una herramienta en caché responde sin red; esa prueba de restauración se anota en la bitácora con su fecha. El tercero es la restauración real: se hace con Chase cerrado, se conserva una copia del directorio actual renombrada con fecha antes de sobrescribir, se restaura, se ajustan los permisos a `0700` en el directorio y `0600` en los archivos en Termux y Linux, y se corre la prueba de humo antes de dar el equipo por recuperado. Si la restauración falla, se vuelve al directorio conservado y se anota la causa, sin borrar ninguna de las dos copias hasta entender qué pasó.

## Actualización de herramientas descargables

Las herramientas de Chase son archivos JSON interpretados por el núcleo, nunca código arbitrario descargado, y viven en `herramientas/` del repositorio oficial con su entrada en `herramientas/manifiesto.json`: nombre, archivo, huella SHA-256, descripción y permisos. Actualizar una herramienta es, por tanto, un cambio de repositorio con la misma disciplina que un cambio de código, y solo Muse 1 lo sube a GitHub.

El procedimiento completo para publicar una herramienta nueva o una versión corregida de una existente es el siguiente. Primero se edita o se crea el archivo JSON de la herramienta, cuidando que su campo de nombre coincida con el nombre que se va a registrar y que su tipo sea uno de los permitidos por el núcleo, hoy `calculadora`, `contar` o `plantilla`. Segundo, se calcula la huella nueva del archivo final ya guardado, con `sha256sum herramientas/<archivo>.json` en Linux o Termux, o con `Get-FileHash` en Windows. Tercero, se actualiza la entrada correspondiente en `herramientas/manifiesto.json` con esa huella exacta en minúsculas y con una descripción que diga de verdad qué hace la herramienta, porque una entrada sin descripción o sin huella hace fallar la lectura del manifiesto por diseño, como puerta contra herramientas huérfanas. Cuarto, se tiene en cuenta que el campo `version` del manifiesto identifica la versión del formato del manifiesto, hoy la 1, y no se incrementa por un cambio de contenido de una herramienta; solo cambiaría si cambiara la estructura del propio manifiesto, y ese cambio exigiría actualizar también el núcleo que lo lee. Quinto, se prueban las pruebas del repositorio y un caso manual de instalación y uso contra la herramienta nueva antes de subir nada, incluyendo el caso adversario de huella alterada, que debe ser rechazado sin instalar. Sexto, Muse 1 sube el cambio en un solo commit por repositorio, relee el destino publicado y confirma que el manifiesto servido trae la huella nueva.

Del lado de cada equipo, la actualización de una herramienta ya instalada tiene hoy una particularidad que la operación debe conocer y compensar: cuando una misión encuentra la herramienta en caché, el núcleo actual la usa sin descargar y sin comparar su huella contra el manifiesto recién leído, de modo que una herramienta corregida en el repositorio no reemplaza sola a la copia vieja en caché. Por eso, después de publicar una corrección, cada equipo debe reinstalar explícitamente la herramienta con `chase instalar <herramienta>`, que sí descarga el archivo nuevo, verifica su huella contra el manifiesto y sobrescribe la caché junto con su archivo lateral `.sha256`. Inmediatamente después se prueba con `chase usar <herramienta>` y un caso conocido, y se anota en la bitácora la herramienta, la huella nueva y el resultado. La mejora de fondo, para cuando se integre en el núcleo y la verifique un agente distinto del productor, es que la misión compare la huella de la caché contra el manifiesto y pida permiso para actualizar cuando difieran; hasta que eso exista y esté probado, la reinstalación explícita es el procedimiento oficial y nadie debe suponer que la caché se actualizó sola.

Si una actualización de herramienta sale mal, la reversión sigue el mismo camino ordenado: se corrige o se revierte el archivo y su huella en el repositorio en un commit nuevo, sin reescribir la historia publicada, y cada equipo reinstala explícitamente para volver a la versión buena, verificando con el caso conocido y anotándolo en la bitácora. Borrar la caché a mano para forzar una descarga limpia es aceptable solo como último recurso, conservando antes una copia del directorio `herramientas/` si se quiere investigar el fallo, y nunca borrando la memoria en el mismo gesto, porque son cosas distintas y la memoria es el dato irremplazable.

## Lista de chequeo de entrega

Una entrega de Chase se considera completa solo cuando todos estos puntos están cumplidos y anotados, con denominador honesto de casos probados sobre casos totales, y con verificador distinto del productor en cada carril:

1. El código compilado corresponde a un commit registrado y el árbol estaba limpio al compilar.
2. `go vet ./...` y `go test ./...` pasaron sin errores antes de empaquetar.
3. Los binarios obligatorios de Termux, Linux y Windows existen en `dist/vX.Y.Z/` con los nombres canónicos, y el de Linux ARM solo si había equipo que lo necesitara.
4. `manifiesto-binarios.json` y `SHA256SUMS` se generaron después de compilar, con bytes y huellas medidos sobre los archivos finales, y `sha256sum -c SHA256SUMS` o su equivalente en Windows verificó sin discrepancias.
5. Cada binario pasó la prueba de humo en su plataforma real, o quedó declarado sin probar con la causa exacta y el freno que lo impide.
6. La actualización en cada equipo verificó la huella antes de reemplazar, conservó el binario anterior hasta pasar la prueba de humo y dejó su línea en la bitácora.
7. El respaldo de datos locales se tomó antes de cambios riesgosos, su huella quedó registrada y su restauración se probó en un directorio temporal.
8. Toda herramienta publicada o corregida tiene su huella actualizada en `herramientas/manifiesto.json`, fue reinstalada explícitamente en cada equipo y se probó con un caso conocido.
9. Ningún archivo de la entrega, del respaldo ni de la bitácora contiene claves de API ni datos privados innecesarios.
10. El reporte a Lucas dice carriles entregados, verificados e integrados sobre su denominador, con los frenos exactos de lo que no se pudo cerrar.

## Pendientes declarados de este carril

Quedan como pendientes explícitos, para no contarlos como hechos: definir y probar el canal oficial de distribución de binarios, integrar la bitácora automática con su rotación en el núcleo, hacer que la misión detecte herramienta en caché desactualizada frente al manifiesto y pida permiso para actualizarla, y evaluar la firma criptográfica de entregas para que la autenticidad no dependa solo de que el manifiesto viaje por un canal confiable. Cada uno de estos pendientes necesita su propio caso de prueba y su verificador distinto antes de pasar de esta lista al procedimiento dado por existente.
