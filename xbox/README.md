# Chase Xbox

Chase en tu Xbox, en un rincón propio: una app UWP para **Modo Desarrollador**
con interfaz de televisor y navegación completa con el control, conectada al
cerebro Chase de tu servidor (`https://chase.lucasmateo.cloud/v1`, modelo
único `chase`). Tus juegos y el modo Retail no se tocan: la app vive solo en
el espacio separado de Dev Mode.

## Qué es y qué no es (honesto)

- **Es** la pantalla nativa de Chase en la consola: conversación con
  continuidad, atajos (estado, herramientas, balance, qué hago hoy), ajustes
  de servidor y token guardados solo en la consola.
- **No es ChaseOS** ni un sistema instalado: Xbox no permite arrancar otro
  sistema ni instalar Linux por vía soportada.
- El binario Go de Chase **no corre dentro** del sandbox UWP de Xbox (el
  acceso full-trust de escritorio no existe en la consola); el cerebro sigue
  en tu servidor y la app le habla por su API. Sin internet o con el servidor
  caído, la app lo declara y no inventa respuestas.
- Límites de la plataforma: memoria de app ~1 GB (a esta app le sobra),
  archivos ≤ 2 GB, solo x64, y la app solo existe en Modo Desarrollador: al
  volver a Retail para jugar, Chase duerme; al regresar, despierta.
- El paquete va firmado con un certificado de desarrollo autofirmado
  (`CN=LucasMateoTabaresFranco`, vence 2027-12-21). La consola debe confiar
  en el `.cer` antes de instalar, como manda el sideloading.

## Instalación en un paso

Ver [INSTALACION.md](INSTALACION.md). En corto: pon la consola en Modo
Desarrollador, abre el Device Portal (`https://<IP-de-Dev-Home>:11443`),
sube primero `ChaseXbox-dev.cer` y luego `ChaseXbox-0.38.0.0-x64.msix`, y
abre **Chase Xbox** en Dev Home. La primera vez pega en Ajustes el token que
te da `/api` en Telegram.

## Construir desde Linux

```bash
pip install 'openappx[sign]'
bash scripts/build-xbox.sh
```

El script empaqueta `layout/`, firma con el certificado de `private/`
(generado una vez, nunca se sube la llave privada) y verifica el paquete.

## Estado

Paquete 0.38.0.0 x64 construido y firmado en Linux, firma y blockmap
verificados con `openappx inspect`. **Falta la prueba en la consola real**:
instalación por Device Portal y conversación desde el televisor.
