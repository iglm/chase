# Chase — Guía completa de reproducción

**Autor de Chase: Lucas Mateo Tabares Franco.**

Esta guía explica, paso a paso y en español sencillo, cómo poner a funcionar Chase en tres sitios distintos: en un celular Android con Termux, en un computador o servidor con Linux y en un computador con Windows usando PowerShell. También explica cómo conectar Chase con un modelo de inteligencia artificial de Google Gemini, de OpenRouter o de 7API, cómo darle misiones en lenguaje natural con ejemplos reales, y cómo reproducir el mismo procedimiento para que un compañero tenga su propio Chase funcionando en su propio equipo.

Chase es un agente liviano escrito en Go que se maneja solamente desde la terminal, es decir, escribiendo comandos de texto. No tiene ventana gráfica ni página web en esta versión, y eso es a propósito: así pesa poco, arranca rápido, funciona en un celular modesto y puede trabajar en el campo incluso sin internet para las herramientas que ya tenga guardadas. Chase no necesita que instales librerías raras, porque está hecho solo con la biblioteca estándar de Go, sin dependencias externas.

Antes de empezar conviene entender la idea central de seguridad, porque toda la guía gira alrededor de ella: **tu clave de API vive únicamente en tu equipo**. Nunca la pegues en un chat, nunca la subas a GitHub, nunca la pongas dentro de un archivo del repositorio y nunca se la pases a un compañero para que «pruebe rápido». Cada persona que use Chase pone su propia clave, en su propio celular o computador, y esa clave no viaja a ninguna parte distinta del proveedor de inteligencia artificial que la persona misma escogió. Chase, además, nunca muestra la clave en pantalla: cuando le preguntas por el estado de la API, solo te dice si está puesta o si falta, sin revelar su contenido.

## 1. Qué necesitas antes de empezar

Para usar Chase necesitas solamente una de estas dos cosas: el archivo ejecutable de Chase ya compilado para tu equipo, o el código fuente junto con Go instalado para compilarlo tú mismo. Si alguien te entregó el binario, fíjate bien en el nombre, porque cada equipo usa uno distinto: para el celular Android con Termux se usa el binario de Android ARM64, para un servidor o computador Linux común se usa el de Linux AMD64 (o Linux ARM64 si la máquina es ARM), y para Windows se usa el archivo terminado en `.exe`. Si el binario no corresponde a tu equipo, el sistema simplemente se negará a ejecutarlo, y eso no significa que Chase esté dañado, sino que hay que conseguir el binario correcto o compilarlo desde el código.

Si vas a compilar desde el código fuente, necesitas Go en su versión 1.22 o superior y el repositorio oficial `iglm/chase`. La compilación es un solo comando y no descarga dependencias, porque el proyecto no las tiene. Al final de esta guía hay una sección completa de compilación cruzada, que es la forma de producir desde un solo computador los binarios para Termux, Linux y Windows.

También necesitas saber, aunque sea lo básico, cómo abrir una terminal en tu equipo y cómo moverte entre carpetas con el comando `cd`. Todo lo demás está explicado aquí con los comandos exactos para copiar y pegar, cambiando únicamente los datos que son tuyos, como tu clave y el nombre del modelo que quieras usar.

## 2. Primera comprobación en cualquier equipo

Sea cual sea el equipo, la primera prueba siempre es la misma: pedirle ayuda a Chase y comprobar que responde. En Termux y en Linux el comando se escribe con la ruta del ejecutable, por ejemplo `./chase ayuda` si estás parado en la carpeta donde está el archivo, o `~/chase ayuda` si lo guardaste en tu carpeta personal. En Windows, desde PowerShell, se escribe `.\chase-windows.exe ayuda`. Si Chase está bien puesto, te mostrará su lista de comandos en español. Después puedes probar dos comandos que no necesitan internet ni clave: `chase hora`, que muestra la hora, y `chase eco hola campo`, que repite lo que le escribas. Si esos tres comandos responden, el binario es el correcto para tu equipo y ya puedes seguir con la configuración de tu sistema.

