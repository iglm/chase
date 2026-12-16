# Chase 0.21.3 — USB swap explained honestly

[Español](version-0.21.3.md)

- New `chase swap`: assesses the host and explains swap is disk overflow, not RAM; Chase (~36 MB peak) needs none, it only cushions a local model against OOM kills.
- `chase swap plan linux /path/swapfile 1024 ext4` prints reviewable commands and rejects exFAT/FAT32/NTFS; Chase never runs sudo/swapon.
- Bilingual guide [swap-usb.en.md](swap-usb.en.md): Linux/Windows/macOS/Android, USB wear, zram and smaller models as better options.
- Installers, APK and USB package regenerated in this release.
