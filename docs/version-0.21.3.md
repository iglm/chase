# Chase 0.21.3 — swap en USB explicado con honestidad

[English](version-0.21.3.en.md)

- Nuevo `chase swap`: evalúa el equipo y explica que el swap es desbordamiento a disco, no RAM; Chase (~36 MB pico) no lo necesita, solo sirve como colchón anti-OOM para un modelo local.
- `chase swap plan linux /ruta/swapfile 1024 ext4` imprime comandos revisables y rechaza exFAT/FAT32/NTFS; Chase nunca ejecuta sudo/swapon.
- Guía bilingüe [swap-usb.md](swap-usb.md): Linux/Windows/macOS/Android, desgaste USB, zram y modelo más pequeño como mejores alternativas.
- Instaladores, APK y paquete USB regenerados en esta release.
