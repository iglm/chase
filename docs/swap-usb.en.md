# Swap on the USB as if it were RAM? The full truth

[Español](swap-usb.md)

Short answer: **possible on Linux as an emergency cushion, but
it is not RAM and Chase alone does not need it.** Chase peaks at
~36 MB RAM (measured, see
[requerimientos-ram-cpu.en.md](requerimientos-ram-cpu.en.md));
the local model is the hungry part (0.5B ≈ 646 MB, 1.5B ≈
1,888 MB, 3B ≈ 3,596 MB measured peaks).

Swap is disk overflow: it stops the system from killing the
model process when RAM runs out (OOM), but USB flash is far
slower than RAM and wears out under constant writes. A model
living in swap crawls; it does not run.

- **Linux:** yes, with sudo, but the portable USB is usually
  exFAT for Windows/macOS/Linux compatibility, and
  exFAT/FAT32/NTFS cannot host a Linux swapfile. A dedicated
  ext4/xfs partition would be needed. Never put removable media
  in `/etc/fstab`; always `swapoff` before ejecting.
- **Windows:** no pagefile on removable media. ReadyBoost is
  disk cache, not RAM.
- **macOS:** manages internal swap itself; no USB swap.
- **Android/Termux:** no real swap without root; zram already
  compresses memory.

Better options first: a smaller model matched to real RAM,
zram, or swap on the host's internal SSD. USB swap is the last
resort.

```bash
chase swap
chase swap plan linux /media/usb/swapfile 1024 ext4
# Prints the exact commands for you to review and run with
# sudo. Chase never runs sudo/swapon itself.
```