Conviene que entiendas desde ahora la diferencia entre los comandos directos y el comando `mision`. Los comandos directos, como `chase usar calculadora 2 + 3`, ejecutan una herramienta concreta que tú ya conoces. El comando `mision`, en cambio, recibe lo que necesitas escrito en lenguaje natural, por ejemplo `chase mision suma 2 + 3`, y Chase mismo revisa el manifiesto de herramientas oficiales del repositorio, decide si alguna herramienta sirve para esa misión, te pide permiso antes de descargarla, verifica su huella SHA-256 para comprobar que el archivo no fue alterado, la guarda en su caché local y la usa. Si ninguna herramienta oficial aplica y tienes tu API configurada, Chase le pregunta a tu modelo de inteligencia artificial. Si ninguna herramienta aplica y no tienes API puesta, Chase te lo dice claramente y no inventa una respuesta.

## 3. Chase en Termux, en el celular Android

Termux es una terminal que corre dentro de Android y es la forma recomendada de llevar Chase en el bolsillo, por ejemplo en el celular que usas en el campo. El primer paso es abrir Termux y comprobar que estás en tu carpeta personal con el comando `pwd`; lo normal es que responda con una ruta dentro de `/data/data/com.termux/files/home`. Allí es donde conviene guardar el ejecutable de Chase, para encontrarlo siempre en el mismo sitio.

Si te entregaron el binario de Android ARM64, cópialo a tu carpeta personal de Termux, dale permiso de ejecución y pruébalo. Los comandos son estos, suponiendo que el archivo se llama `chase-android-arm64` y que ya está en tu carpeta personal:

```bash
cd ~
chmod +x chase-android-arm64
./chase-android-arm64 ayuda
./chase-android-arm64 hora
```

El comando `chmod +x` es el que le dice a Android «este archivo se puede ejecutar»; sin ese permiso, Termux responderá que el acceso está denegado aunque el archivo esté perfecto. Si quieres escribir simplemente `chase` en vez de la ruta completa, puedes crear un enlace con `ln -s ~/chase-android-arm64 ~/chase` o copiar el binario con ese nombre, y de ahí en adelante usar `~/chase` en todos los ejemplos de esta guía. En los ejemplos siguientes se usa `~/chase` por comodidad; si tu archivo conserva el nombre largo, reemplaza `~/chase` por `./chase-android-arm64` y todo funciona igual.

Si prefieres compilar Chase directamente en el celular, instala Go y Git dentro de Termux con `pkg install golang git`, descarga el repositorio oficial con `git clone https://github.com/iglm/chase`, entra a la carpeta con `cd chase` y compila con `go build -o ~/chase ./cmd/chase`. Compilar en el celular toma un poco más de tiempo que en un computador, pero es perfectamente posible y tiene la ventaja de que el binario queda hecho a la medida exacta de tu equipo. Antes de compilar, si quieres estar seguro de que el código está sano, corre las pruebas con `go test ./...`; esas pruebas usan un servidor falso local, así que no necesitan tu clave real ni gastan saldo de ninguna API.

Un detalle importante de Termux es que cada vez que cierras la aplicación, las variables de entorno que hayas puesto en esa sesión se pierden. Eso, lejos de ser un problema, es una protección para tu clave: si configuras la API solo para la sesión, al cerrar Termux la clave desaparece de la memoria de la terminal y nadie que tome tu celular desbloqueado la encontrará escrita en un archivo. Más adelante, en la sección de la API, se explica cómo ponerla solo para la sesión y también cómo dejarla fija si así lo decides, con los cuidados que eso exige.

## 4. Chase en Linux, en un computador o servidor

En Linux el procedimiento es prácticamente idéntico al de Termux, con la única diferencia del binario: para un computador o servidor común de 64 bits se usa el binario Linux AMD64, y para una máquina ARM, como algunos servidores pequeños o una Raspberry Pi, se usa el Linux ARM64. Copia el binario a la carpeta donde quieras tenerlo, dale permiso de ejecución y pruébalo:

```bash
cd ~
chmod +x chase-linux-amd64
./chase-linux-amd64 ayuda
./chase-linux-amd64 hora
```

Si el servidor es compartido o lo administran varias personas, piensa bien dónde dejas el binario y, sobre todo, dónde pones tu clave. Chase guarda su memoria local en la carpeta `~/.chase`, con el archivo `memoria.json` protegido con permisos `0600`, es decir, legible solo por tu usuario. Puedes cambiar esa carpeta con la variable `CHASE_DIR` si necesitas guardar los datos de Chase en otro sitio, por ejemplo en un disco de respaldo. Lo que nunca debes hacer en un servidor compartido es escribir tu clave en un archivo que otros usuarios puedan leer, ni dejarla en el historial de comandos de una sesión que otros puedan revisar; por eso la sección de la API recomienda ponerla como variable de entorno de la sesión y no como texto guardado en disco.

