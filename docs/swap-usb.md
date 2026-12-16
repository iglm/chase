# ¿Swap en la USB como si fuera RAM? La verdad completa

[English](swap-usb.en.md)

Respuesta corta: **se puede en Linux como colchón de emergencia,
pero no es RAM y para Chase solo no hace falta.** Chase usa
~36 MB de RAM pico (medido, ver
[requerimientos-ram-cpu.md](requerimientos-ram-cpu.md)); quien
pide memoria es el modelo local (0,5B ≈ 646 MB, 1,5B ≈ 1.888 MB,
3B ≈ 3.596 MB pico medidos).

## Qué es el swap, con ejemplo de finca

La RAM es la mesa de trabajo: todo lo que estás usando está a la
mano. El swap es guardar cajas en la bodega cuando la mesa se
llena: no pierdes nada y el trabajo no se cae, pero cada vez que
necesitas una caja caminas hasta la bodega. En una USB esa
caminata es larguísima: la RAM responde en nanosegundos y una
memoria USB típica mueve decenas de MB/s con latencia alta en
accesos pequeños. Un modelo que vive en swap no corre: se
arrastra, y además la escritura constante desgasta la memoria
flash, que tiene ciclos de borrado limitados.

Donde sí ayuda: evitar que el sistema **mate** el proceso del
modelo cuando la RAM se acaba (OOM). Es un colchón anti-caída,
no un acelerador.

## Por sistema operativo

- **Linux:** sí, con swapfile o partición swap, con `sudo`.
  La USB portable de Chase suele ir en **exFAT** para funcionar
  en Windows/macOS/Linux, y exFAT/FAT32/NTFS **no sirven** para
  swapfile de Linux: haría falta una partición ext4/xfs dedicada,
  perdiendo compatibilidad. Nunca pongas una USB removible en
  `/etc/fstab` (si falta al arrancar, el boot puede colgar) y
  siempre `swapoff` antes de retirar la memoria.
- **Windows:** no permite archivo de paginación en medios
  removibles. ReadyBoost usa la USB como caché de disco, no como
  RAM, y con SSD interno apenas aporta.
- **macOS:** gestiona su swap interno solo; no admite swap en USB.
- **Android/Termux:** sin root no hay swap real; el sistema ya
  comprime memoria (zram) por su cuenta.

## Mejores alternativas, en orden

1. **Modelo más pequeño** según la RAM real (tabla medida en
   [OFFLINE_AND_MODELS.md](OFFLINE_AND_MODELS.md)): es la
   solución que de verdad corre.
2. **zram** en Linux: swap comprimido dentro de la propia RAM,
   rápido y sin desgastar la USB.
3. **Swap en el disco interno SSD** del anfitrión, si existe.
4. **Swap en USB** solo como último colchón anti-OOM, con
   prioridad baja, sabiendo que será lento.

## Asistente en Chase (0 tokens, no ejecuta nada privilegiado)

```bash
chase swap
# Evalúa el equipo y explica si el swap aporta algo.

chase swap plan linux /media/usb/swapfile 1024 ext4
# Imprime los comandos exactos (fallocate, chmod 600, mkswap,
# swapon --priority 10, swapoff antes de retirar) para que los
# revises y los corras tú con sudo. Rechaza exFAT/FAT32/NTFS,
# rutas relativas y tamaños fuera de 256-8192 MB.
```

Chase nunca corre `sudo` ni `swapon` por su cuenta: activar swap
es una decisión del dueño del equipo anfitrión.
