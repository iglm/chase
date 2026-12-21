# Chase experto en Termux: que tu Android se sienta como nuevo

[Español](termux-experto.md) · [English](termux-experto.en.md) ·
[Experto en todas las plataformas](plataformas-experto.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

## La promesa, en llano

**Que tu teléfono se sienta como nuevo**: que abra las apps sin
pensarlo, que la batería llegue a la noche y que Chase siga vivo
con la pantalla apagada. No es magia y no se promete a ciegas:
se mide antes, se toca solo lo seguro, se mide después con las
mismas reglas y se compara. Si la medición no mejora, se dice
tal cual y se revierte lo que no sirvió. Un teléfono con la
batería dañada o el almacenamiento físicamente agotado no lo
arregla ningún programa: eso es taller, y esta guía lo declara
en vez de disimularlo.

Alcance: **Android 11 a 15**, teléfonos **arm64**, marcas
**Samsung, Xiaomi, Motorola, OPPO, Realme, Vivo y Pixel**. Los
nombres exactos de los menús cambian según marca y versión; la
guía da el camino por marca y, cuando un menú no aparece con
ese nombre, se busca en Ajustes por la palabra clave indicada.

> **Honestidad de prueba:** Chase en Termux y la APK sí están
> probados en el OPPO Reno7 real del dueño (2026-12-21:
> «termux estado» con 47 de 47 capacidades y la APK importando su
> configuración, «sirvió»), pero este paquete de diagnóstico y
> limpieza segura **no está probado de punta a punta en ese
> teléfono** ni en cada modelo de cada marca. Está
> construido sobre el instalador de Termux ya existente, las
> reglas de seguridad de la casa y la documentación pública de
> cada fabricante. Lo que tu teléfono responda en la auditoría
> manda sobre lo que esta guía supone. Guía específica de
> ColorOS/Reno7: [termux-reno7-coloros.md](termux-reno7-coloros.md).

## Capa cero: seguridad antes que velocidad

La capa cero va primero y no se negocia. Sin capa cero no hay
limpieza, ni ajuste, ni debloat:

1. **Auditoría solo lectura primero.** El primer paso no cambia
   nada: mira y reporta. Ver «Tu primer éxito» abajo.
2. **Respaldo verificado.** Antes de borrar cualquier copia
   local, abre una foto y un documento desde el respaldo (nube
   o PC). Un respaldo que nunca se abrió no es respaldo.
3. **Sin root y sin proot.** Chase corre nativo en Termux como
   binario arm64; no necesita root, no necesita proot y no
   necesita desactivar ninguna protección de Android. Si una
   guía te pide root, Play Protect apagado o un APK de origen
   desconocido para «acelerar», esa guía no es esta.
4. **Descarga verificada.** El instalador comprueba el SHA-256
   del paquete contra el `SHA256SUMS.txt` de la misma release;
   sin checksum válido no instala nada y lo anterior queda
   intacto.
5. **Todo cambio, reversible y confirmado.** Caché sí, datos
   no. Desactivar sí (con su inverso), desinstalar a ciegas no.
   Cada paso que borra o desactiva lo confirmas tú; Chase guía,
   no borra tu teléfono por su cuenta.
6. **Parada inmediata** si hay batería hinchada, olor raro,
   calor sin uso ni carga, o apagones con carga: deja de
   cargarlo y ve a servicio técnico. Con la batería dañada no
   se experimenta.

## Tu primer éxito: instalar y auditar, sin tocar nada

1. Instala Termux desde F-Droid (la versión de Play Store está
   desactualizada) y, dentro de Termux, un solo comando:

   ```bash
   curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/termux.sh | sh
   ```

2. Al terminar, el instalador busca el doctor de plataforma y,
   **si existe en tu binario, corre tu primer éxito: una
   auditoría solo lectura** que no cambia nada:

   ```bash
   chase plataforma    # alias: chase termux
   ```

   El comando existe desde la **versión 0.01** de la serie nueva. Con un Chase
   anterior el instalador lo dice en llano, no falla y te deja
   el paso anotado para cuando actualices. Para saltar la
   auditoría automática: `CHASE_TERMUX_SIN_AUDITORIA=1` delante
   del comando de instalación.

3. Recién después: `chase setup` una vez, y luego `chase` o
   `chase-arranque` (wake-lock y límites de celular para seguir
   vivo con la pantalla apagada).

La auditoría reporta, sin tocar nada: versión de Android y de
Chase, arquitectura, espacio libre, memoria, batería y su
drenaje, qué apps gastan en segundo plano, si Termux tiene
permiso de batería sin restricción, red/DNS y qué recomienda
primero, ordenado por impacto y riesgo. Cada recomendación
dice si es reversible y cómo se revierte.

## Medir antes y después (la promesa se comprueba)

Anota la línea base **antes** de cambiar nada, con el teléfono
en su uso normal, y repite **24–48 horas después** en
condiciones parecidas. Sin esta tabla no hay «se siente como
nuevo» que valga:

| Qué medir | Cómo | Meta sana orientativa |
|---|---|---|
| Espacio libre | Ajustes → Almacenamiento | 10–15 % libre o más |
| Apertura de tu app más usada | Cronómetro, 3 veces, quédate con la del medio | Baja frente a la base |
| Drenaje en reposo | % de batería en una noche sin cargar, pantalla apagada | 0,3–1 %/h; más de 2 %/h es alto |
| Drenaje con pantalla | % en 1 h de uso típico | Típico 8–15 %/h; más de 20 %/h es alto |
| Calor | ¿Se calienta sin jugar ni cargar? | No |
| Chase vivo | ¿Responde tras 1 h de pantalla apagada? | Sí, con `chase-arranque` |

Si una cifra empeora tras un cambio, ese cambio se revierte y
se anota. La medición manda sobre la opinión, incluida la de
esta guía.

## El trabajo experto, en orden

### 1. Almacenamiento: el freno más común

En orden, confirmando cada borrado: papeleras de Fotos y
Archivos; Descargas e instaladores `.apk` repetidos revisados
uno a uno; videos grandes de WhatsApp (Ajustes →
Almacenamiento y datos → Administrar almacenamiento) sin
borrar chats enteros sin revisar; apps que no usas fuera; en
apps grandes que sí usas, **«Borrar caché»**. Nunca «Borrar
datos» sin saber que cierra sesión y puede perder archivos
locales, y nunca borrar carpetas `Android/data` a mano. Nada
de apps «limpiadoras» ni aceleradores de RAM: gastan batería,
meten publicidad y Android ya gestiona su memoria.

### 2. Batería: cazar al que gasta sin uso

Ajustes → Batería: si una app que casi no abres va primera en
24 h, es la sospechosa. Se actualiza, se le restringe el
segundo plano o sale. Brillo automático y apagado de pantalla
corto ayudan más que cualquier «ahorrador» de terceros.
Cargando con calor: fuera la funda y nada de cargar bajo la
almohada.

### 3. Que Android no mate a Termux, por marca

Chase en Termux solo sirve si el sistema no lo duerme. En
todas las marcas la idea es la misma: **batería sin
restricción para Termux + inicio automático permitido +
excluirlo de cualquier «limpieza»**. El camino cambia:

| Marca | Camino (busca la palabra clave si no coincide) |
|---|---|
| Samsung (One UI) | Ajustes → Aplicaciones → Termux → Batería → **Sin restricciones**; y en Cuidado del dispositivo → Batería → Límites de uso en segundo plano, que Termux **no** esté en «Apps en suspensión» ni «suspensión profunda» |
| Xiaomi (MIUI/HyperOS) | Ajustes → Aplicaciones → Termux → **Inicio automático** activado y Ahorro de batería → **Sin restricciones**; en Recientes, mantén presionado Termux y bloquea con el candado |
| Motorola | Ajustes → Aplicaciones → Termux → Batería → **Sin restricciones** (o «No optimizar»); desactiva la optimización adaptativa solo para Termux si lo sigue matando |
| OPPO / Realme (ColorOS) | Icono de Termux presionado → Información de la app → Uso de batería → actividad en segundo plano permitida; Ajustes → Aplicaciones → **Inicio automático** → Termux; candado en Recientes |
| Vivo (Funtouch/OriginOS) | Ajustes → Batería → Consumo en segundo plano → Termux **permitido**; Ajustes → Aplicaciones → Inicio automático → Termux; candado en Recientes |
| Pixel | Ajustes → Aplicaciones → Termux → Batería → **Sin restricciones**; la batería adaptativa puede seguir encendida para el resto |

Además, en todas: instala Termux:API para el wake-lock de
`chase-arranque`, y si quieres Chase al encender el teléfono,
Termux:Boot con `CHASE_TERMUX_BOOT=1` en la instalación.
Honesto: aun con todo esto, algunos fabricantes matan Termux
en segundo plano tarde o temprano. Presencia 24/7 garantizada
sigue siendo un equipo encendido en casa; el teléfono es un
gran Chase de bolsillo, no una promesa de servidor.

### 4. Actualizar y reiniciar, lo aburrido que funciona

Actualiza Android, las apps y Chase (`/update` dentro del
chat), y reinicia el teléfono una vez tras la limpieza.
Muchos «teléfonos lentos» son una app con un fallo ya corregido
en su actualización.

### 5. Debloat opcional, solo con compuerta

Quitar el relleno del fabricante es opcional y va al final,
nunca al principio: solo desactivar de forma reversible
(`pm disable-user --user 0` y su inverso `pm enable`), con
catálogo verde/rojo, plan con hash que confirmas escribiendo
la confirmación exacta, inventario fresco y respaldo
verificado. Sin compuerta no se toca ADB ni una vez. Diseño
completo: [debloat-seguro.md](debloat-seguro.md). Lo que no
está en el catálogo se bloquea igual que lo rojo.

## Lo que nunca hacemos

- Root, proot, desactivar Play Protect o instalar APK de
  origen desconocido «para optimizar».
- Desinstalar apps del sistema o desactivar telefonía,
  pantalla de inicio, teclado, permisos o servicios de Google.
- Apps limpiadoras, aceleradores de RAM o «ahorradores» de
  terceros.
- Borrar datos, chats o carpetas del sistema sin respaldo
  verificado y sin tu confirmación explícita.
- Prometer cifras sin medición antes/después.

## Reversa: volver al Chase anterior

Cada actualización que cambia el binario guarda el anterior en
`~/.local/share/chase/chase.anterior`. Volver es un comando,
descargando el instalador o con el script ya en tu Termux:

```bash
sh scripts/termux.sh revertir
```

Sin el script a mano, la reversa manual equivalente:

```bash
cp ~/.local/share/chase/chase.anterior ~/.local/share/chase/chase
chmod +x ~/.local/share/chase/chase
```

La reversa conserva `chase.anterior` intacto, guarda el
binario que reemplaza como `chase.antes-de-revertir` y retira
el marcador de versión, así que la próxima corrida del
instalador vuelve a ofrecer la última release. Tu
configuración y tu cerebro no se tocan en ningún caso.
Desinstalar: `sh ~/.local/share/chase/uninstall.sh` (conserva
configuración y cerebro).

## Si algo sale mal

- **La auditoría no existe** («comando no reconocido» o el
  instalador lo anunció): tu Chase es anterior a la serie nueva: actualiza con `/update`.
  Actualiza con `/update` o reinstalando, y corre
  `chase plataforma`.
- **Chase se muere con la pantalla apagada:** revisa la tabla
  por marca, usa `chase-arranque` y confirma que Termux:API
  está instalado. Si tu marca lo sigue matando, la auditoría lo
  reporta y la salida honesta es un equipo encendido en casa.
- **Sin red al reinstalar:** el instalador conserva el Chase ya
  instalado y sale bien; no deja nada a medias.
- **Checksum que no coincide:** no se instaló nada, a propósito.
  Vuelve a intentarlo con buena red; si persiste, no fuerces
  nada y reporta la release.

Instalación general: [instalacion.md](instalacion.md) ·
Chase como app Android: [android.md](android.md) · Experto en
Windows, macOS, Linux, Android y ChaseOS:
[plataformas-experto.md](plataformas-experto.md)