Para compilar en Linux, instala Go con el gestor de paquetes de tu distribución o desde la página oficial de Go, clona el repositorio `iglm/chase` y compila con `go build -o chase ./cmd/chase`. Como Chase no tiene dependencias, la compilación no necesita descargar nada más y el binario resultante es un solo archivo que puedes copiar a otro equipo Linux de la misma arquitectura sin instalar nada adicional.

## 5. Chase en Windows, con PowerShell

En Windows, Chase se usa desde PowerShell, que viene incluido en el sistema. Abre PowerShell, muévete con `cd` hasta la carpeta donde guardaste el ejecutable `chase-windows.exe` y pruébalo escribiendo el nombre con el prefijo `.\`, que en PowerShell es obligatorio para ejecutar un programa de la carpeta actual:

```powershell
cd $HOME
.\chase-windows.exe ayuda
.\chase-windows.exe hora
.\chase-windows.exe eco hola campo
```

Ese prefijo `.\` es la causa más común de confusión en Windows: si escribes solo `chase-windows.exe`, PowerShell puede responder que no reconoce el comando aunque el archivo esté justo ahí, porque por seguridad PowerShell no ejecuta programas de la carpeta actual sin que se lo digas expresamente. Con el prefijo, todo funciona. Si Windows muestra un aviso de SmartScreen la primera vez porque el ejecutable no tiene firma comercial, verifica primero que el archivo venga de la fuente esperada y que su huella coincida con la que te entregaron; solo después de esa verificación tiene sentido autorizar su ejecución. Nunca autorices un ejecutable parecido que te llegue por un canal distinto sin comprobar su origen.

Para compilar en Windows, instala Go desde su página oficial, abre PowerShell, clona el repositorio y compila con `go build -o chase-windows.exe .\cmd\chase`. El resultado es el mismo tipo de ejecutable que se describe en esta guía.

## 6. Tu API: Gemini, OpenRouter o 7API, con la clave solo en tu equipo

Chase puede trabajar sin ninguna API para todo lo que resuelven sus herramientas oficiales: sumar, contar palabras, saludar y recordar notas. La API solo hace falta cuando le pides una misión que ninguna herramienta cubre, por ejemplo que te explique un tema con tus propias palabras. En ese caso Chase necesita hablar con un modelo de inteligencia artificial, y para eso tú escoges uno de tres proveedores: Google Gemini, OpenRouter o 7API. Los tres se configuran de la misma manera, con variables de entorno, y la única diferencia práctica es que en 7API también debes indicar la dirección del servicio que te dio el proveedor, porque Chase no puede adivinarla, mientras que Gemini y OpenRouter ya traen su dirección conocida dentro del programa.

Las variables que entiende Chase son estas cuatro. La variable `CHASE_API` dice qué proveedor vas a usar y acepta los valores `gemini`, `openrouter` o `7api`. La variable `CHASE_API_KEY` lleva tu clave secreta, y también existen nombres específicos por proveedor, `CHASE_GEMINI_KEY`, `CHASE_OPENROUTER_KEY` y `CHASE_7API_KEY`, por si prefieres tener varias claves puestas y cambiar de proveedor cambiando solo `CHASE_API`. La variable `CHASE_MODELO` lleva el nombre exacto del modelo que quieres usar, tal como lo escribe tu proveedor. Y la variable `CHASE_API_BASE` lleva la dirección del servicio: es obligatoria en 7API y opcional en Gemini y OpenRouter, donde solo hace falta si tu proveedor te dio una dirección distinta de la habitual.

La regla de oro, que se repite porque es la más importante de toda la guía, es que **la clave se escribe únicamente en tu equipo, en el momento de configurar tu terminal, y no se comparte con nadie**. No la pegues en el chat con Muse ni con ninguna otra persona, no la incluyas en capturas de pantalla, no la subas a GitHub ni siquiera en un repositorio privado, y no la escribas en documentos como este. Si alguna vez sospechas que tu clave se filtró, entra a la consola de tu proveedor, revócala y crea una nueva; una clave filtrada es como una llave de la finca perdida, y la solución no es esconderla mejor sino cambiar la cerradura. En los ejemplos de esta guía la clave aparece siempre como un texto de relleno, y tú debes reemplazar ese relleno por tu clave real solo en tu terminal.

### 6.1. Configurar Gemini en Termux o Linux

Abre tu terminal y escribe estas líneas, reemplazando el texto de relleno por tu clave real de Google Gemini y confirmando que el nombre del modelo sea uno que tu cuenta tenga disponible:

```bash
export CHASE_API=gemini
export CHASE_API_KEY='pega-aqui-tu-clave-solo-en-tu-equipo'
export CHASE_MODELO=gemini-2.5-flash
~/chase api
~/chase api probar
```

El comando `chase api` te dice el estado de la configuración sin mostrar la clave, y `chase api probar` hace una llamada real y pequeña al proveedor para comprobar que la clave y el modelo funcionan. Si la prueba responde bien, ya puedes darle misiones que necesiten al modelo, por ejemplo `~/chase mision explícame la roya del café en sencillo`. Fíjate en que la clave va entre comillas sencillas: así la terminal no intenta interpretar ningún carácter especial que la clave pueda contener.

### 6.2. Configurar OpenRouter en Termux o Linux

Con OpenRouter el procedimiento es el mismo, cambiando el proveedor y escribiendo el nombre del modelo tal como lo publica OpenRouter, que normalmente incluye el nombre de la casa que lo creó, separado por una barra:

```bash
export CHASE_API=openrouter
export CHASE_API_KEY='pega-aqui-tu-clave-solo-en-tu-equipo'
export CHASE_MODELO=openai/gpt-4o-mini
./chase-linux-amd64 api
./chase-linux-amd64 api probar
```

El nombre del modelo del ejemplo es solo una muestra del formato; debes poner un modelo que exista en tu cuenta de OpenRouter y que tengas saldo o permiso para usar. Si la prueba falla con un error de modelo no encontrado, casi siempre la causa es un nombre mal escrito, y se corrige copiando el nombre exacto desde el panel de tu proveedor.

### 6.3. Configurar 7API en Termux o Linux

En 7API hay una variable adicional obligatoria, `CHASE_API_BASE`, con la dirección que te entregó el proveedor. Sin esa dirección, Chase se detendrá y te dirá que falta, en vez de intentar adivinarla:

```bash
export CHASE_API=7api
export CHASE_API_KEY='pega-aqui-tu-clave-solo-en-tu-equipo'
export CHASE_API_BASE='la-direccion-que-te-dio-el-proveedor'
export CHASE_MODELO='el-modelo-que-te-dio-el-proveedor'
~/chase api
~/chase api probar
```

Copia la dirección y el nombre del modelo exactamente como te los dio el proveedor, sin agregar ni quitar caracteres. Si el proveedor te dio la dirección con una barra al final, no te preocupes: Chase la limpia internamente antes de usarla.

### 6.4. Configurar cualquiera de los tres en Windows con PowerShell

En PowerShell las variables de entorno se ponen con la sintaxis `$env:NOMBRE="valor"`, y duran mientras esa ventana de PowerShell siga abierta. Para Gemini sería así:

```powershell
$env:CHASE_API="gemini"
$env:CHASE_API_KEY="pega-aqui-tu-clave-solo-en-tu-equipo"
$env:CHASE_MODELO="gemini-2.5-flash"
.\chase-windows.exe api
.\chase-windows.exe api probar
```

Para OpenRouter cambias el valor de `CHASE_API` por `openrouter` y pones el modelo correspondiente, y para 7API pones `CHASE_API` en `7api` y agregas la línea `$env:CHASE_API_BASE="la-direccion-que-te-dio-el-proveedor"`. Todo lo demás, incluida la regla de no compartir la clave, es exactamente igual que en Termux y en Linux.

### 6.5. ¿Clave solo para la sesión o clave fija?

La forma más segura de trabajar es poner la clave solo para la sesión, como muestran los ejemplos anteriores: escribes las líneas `export` en Termux o Linux, o las líneas `$env:` en PowerShell, usas Chase, y al cerrar la terminal la clave desaparece. El inconveniente es que hay que volver a escribirla cada vez, y eso en el campo, con prisa, puede ser incómodo. La alternativa es dejarla fija en el archivo de arranque de tu terminal: en Termux y en Linux eso significa agregar las líneas `export` a tu archivo `~/.bashrc`, y en Windows significa guardar las variables de usuario con los ajustes del sistema o con el comando de entorno de PowerShell. Si escoges dejarla fija, hazlo con los ojos abiertos: la clave quedará escrita en texto plano dentro de tu equipo, así que el equipo debe tener bloqueo de pantalla, tu usuario debe ser solo tuyo y, en Linux o Termux, el archivo que la contiene debe tener permisos `0600` para que ningún otro usuario lo lea, lo cual se logra con `chmod 600 ~/.bashrc`. En un servidor compartido o en un computador familiar sin cuentas separadas, la recomendación sigue siendo la clave solo para la sesión. Y en ningún caso, ni fija ni de sesión, la clave debe terminar dentro de una carpeta que se sincronice o se suba a GitHub.

Para borrar la clave de la sesión actual en Termux o Linux se usa `unset CHASE_API_KEY`, y en PowerShell se usa `Remove-Item Env:CHASE_API_KEY`. Después de borrarla, `chase api` debe volver a decir que no hay API puesta; esa es la comprobación de que el borrado funcionó.

## 7. Ejemplos de misión, de lo simple a lo completo

Con Chase ya respondiendo, estos ejemplos muestran el recorrido completo de una misión. Empieza por una misión que resuelve una herramienta oficial, para ver el mecanismo de permiso y descarga:

```bash
chase mision suma 2 + 3
```

La primera vez, Chase revisa el manifiesto oficial, encuentra que la herramienta calculadora sirve para esa misión y te pregunta si autorizas descargarla, mostrando una pregunta que se responde con `s` para sí o con cualquier otra cosa, incluido simplemente oprimir Enter, para no. Si respondes que sí, Chase descarga el archivo únicamente desde el repositorio oficial por HTTPS, verifica que su huella SHA-256 coincida con la publicada en el manifiesto, lo guarda en su caché local dentro de `~/.chase/herramientas/` y ejecuta el cálculo, que en este ejemplo da 5. Si respondes que no, Chase no descarga nada y te lo informa; tu «no» se respeta sin insistencia, porque Chase no se autoaprueba descargas. La segunda vez que pidas una suma, la herramienta ya estará en caché, Chase verificará de nuevo su huella antes de usarla y no necesitará internet, lo cual es exactamente lo que se necesita para trabajar en una vereda sin señal.

Si ya sabes que quieres autorizar la descarga de esa misión concreta sin que te pregunte, puedes usar la opción `--si` justo después de la palabra `mision`:

```bash
chase mision --si suma 4 + 5
```

Esa opción vale solo para esa misión y esa ejecución; no deja un permiso permanente abierto para descargas futuras. Es útil en guiones o cuando ya revisaste qué herramienta se va a bajar, pero para el uso diario la pregunta de permiso es una protección que vale la pena conservar.

Otros ejemplos con herramientas oficiales son contar palabras y saludar, que muestran que Chase escoge la herramienta según el contenido de la misión y no según un comando rígido:

```bash
chase mision cuenta las palabras de visita Morroazul hoy
chase mision salúdame para el campo
```

También puedes usar las herramientas directamente, sin pasar por la misión, cuando ya sabes cuál quieres. Primero mira qué herramientas oficiales existen con `chase herramientas`, instala la que necesites con `chase instalar calculadora` y úsala con `chase usar calculadora 2 + 3`, `chase usar contar hola campo` o `chase usar saludo-campo Lucas`. La instalación directa sigue las mismas reglas de seguridad que la misión: solo repositorio oficial, solo lista blanca del manifiesto y huella verificada antes de guardar y antes de ejecutar.

Chase también tiene memoria local para notas cortas. Con `chase recordar visita Morroazul` guardas una nota en tu equipo, y con `chase memoria` la vuelves a ver. Esa memoria vive en el archivo `~/.chase/memoria.json`, protegido con permisos `0600`, y no se sube a ninguna parte. Es memoria del equipo, no de la nube: si cambias de celular, las notas no viajan solas, y si un compañero instala su propio Chase, su memoria empieza vacía, como debe ser.

Cuando la misión no la cubre ninguna herramienta, entra tu API. Con la configuración de la sección anterior ya puesta y probada, estos ejemplos le preguntan a tu modelo:

```bash
chase mision explícame la fertilización del café
chase mision explícame la roya del café en sencillo
chase preguntar qué debo revisar antes de renovar un lote de café
```

El comando `preguntar` va directo al modelo, sin pasar por la revisión de herramientas, y sirve cuando ya sabes que quieres una respuesta de inteligencia artificial. El comando `mision`, en cambio, primero intenta resolver con una herramienta oficial, que es gratis, inmediata y funciona sin internet, y solo acude al modelo cuando ninguna herramienta aplica. Si no tienes API puesta y la misión necesita modelo, Chase te dirá que ninguna herramienta aplica y que pongas tu API con tu clave local, en vez de inventarse una respuesta; ese mensaje no es un error de Chase, es Chase siendo honesto sobre lo que le falta.

Conviene cerrar esta sección con los errores más comunes y su lectura correcta. Si ves un mensaje de permiso denegado al ejecutar el binario en Termux o Linux, falta el `chmod +x`. Si PowerShell dice que no reconoce el comando, falta el prefijo `.\`. Si la misión dice que no tienes API puesta, revisa con `chase api` que las variables estén en esa misma terminal, porque las variables de una ventana no pasan a otra ventana. Si la prueba de API falla por clave inválida, la clave quedó mal copiada o fue revocada, y se corrige pegándola de nuevo con cuidado o creando una nueva en tu proveedor. Si falla por modelo no encontrado, el nombre del modelo no coincide con el de tu proveedor. Y si una herramienta no se descarga por huella que no coincide, no fuerces nada: esa es la protección funcionando, y lo correcto es reportarlo y esperar el manifiesto corregido del repositorio oficial.

## 8. Reproducir Chase para un compañero

Reproducir Chase para un compañero significa que esa persona termine con su propio Chase funcionando en su propio equipo, con su propia clave y su propia memoria, sin que tu clave, tus notas ni tus archivos personales viajen en el proceso. Hay dos caminos legítimos para lograrlo, y conviene escoger según lo que el compañero sepa hacer.

El primer camino, el más sencillo, es entregarle el binario correcto para su equipo junto con esta guía. Tú le pasas el archivo ejecutable que corresponda, Android ARM64 si va a usar Termux en su celular, Linux AMD64 si va a usar un computador o servidor Linux, o el `.exe` si va a usar Windows, y él sigue las secciones de esta guía para su sistema: dar permiso de ejecución si aplica, probar con `ayuda`, `hora` y `eco`, configurar su API con su propia clave si quiere usar modelo, y darle su primera misión. Lo que nunca debes pasarle es tu clave, tu carpeta `~/.chase` ni tu archivo de memoria, porque eso sería entregarle tu identidad frente al proveedor y tus notas personales. Si el compañero todavía no tiene clave de ningún proveedor, puede usar Chase perfectamente con las herramientas oficiales mientras decide si crea su cuenta en Gemini, OpenRouter o 7API; la API es un complemento, no un requisito para empezar.

El segundo camino es que el compañero compile Chase desde el código fuente, lo cual es la reproducción completa y verificable del proyecto. Para eso necesita Go 1.22 o superior y seguir estos pasos en su terminal, sea Termux, Linux o PowerShell, ajustando solo el nombre del ejecutable de salida:

```bash
git clone https://github.com/iglm/chase
cd chase
go vet ./...
go test ./...
go build -o chase ./cmd/chase
./chase ayuda
```

El comando `go vet ./...` revisa el código en busca de errores comunes, `go test ./...` corre las pruebas automáticas, que usan un servidor falso local y por tanto no necesitan ninguna clave real, y `go build` produce el ejecutable. Si las pruebas pasan y el comando `ayuda` responde, el compañero reprodujo Chase de verdad, desde la fuente, sin depender de un binario que nadie sabe de dónde salió. Este es también el camino recomendado cuando el binario entregado no corresponde a la arquitectura del equipo del compañero, porque compilar en su propio equipo siempre produce el ejecutable correcto.

Si eres tú quien prepara los binarios para varios compañeros desde un solo computador, puedes compilar para todos los sistemas con compilación cruzada, que es decirle a Go para qué sistema y arquitectura debe producir el ejecutable. En Linux o Termux los comandos son estos, ejecutados dentro de la carpeta del repositorio:

```bash
GOOS=android GOARCH=arm64 go build -o chase-android-arm64 ./cmd/chase
GOOS=linux GOARCH=amd64 go build -o chase-linux-amd64 ./cmd/chase
GOOS=linux GOARCH=arm64 go build -o chase-linux-arm64 ./cmd/chase
GOOS=windows GOARCH=amd64 go build -o chase-windows.exe ./cmd/chase
```

En PowerShell, las mismas compilaciones se hacen poniendo las variables antes de cada comando, con la sintaxis `$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o chase-linux-amd64 .\cmd\chase`, y cambiando los valores para cada destino. Cuando entregues un binario compilado por ti, entrega también su huella SHA-256, que en Linux y Termux se obtiene con `sha256sum nombre-del-archivo` y en PowerShell con `Get-FileHash nombre-del-archivo`, para que el compañero pueda comprobar que el archivo que recibió es exactamente el que tú produjiste y no una copia alterada en el camino. Esa huella se comparte por un canal distinto al del archivo cuando sea posible, por ejemplo dictándola o enviándola en un mensaje separado, porque una huella que viaja pegada al archivo alterado no protege de nada.

Hay además una forma más profunda de reproducción, que es cuando un compañero quiere su propio agente derivado, con sus propias herramientas, en vez de usar el Chase oficial tal cual. En ese caso debe hacer una copia propia del repositorio, cambiar el nombre del proyecto y del módulo, poner su propio nombre como autor de su derivado sin borrar la atribución original de Lucas Mateo Tabares Franco ni la licencia MIT, y, lo más importante, apuntar la lista blanca de herramientas a su propio repositorio oficial, con su propio manifiesto y las huellas SHA-256 recalculadas de sus archivos. Esto último no es un trámite: Chase solo descarga herramientas desde el repositorio oficial que trae configurado y solo acepta los tipos de herramienta que su núcleo sabe interpretar, como calculadora, contar y plantilla, nunca código arbitrario descargado. Un derivado que cambie el repositorio de herramientas está cambiando en quién confía, y esa decisión debe ser consciente, documentada en su propio README y acompañada de las pruebas corriendo en verde antes de compartirlo con nadie. Lo que un derivado nunca debe hacer es traer claves escritas en el código, pedirle la clave a sus usuarios por chat, o desactivar la verificación de huellas para «facilitar» las descargas, porque esas tres cosas destruyen exactamente la seguridad que hace que Chase sea confiable.

## 9. Lista de comprobación final

Antes de dar por terminada la instalación, sea la tuya o la de un compañero, recorre esta lista en orden y confirma cada punto con tus propios ojos en la terminal. Primero, el comando `ayuda` responde y muestra los comandos en español. Segundo, `hora` y `eco hola campo` responden sin internet y sin clave. Tercero, una misión con herramienta, como `chase mision suma 2 + 3`, pide permiso la primera vez, descarga solo tras tu sí, verifica la huella y entrega el resultado correcto. Cuarto, la misma misión repetida funciona ya desde la caché local. Quinto, `chase api` dice correctamente si hay API puesta o no, sin mostrar jamás la clave. Sexto, si configuraste un proveedor, `chase api probar` responde bien y una misión de explicación, como `chase mision explícame la roya del café en sencillo`, entrega la respuesta de tu modelo. Séptimo, `chase recordar` y `chase memoria` guardan y muestran una nota en tu equipo. Y octavo, tu clave no quedó escrita en ningún chat, documento, captura ni repositorio, y si la dejaste fija en tu equipo, el archivo que la contiene está protegido y el equipo tiene bloqueo de pantalla.

Si todos los puntos se cumplen, Chase quedó reproducido correctamente: un agente liviano en Go, solo terminal, con herramientas oficiales verificadas por huella, memoria local privada y, cuando tú lo decides, un modelo de Gemini, OpenRouter o 7API conectado con una clave que vive únicamente en tu equipo. Esa es la forma de trabajar de Chase y la condición para compartirlo con compañeros sin compartir, por accidente, lo que nunca debe compartirse.
