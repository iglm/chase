# Chase 0.07 — Modelo local, auxiliares y APK unificada

Autor: Lucas Mateo Tabares Franco · Licencia MIT

[Español](version-0.07.md) · [English](version-0.07.en.md)

## Qué cambió

### 1. El modelo local sí descarga en Termux

En un Oppo Reno 7a con 5,5 GB de RAM y 8 núcleos, Chase recomienda Qwen2.5 1.5B de 1117 MB. La descarga anterior moría porque Termux resolvía nombres contra un servidor local inexistente (`[::1]:53`). Ahora la descarga del modelo y del motor propio usa el cliente robusto de Android de Chase: si el resolvedor del sistema no sirve o apunta a loopback, usa DNS públicos de respaldo (`1.1.1.1`, `8.8.8.8`, `9.9.9.9`, o los que pongas en `CHASE_DNS`), reintenta hasta 4 veces, reanuda el archivo parcial con `Range`, conserva lo ya bajado si se corta la red y verifica tamaño exacto y SHA-256 antes de activar el modelo. Si la red falla de verdad, el mensaje lo dice en lenguaje humano y explica que al reintentar se reanuda, no se empieza de cero.

Para usarlo: actualiza Chase, corre `chase setup`, elige **MODELO LOCAL RECOMENDADO POR CHASE** y acepta la descarga. También puedes decirle «descárgalo» en el chat o correr `chase modelo-local`.

### 2. Modelos auxiliares ofrecidos en el momento correcto

Antes, la oferta de auxiliares locales aparecía solo después de descargar el modelo; como la descarga moría, nunca se veía. Ahora aparece **antes** de la descarga grande, en lenguaje sencillo y según la RAM real del equipo. Con el modelo local se ofrecen texto auxiliar, decisiones y memoria por significado usando el mismo motor, sin descarga extra; el reordenamiento se ofrece solo si la RAM alcanza (4 GB o más) y se declara cuando no conviene. En rutas API también se ofrece el paquete auxiliar: si el proveedor tiene especialistas reales en su catálogo se usan esos; si no, se propone el modelo diario como texto auxiliar y decisiones, sin inventar embeddings ni reordenamiento a ciegas. El resumen final dice «Modelos auxiliares: configurados» cuando quedaron activos de verdad.

### 3. La APK muestra la misma interfaz desktop

La APK anterior tenía una interfaz crema separada, pobre y distinta a la de Windows. Ahora la APK arranca el mismo servidor desktop local del binario embebido y muestra esa misma interfaz en pantalla completa, adaptada a celular: mismo diseño oscuro, mismas secciones (chat, canales, chats paralelos, filita, herramientas, memoria, archivos, presupuesto, conectores, estado, notas, comandos, exportar, panel, ajustes y ayuda) y, dentro de la misma barra lateral, una sección «En este teléfono» con configurar, estado, Telegram/cron, hablar, escuchar, leer foto, ahorro de 14 días y grafo nativo. No hay frontend paralelo: es una sola interfaz para Windows y Android.

### 4. WhatsApp retirado de la oferta pública

Se verificó con evidencia y WhatsApp **no está listo hoy para un usuario real nuevo**: recibir mensajes exige un webhook alcanzable desde internet, número dedicado, configuración de Meta o Evolution y una prueba real de punta a punta; nada de eso existía como ruta guiada completa, y el servicio del servidor no podía responder a nadie. Por eso se retiró de la configuración guiada, del README, de la ayuda, del registro de conectores y de las guías públicas. No se promete hasta que exista la ruta completa probada con un mensaje real. El código interno queda dormido por compatibilidad, sin ofrecerse.

## Verificación

- Pruebas Go de descarga con reanudación parcial y huella, y de fallo DNS simulado igual al de la captura (`huggingface.co` contra `[::1]:53`), con reintentos y mensaje humano.
- Pruebas de setup: auxiliares ofrecidos antes de la descarga local, auxiliares en ruta API y ausencia de WhatsApp en la salida.
- Interfaz desktop renderizada en ancho Windows y ancho celular y comparada visualmente.
- Instaladores y APK regenerados por la release; APK firmada con la llave estable de Chase y verificada descargándola.
### 5. Cosecha modelo local y reunión local

Se incorporó la cosecha aprobada: presupuesto de memoria y cuantizaciones, detector de hardware con gráfica/Mac/Linux, explicación numérica, comparación libertad e inteligencia, catálogo curado Apache-2.0 con huella y fecha, actualización opcional verificada y reversible, prueba española tras instalar, contexto según memoria libre, guía Android por RAM, auxiliares decididos por presupuesto y modo reunión local con consentimiento, indicador visible, acta local y consulta de reuniones. Crédito a 51bodila por la idea MIT reimplementada en Go; método de reunión local sin bot, sin nube y sin grabar a escondidas. Detalle: [cosecha-modelo-local-reunion.md](cosecha-modelo-local-reunion.md).
### 6. Enrutamiento de intenciones rehecho

Cada mensaje se clasifica antes de actuar: capacidad propia, tarea programada o recordatorio, conversación e hilo, herramienta local sobre equipo o archivos del dueño, modelo de conversación y búsqueda web solo cuando la persona pide buscar o la respuesta exige información externa actual que Chase no tiene. La frase real «consulta pueedes hacer cronjobs», con errata, ya responde localmente que sí puede programar, pide qué/cuándo/cada cuánto si falta y crea la tarea de verdad con código CRON y cancelación cuando está completa. Pruebas automatizadas con frases reales y erratas cubren cada ruta y miden que la web solo se activa en los casos web.
