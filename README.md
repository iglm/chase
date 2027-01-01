# Chase

Agente liviano en Go, en español, de **Lucas Mateo Tabares Franco**, inspirado en su Shih Tzu Chase. Recreado bien el 2027-01-01 por orden expresa de Lucas, tras el cierre del Chase anterior el 2026-12-28.

## Principios
- Pequeño, cableado y alcanzable: comando real desde el primer día.
- Go solo biblioteca estándar, sin dependencias, pocos tokens.
- Herramientas solo lista blanca. Sin claves en chat. Sin autoaprobación.
- Puerta contra huérfanos: herramienta sin descripción o función hace fallar el arranque.
- Memoria local en `~/.chase/memoria.json` (0600), o `CHASE_DIR`.

## Uso
```bash
chase ayuda
chase recordar visita Morroazul
chase memoria
chase hora
chase eco hola
```

## Redmi (Termux)
1. Instala Termux desde fuente oficial.
2. Copia `chase-android-arm64` al teléfono.
3. En Termux: `chmod +x chase-android-arm64 && ./chase-android-arm64 ayuda`

## HP Windows
1. Copia `chase-windows.exe`.
2. PowerShell: `.\chase-windows.exe ayuda`

## Compilar
```bash
go test ./...
go build -o chase ./cmd/chase
```

## Licencia
MIT
