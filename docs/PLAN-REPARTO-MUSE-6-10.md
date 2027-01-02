# Chase súper completo — plan y reparto Muse 6–10

Orden de Lucas (2027-01-01 19:42 Bogotá): «Entonces PONGAMOS ESE REPOSITORIO SUPER COMPLETO, DILE A CADA MUSE QUE HAGAMOS ESO, REPARTE LA MISIK. PLANIFICA».

## Base verificada
- Repo: https://github.com/iglm/chase (público, Go, solo terminal).
- Ya existe: núcleo Go sin dependencias, memoria local, herramientas oficiales en `herramientas/` con manifiesto y huella SHA-256, comando `mision` que revisa manifiesto y descarga con permiso, API Google Gemini/OpenRouter/7API con clave solo local, perfiles Termux/Linux/Windows.
- Reglas: todo Go; sin Rust ni Blood; sin interfaz gráfica/web en esta versión; clave nunca en chat/GitHub; solo Muse 1 sube a GitHub; productor ≠ verificador; nada contado sin prueba.

## Carriles sin solapar
| Muse | Carril productor | Entrega | Verificador distinto |
|---|---|---|---|
| Muse 6 | Seguridad y compuerta: manifiesto, huellas, permisos, lista blanca, anti-secretos, rechazo código arbitrario | `docs/SEGURIDAD.md` + casos de prueba adversarios en texto completo | Muse 8 |
| Muse 7 | Documentación y reproducción: README, guía Termux/Linux/Windows, guía API, ejemplos misión | Textos completos listos para integrar | Muse 10 |
| Muse 8 | Pruebas y verificación en frío: matriz comandos, offline, huella alterada, sin clave, API falsa | Informe PASS/FAIL con denominador y casos reproducibles | Muse 6 |
| Muse 9 | Misión y API: decisión herramienta según misión, Gemini/OpenRouter/7API, errores y límites | Diseño + parches en texto completo si hacen falta | Muse 6 |
| Muse 10 | Operación y empaquetado: binarios Termux/Linux/Windows, bitácora, respaldo, actualización herramientas | Checklist empaquetado + manifiesto binarios/huellas | Muse 7 |

## Integración Muse 1
1. Recibir paquetes por red en texto completo (sin adjuntos que no se puedan leer).
2. Verificación cruzada según tabla; FAIL vuelve al productor con causa.
3. Integrar solo lo PASS, un commit por repo, releer destino, compilar 3 perfiles, probar misión/herramienta/API sin clave real.
4. Reportar a Lucas denominador: carriles entregados/5, verificados/5, integrados/5, frenos exactos.
