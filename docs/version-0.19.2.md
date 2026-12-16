# Chase 0.19.2 — auditoría profunda de errores

Auditoría en tres frentes (lenguaje natural, Windows/instaladores,
herramientas y seguridad) tras los fallos reales en el PC de Lucas:
«lista los arhivos en descargas» y «en mi carpeta dedescarags».

## Corregido

- **Lista del mercado**: nombre canónico único; lo agregado «al
  mercado» se lee con «lista del mercado», «¿qué hay en la lista del
  mercado?» y «anota leche en la lista del mercado» va a la lista,
  no a una nota suelta.
- **Secuestros de ruta**: un PDF con verbo de acción (borra, copia,
  mueve, abre) va a manos locales, no a la ficha PDF; «quiero
  empezar a cultivar café» ya no cae en onboarding; el gasto en
  fertilizante ya no cae en presupuesto de tokens; «una tarea
  grande en gestión» sin verbo ya no crea encargo para Gemini;
  «borra la nota» ya no manda archivos a la papelera.
- **Manos locales**: variantes «muéstrame / dime qué hay / qué
  archivos hay / abre descargas / en mi carpeta» listan la carpeta
  correcta a 0 tokens.
- **Seguridad manos locales**: `Run` niega intérpretes
  (python/node/pwsh…), `printenv`/`env`, argumentos sensibles o
  fuera de raíces, y el hijo corre sin claves en el entorno.
  Symlinks: ancestro enlazado con cola inexistente ya no escribe
  fuera; `Search` no sigue enlaces. Papelera con nombres únicos y
  copia entre volúmenes; copiar/mover no sobrescribe en silencio;
  escritura con temporal seguro; abrir un `.exe` se rechaza como
  ejecución encubierta.
- **Configuración**: el `chase.env` del usuario gana sobre un
  `chase.env` viejo en la carpeta actual; `CHASE_UPDATE_*` nunca se
  toma de archivo; setup y cerebro viven en datos del usuario en
  Linux/macOS/Windows, no relativos a la carpeta actual.
- **Instaladores**: verifican SHA-256 contra `SHA256SUMS.txt` antes
  de expandir (Windows y Linux/macOS/Termux), PATH de la sesión
  actual siempre, segmentos exactos, temporal único, TLS 1.2 y
  chequeo de 64 bits en Windows.
- **Memoria**: tienda nula ya no tumba una pregunta abierta.

## Pruebas

Contrato de rutas extremo a extremo con las frases reales de Lucas
(`internal/agent/auditoria_test.go`) y seguridad de manos locales
(`internal/localhands/auditoria_test.go`): `go vet ./...` y
`go test ./...` verdes en servidor antes de publicar.

## Pendiente declarado

Confirmación de acciones atada por chat, verificación de encargo
firmada por Chase, reserva atómica de presupuesto y prueba
autenticada de clave en setup quedan como siguiente tanda; no se
afirman hechos.
