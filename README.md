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

## Herramientas descargables (idea de Lucas, 2027-01-01)
Chase no trae un montón de herramientas: el núcleo es liviano y descarga
herramientas desde su repo oficial `iglm/chase`, carpeta `herramientas/`,
solo cuando tú lo pides explícitamente. Nada se descarga ni se ejecuta solo.

```bash
chase herramientas          # lista del repo oficial
chase instalar calculadora  # descarga + verifica SHA-256 del manifiesto
chase usar calculadora 2 + 3
chase usar contar hola campo
chase usar saludo-campo Lucas
```

Seguridad: solo host `raw.githubusercontent.com/iglm/chase` por HTTPS,
lista blanca del manifiesto, huella SHA-256 verificada antes de guardar y
antes de ejecutar desde caché, permisos declarados (`ninguno`,
`memoria-lectura`), tipos permitidos (`calculadora`, `contar`, `plantilla`)
interpretados por el núcleo — nunca código arbitrario descargado —,
caché local en `~/.chase/herramientas/` para uso offline en campo.
Sin autoaprobación: instalar es un comando tuyo, usar nunca descarga.

## Termux en tu celular (prioridad 1)
1. Instala Termux desde fuente oficial (F-Droid o GitHub termux/termux-app).
2. Copia `chase-android-arm64` a Descargas.
3. En Termux:
```bash
cp ~/storage/downloads/chase-android-arm64 ~/chase
chmod +x ~/chase
~/chase ayuda
~/chase herramientas
~/chase instalar calculadora
~/chase usar calculadora 2 + 3
```
Sin internet después de instalar: `~/chase usar calculadora 4 * 5` funciona offline desde caché.

## Linux en tu servidor (prioridad 2)
```bash
chmod +x chase-linux-amd64   # o chase-linux-arm64 según arquitectura
./chase-linux-amd64 ayuda
./chase-linux-amd64 herramientas
./chase-linux-amd64 instalar contar
./chase-linux-amd64 usar contar visita Morroazul hoy
```

## Alcance inicial: solo terminal
Por orden de Lucas (2027-01-01), inicialmente Chase es solo terminal CLI:
Termux en el celular, Linux en el servidor y Windows en el HP.
Sin interfaz gráfica ni web en esta etapa. Primero que funcione y quite
trabajo en terminal; la interfaz, si llega, será después y probada.

## Windows en tu HP (tercer perfil)
1. Copia `chase-windows.exe` a tu carpeta de usuario.
2. PowerShell:
```powershell
.\chase-windows.exe ayuda
.\chase-windows.exe herramientas
.\chase-windows.exe instalar calculadora
.\chase-windows.exe usar calculadora 2 + 3
```
