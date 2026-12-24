# Chase 0.58 — Fuentes de modelo escogibles y capa agéntica sin tool-calling (M-386)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Orden de Lucas del 2026-12-23: los modelos locales deben poder venir
de Hugging Face y no solo de Ollama, el usuario escoge la fuente o
deja el modo automático con detección de su equipo, y Chase trabaja
con modelos sin capacidades agénticas apoyándose en goroutines y
scripts en Go, todo cableado. Esta versión lo implementa en Go puro
con solo la biblioteca estándar, sin dependencias nuevas.

## Escoger la fuente

`chase modelo ayuda` muestra todas las rutas y cada una se aplica de
verdad:

- **Automático** (`chase modelo automatico`): Chase detecta RAM,
  núcleos, arquitectura y GPU si se puede detectar, revisa si un
  motor local ya corre y recomienda en español completo: usar el
  motor que ya corre sin descargar nada, descargar el GGUF probado
  de Hugging Face que cabe en la RAM con el motor propio perezoso, o
  seguir con API cuando el equipo no alcanza para un modelo local
  honesto. Nada se ejecuta sin tu confirmación.
- **Hugging Face** (`chase modelo huggingface <usuario/repo>
  [archivo.gguf] [--descargar]`): consulta los metadatos públicos del
  repo, lista los archivos GGUF con su tamaño y muestra la licencia
  del modelo antes de descargar. Sin token obligatorio para repos
  públicos (`HF_TOKEN` solo viaja si tú ya lo pusiste en tu entorno
  para repos restringidos). La descarga es reanudable con Range y
  atómica (`.part` que solo se renombra cuando verifica), y comprueba
  tamaño y huella SHA-256 cuando la fuente los declara. Al terminar,
  el motor local propio lo prueba y la fuente queda persistida en
  `CHASE_MODEL_SOURCE=huggingface`.
- **Ollama** (`chase modelo ollama`) y **llama.cpp**
  (`chase modelo llamacpp`): si ya corren en tu equipo, Chase los
  detecta y los usa sin descargar nada. Si no están, guía verificada
  a la página oficial sin obligarte a instalarlos, porque la ruta
  Hugging Face con motor propio ya trabaja sin ellos.
- **API remota** (`chase modelo api`): asistente guiado para pegar tu
  clave, sin que quede en registros.
- **Determinista** (`chase modelo determinista`): sin modelo, solo
  herramientas locales en Go a cero tokens.
- **Runtime** (`chase modelo runtime`): qué motores locales hay
  detectados y la guía cuando no hay ninguno. Chase no embebe un
  motor pesado ni precarga ningún modelo al abrir: el motor propio
  se descarga verificado una sola vez y arranca perezoso en la
  primera llamada real.

En el chat vale en palabras normales: «fuentes de modelo», «modelo
automático», «usa Ollama», «descarga de Hugging Face usuario/repo
archivo.gguf», «capa agéntica». En Chase Desktop el selector vive en
Avanzado: proveedor y modelo, con repo y archivo de Hugging Face y
confirmación de licencia, sobre `GET /api/modelo/fuentes` y
`POST /api/modelo/fuente`.

## Licencias de los modelos de ejemplo

El catálogo probado que el automático recomienda solo trae licencias
comerciales claras verificadas: Qwen2.5 0.5B y Qwen2.5 1.5B en GGUF
Q4_K_M desde los repos oficiales de Qwen en Hugging Face, ambos
Apache-2.0, con tamaño exacto y huella SHA-256 comprobados antes de
usarlos. Qwen2.5 3B sigue excluido del automático porque sus pesos
son Qwen Research License, solo no comercial. Si tú escoges otro
repo de Hugging Face, Chase te muestra la licencia que la fuente
declara, la clasifica en lenguaje claro (comercial clara,
restringida o no declarada) y solo descarga tras tu confirmación
expresa de esa licencia.

## Capa agéntica para modelos sin tool-calling

`internal/agentico` pone la agencia en Go: el modelo, sea local de
Hugging Face u Ollama o una API sin herramientas nativas, solo
propone texto. El planificador determinista solo acepta planes
cerrados (JSON `{"pasos":[...]}` o líneas `HERRAMIENTA nombre
{json}`) y rechaza el texto libre; cada paso se valida contra la
lista blanca cerrada antes de ejecutar nada; lo consecuente se frena
hasta la aprobación expresa del dueño; los pasos independientes
corren en goroutines acotadas por niveles de dependencia, con
cancelación por contexto, plazo total y por paso, pánico aislado por
paso y salida recortada con límite declarado; los scripts Go y los
comandos de shell de lista blanca solo corren autorizados dentro de
una carpeta de alcance, sin metacaracteres ni rutas que escapen; el
reintento acotado solo aplica a pasos reintentables; y la
verificación posterior declara si el objetivo quedó cumplido con su
evidencia o el motivo exacto del paso que frenó. Superficies:
`chase modelo agentico [propuesta-json]` en terminal y
«plan agentico: {...}» en el chat sobre el catálogo cerrado completo
de Chase.

## Contrato para ChaseOS y el asistente

`chase doctor --json` trae ahora el bloque `modelo` con las fuentes
escogibles, la fuente configurada, la foto del equipo, la decisión
automática con su explicación, los runtimes detectados, el catálogo
probado con licencias y huellas, la declaración de sin precarga y
sin token obligatorio, y la descripción de la capa agéntica. ChaseOS
y Chase Desktop leen ese bloque para ofrecer la elección en su
asistente y aplicarla con `chase modelo <fuente>` o
`POST /api/modelo/fuente`; la licencia de Hugging Face se muestra
antes de descargar también en esa ruta, y sin confirmación no baja
nada.
