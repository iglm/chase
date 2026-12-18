# Chase — conocimientos y comportamientos (0.01–0.04)

Documento público de diseño y operación de Chase, un agente personal
ligero en Go. Recoge lo aprendido al reparar su raíz, renumerar la
línea de versiones (0.01 → 0.04) e integrar búsqueda web, fallback de
modelos, documentos, plásmidos Wasm, experto de plataformas, reglas en
sombra y desktop. Sin datos personales ni de infraestructura.

## Conocimientos (20)

- P1. **La raíz manda.** 52 rutas deterministas por frase exacta,
  ganadas para pasar una batería de 1.000 casos, secuestraban en uso
  humano la conversación, la búsqueda y el documento. La corrección:
  determinista solo lo estructurado, de cálculo, archivo, comando o
  seguridad; el pedido abierto va al modelo con herramientas; la
  plantilla queda como respaldo offline.
- P2. **Una batería de plantillas no prueba un agente.** 1.000/1.000
  con holdout perfecto coexistió con 46/100 en conversaciones humanas.
  La validación válida es conversación humana y tareas pesadas reales,
  re-corridas desde cero sobre la base corregida (111/111).
- P3. **Capacidad primero.** No se capa inteligencia, pasos ni modelos
  por ahorrar tokens; lo determinista se hace en Go a 0 tokens donde
  gana. Frenos permanentes: secretos, anti-SSRF, rutas, confirmación
  destructiva y cortocircuito anti-bucle.
- P4. **Un solo modelo visible** que escala solo por dentro, conectado
  por API compatible con OpenAI o por CLI local, con el bloque de
  conexión generado completo y listo para copiar.
- P5. **Si depende de hoy, se busca antes de responder**: precio,
  clima, tipo de cambio, última versión, disponibilidad, noticias,
  horarios o stock activan el detector de intención actual antes del
  modelo, con guardas para «no busques», cálculo puro, memoria
  personal y citas entre comillas.
- P6. **Cadena de buscadores sin clave** (DuckDuckGo → Bing →
  Wikipedia), una reformulación si viene vacío y registro visible de
  ruta e intentos saneado.
- P7. **Precios es-CO con decimal exacto**: `9.500` = 9500, `9.5`
  ambiguo se rechaza, tachados y cuotas fuera, envío gratis o «no
  consta», mínimo/máximo solo sobre precios visibles disponibles,
  jerarquía oficial > tienda > marketplace > foro, y fecha, URL y
  disponibilidad exigidas. Caché de evidencia con TTL por tipo,
  backoff y circuit breaker.
- P8. **Fallback desde el catálogo vivo**, no desde lista fija: al
  agotarse la cadena configurada se consulta el catálogo de la API,
  se ordenan modelos de texto por precio y sufijos flash/mini/lite,
  se excluyen los que no son de chat y se respeta el enfriamiento.
- P9. **Probar modelos es ejecutar**, no listar: una llamada real
  mínima por modelo, con plazo, concurrencia acotada, sin fallback
  que disfrace el veredicto y final siempre con
  probados/compatibles/incompatibles/no probados.
- P10. **Documentos sin bucle**: preflight antes de encolar, formato
  no soportado declarado sin tocar la cola, idempotencia por hash,
  estado final siempre y nunca «ya lo leí» sin texto extraído. El OCR
  real se declara sin motor hasta tenerlo de verdad.
- P11. **Plásmidos Wasm**: módulos con manifiesto firmado
  (nombre/versión/SHA-256/capacidades), sandbox sin sistema de
  archivos, red, entorno ni secretos, límites solo hacia abajo del
  techo del huésped, ABI de bytes, cachés, auditoría local, registro
  con lockfile, revocación y descubrimiento en lenguaje natural. Hoy
  solo está concedida la capacidad de cálculo.
- P12. **Experto de plataformas** (Windows, macOS, Linux, Android,
  Termux, ChaseOS): instalación, arranque, supervivencia,
  actualización, desinstalación y fricción honesta, con diagnóstico
  en solo lectura a 0 tokens y medición antes/después con reversa.
- P13. **Árbitro de reglas en sombra**: propuestas con
  confianza/costo/riesgo, seguridad y anti-inyección ganando siempre,
  secretos redactados, conocimiento con fuente/vigencia/hash que
  falla cerrado, memoria con procedencia, registro hash-encadenado y
  interruptor de reversa. Observa antes de decidir; la activación es
  por familia y con evidencia.
- P14. **Desktop como centro**: estado vivo de proveedor/modelo/
  presupuesto, acciones rápidas, tokens y ruta visibles, archivos por
  arrastrar/pegar, atajos, tema, accesibilidad y botones cableados
  con guardas anti-symlink y anti-secretos.
