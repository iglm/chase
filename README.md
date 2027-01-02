# Chase

Agente liviano en Go, en español, de **Lucas Mateo Tabares Franco**, inspirado en su Shih Tzu Chase. Recreado bien el 2027-01-01 por orden expresa de Lucas, tras el cierre del Chase anterior el 2026-12-28.

## Principios
- Pequeño, cableado y alcanzable: comando real desde el primer día. Solo terminal.
- **Todo en Go, solo biblioteca estándar, sin dependencias. Sin Rust y sin Blood**: no hacen falta para un agente liviano de terminal; Rust cobraría compilación lenta y curva dura, y Blood está pausado por orden de Lucas.
- Herramientas solo lista blanca del repo oficial. Sin claves en chat ni en GitHub. Sin autoaprobación.
- Puerta contra huérfanos: herramienta sin descripción o huella en el manifiesto hace fallar la lectura.
- Memoria local en `~/.chase/memoria.json` (0600), o `CHASE_DIR`.

## Misión en lenguaje natural (cableado al repo)
Chase revisa el manifiesto de `iglm/chase`, decide si necesita descargar una herramienta, te pide permiso, verifica la huella SHA-256, la instala en caché y la usa. Si ninguna herramienta aplica y tienes API puesta, pregunta a tu modelo.

```bash
chase mision suma 2 + 3
chase mision cuenta las palabras de visita Morroazul hoy
chase mision salúdame para el campo
chase mision explícame la fertilización del café
chase mision --si suma 4 + 5    # aceptas de una la descarga de esa misión
```

## Herramientas descargables
```bash
chase herramientas
chase instalar calculadora
chase usar calculadora 2 + 3
chase usar contar hola campo
chase usar saludo-campo Lucas
chase recordar visita Morroazul
chase memoria
chase hora
chase eco hola
```
Seguridad: solo `raw.githubusercontent.com/iglm/chase` por HTTPS, lista blanca del manifiesto, huella SHA-256 verificada antes de guardar y antes de ejecutar desde caché, tipos permitidos (`calculadora`, `contar`, `plantilla`) interpretados por el núcleo — nunca código arbitrario descargado —, caché local en `~/.chase/herramientas/` para uso offline en campo.

## Tu API: Google Gemini, OpenRouter o 7API
La clave va **solo en tu equipo**, en variable de entorno. Nunca la pegues en el chat ni la subas a GitHub. Chase nunca la muestra (`chase api` solo dice si está puesta).

Variables: `CHASE_API=gemini|openrouter|7api`, `CHASE_API_KEY=tu-clave` (o `CHASE_GEMINI_KEY` / `CHASE_OPENROUTER_KEY` / `CHASE_7API_KEY`), `CHASE_MODELO=nombre`, y en 7API también `CHASE_API_BASE=` con la dirección que te dio el proveedor (OpenRouter y Gemini ya traen la suya; puedes cambiarla con `CHASE_API_BASE`).

### Termux (tu Redmi)
```bash
export CHASE_API=gemini
export CHASE_API_KEY='pega-aqui-tu-clave-solo-en-tu-celular'
export CHASE_MODELO=gemini-2.5-flash
~/chase api
~/chase api probar
~/chase mision explícame la roya del café en sencillo
```
Para OpenRouter cambia `CHASE_API=openrouter` y el modelo. Para 7API: `CHASE_API=7api`, `CHASE_API_BASE=` dirección del proveedor y `CHASE_MODELO=`.

### Linux (tu servidor)
```bash
export CHASE_API=openrouter
export CHASE_API_KEY='tu-clave-solo-en-el-servidor'
export CHASE_MODELO=openai/gpt-4o-mini
./chase-linux-amd64 api probar
```

### Windows (tu HP, PowerShell)
```powershell
$env:CHASE_API="gemini"
$env:CHASE_API_KEY="tu-clave-solo-en-tu-hp"
$env:CHASE_MODELO="gemini-2.5-flash"
.\chase-windows.exe api probar
```

## Instalar binarios (solo terminal)
- Termux: copia `chase-android-arm64`, `chmod +x`, ejecútalo.
- Linux servidor: `chase-linux-amd64` (o `chase-linux-arm64` si es ARM).
- Windows HP: `chase-windows.exe` desde PowerShell.

## Compilar y probar
```bash
go vet ./...
go test ./...
go build -o chase ./cmd/chase
```
Las pruebas usan servidor falso local: misión que descarga con permiso y usa, rechazo sin permiso, y Gemini/OpenRouter/7API sin clave real.

## Licencia
MIT
