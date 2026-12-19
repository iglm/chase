# Chase 0.06

Diagnóstico real del celular y del equipo donde Chase corre. Dile en lenguaje natural «diagnostica mi celular», «repara mi celular», «mi celular está lento» o «no quiero comprar celular nuevo» y Chase activa localmente, a 0 tokens y sin llamar al modelo, una lectura real del equipo: modelo y versión de Android cuando el sistema los expone sin root, memoria RAM total y disponible, almacenamiento total y libre, batería y temperatura cuando Termux o el sistema los dejan leer, carga del procesador y las carpetas grandes que puede ver. Si un dato no se puede leer, lo dice en vez de inventarlo.

Con esos datos entrega un veredicto en español sencillo: si el celular todavía sirve y no necesitas comprar uno nuevo, qué lo está frenando de verdad y un plan de mejora ordenado de lo más fácil y seguro a lo más fuerte, distinguiendo lo que Chase puede revisar contigo con tu confirmación, lo que tocas tú en los ajustes de Android guiado paso a paso y lo que sí exige técnico. Nada se borra sin confirmación expresa y no hay comandos peligrosos.

Límites honestos: sin root no se ve la salud real de la batería ni sus ciclos, no se desinstalan aplicaciones del sistema y no se promete reparar daño físico. La prueba que lo motivó fue real: en un Oppo Reno 7a con Termux, «repara mi celular» antes se iba al modelo y volvía genérico gastando tokens; desde 0.06 esa frase se resuelve en el equipo.

🎬 **¿Prefieres verlo en video?** Ruta tutorial interactiva de 30 videos, en orden de aprendizaje y con práctica después de cada uno: [Chase desde cero — playlist de videos tutoriales](videos-tutoriales.md)