- P15. **Auto-mejora con cuarentena**: registro redactado, umbrales,
  skill con caso y prueba, curador, memoria acotada, prohibidos
  explícitos y rollback; nunca reescribirse en silencio.
- P16. **Catálogo con fuente única de conteos** para ayuda y estado,
  y dinero en decimal exacto (0,1 × 0,1 = 0,01).
- P17. **Seguimiento sin re-preguntar**: los datos ya dados en la
  conversación se reutilizan en el turno siguiente.
- P18. **Conversación modelo-primero** con memoria por capas y
  seguimiento de estado tipado (línea condensada 0.03/0.04).
- P19. **Errores limpios**: un 503 se avisa sin cuerpos crudos ni
  códigos internos, y sin perder el mensaje.
- P20. **Estimaciones declaradas**: los «tokens evitados» por cálculo
  local son una estimación, no una medición de factura.

## Comportamientos (18)

- C1. Conversar natural y responder lo pedido; no parecer un buscador
  de resultados ni volcar estadísticas ante otra pregunta.
- C2. Buscar de verdad en la web cuando se pide en palabras
  ordinarias; la búsqueda explícita aparta el documento en hilo.
- C3. Obedecer «no busques»: memoria local citada o declaración de no
  haber buscado.
- C4. Pie de pensamientos veraz: sin fuentes citables, decirlo; nunca
  afirmar citas inexistentes.
- C5. Distinguir peligroso, imposible y sin modelo, con degradación
  servicial y plan en cada caso.
- C6. Confirmaciones de un solo uso, atadas a principal/canal/sesión/
  hash, con expiración; registro corrupto no ejecuta nada.
- C7. Git y pruebas locales con allowlist, sin shell, atados al
  workspace, con timeout y salida citada.
- C8. Enjambre con causa de fallo concreta y dependencias explícitas;
  sin modelo, plan servicial en vez de muerte silenciosa.
- C9. Cola para dar orden y desplegar subagentes en paralelo, nunca
  para secuestrar: plazo duro, anti-duplicado y final siempre.
- C10. Toda tarea termina con estado final declarado.
- C11. Todo lo nuevo, íntegramente cableado y probado extremo a
  extremo, o declarado no integrado.
- C12. Versión completa en cada cierre: bump atómico, instaladores e
  ISO de la misma versión, despliegue y verificación en destino.
- C13. Solo queda publicada la última versión; las anteriores se
  retiran tras verificar completa la nueva.
- C14. Documentación bilingüe español/inglés, el par en el mismo
  commit que lo enlaza, sin secretos.
- C15. «Subido» significa verificado en destino; un borrador se
  declara borrador.
- C16. Quien produce no se aprueba: productor, revisor en frío y
  verificador separados.
- C17. Una compuerta que siempre falla se corrige o se retira; el CI
  en rojo se declara con su causa, no se convive con él.
- C18. Lo irreversible, lo que gasta, lo que publica y las claves
  esperan confirmación expresa por pieza.

## Errores que enseñaron y sus compuertas (10)

- F1. Plantillas exactas secuestrando la conversación → conversaciones
  humanas re-corridas tras cada cambio de enrutamiento.
- F2. «Prueba cada modelo» listando en vez de ejecutar → test de
  ejecución real por modelo.
- F3. Cola serial sin plazo con misión eterna → plazo duro, final
  siempre, test de no-secuestro.
- F4. Fallback de lista fija ante un 503 → descubrimiento en catálogo
  vivo con tests de fallo y de catálogo vacío.
- F5. Caché negativa tapando el buscador apagado → negativa solo con
  buscador habilitado.
- F6. Bucle de documentos y lecturas afirmadas sin texto → preflight,
  idempotencia por hash, estado final.
- F7. Módulo existente pero no conectado al agente → descubrimiento en
  lenguaje natural probado extremo a extremo.
- F8. CI de descarga en rojo con release intermedia incompleta → no
  cerrar hasta verificar enlaces completos; declarar el rojo
  transitorio sin borrar enlaces.
- F9. Manifiesto y docs desincronizados por commits intermedios → bump
  atómico y sincronización final con sha y bytes reales.
- F10. Ruido de acuses y alertas en vacío → tests de canal y vigía
  que distingue cola vacía de parada.

## Estado honesto

La línea renumerada va en 0.04 según el registro de cierre: release
con 19 instaladores, ISO de escritorio y terminal, servicios activos
y solo la última versión publicada. Abierto y declarado: sin APK por
falta de keystore estable (nunca se firma con clave de depuración),
ISO sin prueba en hardware real, Termux sin prueba en dispositivo
físico, OCR real sin motor, plásmidos solo con capacidad de cálculo,
reglas en sombra sin activar por familia, precios comparativos desde
fragmentos de búsqueda y binarios de escritorio sin firma. La prueba
final es el uso real; ninguna batería la sustituye.
