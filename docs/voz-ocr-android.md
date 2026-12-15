# Voz y OCR nativos en Android, sin inflar tokens

[Español](voz-ocr-android.md) · [English](voz-ocr-android.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

El APK gana dos botones que trabajan **en el teléfono** y no tocan
la API del modelo: **🎙 Hablar** (dictado) y **📷 Leer foto** (OCR),
más **🔊 Escuchar** (la respuesta leída en voz alta) y **Ahorro
14 días** (la [medición real](medicion-ahorro.md)). La regla de
diseño es la de siempre: lo frecuente a 0 tokens, y nada de mandar
audio o fotos a un modelo por defecto.

## 🎙 Hablar: reconocimiento de voz del sistema

- Usa el `SpeechRecognizer` del framework de Android, sin
  dependencias nuevas. Si el teléfono ofrece reconocimiento **en el
  dispositivo** (Android 12+ con paquete de idioma), se usa ese y el
  audio no sale del teléfono. Si no, se usa el servicio de voz del
  teléfono con preferencia offline — en muchos teléfonos ese
  servicio es de Google y **puede usar internet**; Chase lo declara
  en pantalla la primera vez («Escuchando con servicio de voz del
  teléfono…») en vez de prometer offline que no controla.
- En ambos casos **no cuesta tokens de Chase**, no se guarda ningún
  archivo de audio y el permiso de micrófono se pide solo al tocar
  el botón. Sin palabra de activación ni escucha en segundo plano:
  Android no lo permite para una app así y Chase no finge que sí.
- La transcripción entra al **mismo flujo natural que el texto
  escrito**: router determinista primero. «¿Qué hora es?» hablado
  cuesta 0 tokens; «recuérdame mañana a las 7…» programa el
  recordatorio a 0 tokens; solo una pregunta abierta llega al
  modelo, con el mismo presupuesto y ledger de siempre.
- Límites honestos: calidad e idioma offline dependen del teléfono
  y del fabricante; sin servicio de voz o sin paquete de español,
  Chase lo dice en lenguaje claro y pide escribirlo. La nota de voz
  de Telegram/WhatsApp sigue existiendo (transcripción STT por API,
  cobrada por minuto y declarada); el dictado del APK es la vía
  gratis cuando tienes el teléfono en la mano.

## 🔊 Escuchar: voz local

`TextToSpeech` del framework, 100 % local, 0 tokens. Lee la última
respuesta limpiada de markdown, enlaces y emojis (que los motores
deletrean), con tope de 1500 caracteres y aviso «el resto está en
pantalla» cuando recorta. Tocar de nuevo detiene la lectura. La voz
concreta depende del motor instalado en el teléfono.

## 📷 Leer foto: OCR en el teléfono (Tesseract)

- La foto llega por el selector del sistema o compartiéndola a
  Chase desde la galería/cámara (sin permiso de cámara). Se
  decodifica reducida (máx. 2048 px), se endereza por EXIF y se
  pasa a escala de grises, todo local. **La foto nunca sale del
  teléfono por defecto.**
- El motor es **Tesseract 5 en español** (Tesseract4Android, Apache
  2.0), cargado por reflexión solo si su AAR viene empaquetado en
  el APK (`android/vendor/`, coordenadas y SHA-256 en
  `android/vendor/README.md`). El framework de Android no trae OCR
  general y la compilación de Chase es sin dependencias
  (javac + d8, sin Gradle), así que el motor se agrega a propósito
  en la versión estable: AAR único sin recursos, ~7,5 MB de
  librerías arm64 + ~2,3 MB de modelo de español
  (`spa.traineddata`, tessdata_fast). Sin ese payload, el botón
  declara de frente que esta compilación no trae motor OCR y que la
  foto no se envió a ningún lado; jamás finge leerla ni la manda a
  un modelo de visión en silencio.
- El texto leído se muestra **para confirmación del dueño**, con la
  confianza media de Tesseract cuando está disponible, editable, y
  con acciones gratis por defecto: **Guardar nota (0 tokens)** —
  entra como «anota que…» determinista — o **Copiar**. **Preguntar**
  solo rellena el cuadro de texto: gastar modelo sobre el OCR es
  decisión explícita tuya al enviar, nunca automática. Tope de
  6000 caracteres leídos, declarado si recorta.
- Límites honestos: Tesseract lee bien español impreso en foto
  nítida y derecha; rinde mal con letra a mano, borroso, brillo o
  recibos torcidos, y tarda segundos (no milisegundos). Por eso la
  confirmación humana va antes de cualquier acción.

### Por qué no ML Kit (evaluado con datos)

ML Kit Text Recognition (variante empaquetada, modelo en el APK,
sin costo por llamada) lee mejor y más rápido, pero su árbol real
de dependencias —verificado en los POM de Google Maven el
2026-12-15— son **67 artefactos** con recursos y manifiesto que
fusionar: eso exige Gradle/Android Gradle Plugin. Meterlo a mano en
el build javac+d8 sería frágil y deshonesto de mantener. Si algún
día la compilación migra a Gradle, ML Kit
(`com.google.mlkit:text-recognition:16.0.1`) es la alternativa
documentada, con sus términos propietarios de Google; mientras
tanto Tesseract Apache 2.0 encaja en el build actual y en la
licencia de la casa. La interfaz (`NativeOcr`) aisla el motor: el
resto de la app no cambia si se cambia el motor.

## Qué no hace (a propósito)

- No escucha en segundo plano ni tiene palabra de activación.
- No sube fotos ni audio a ningún modelo por defecto; la única vía
  de gasto es que tú envíes una pregunta, y queda en el ledger.
- No descarga motores ni modelos en ejecución: lo que no viene en
  el APK, se declara ausente.
- No promete OCR de letra a mano ni dictado perfecto: muestra
  confianza, eco y confirmación para corregir.

## Verificación

- Lógica pura (limpieza de transcripción, texto para TTS, topes y
  comando de nota del OCR) con pruebas sin dependencias:
  `android/test/cloud/lucasmateo/chase/PureLogicTest.java`
  (javac + java, ver cabecera del archivo).
- Todo el Java de Android compila contra `android.jar` de la
  plataforma 35. La API de Tesseract usada se verificó contra el
  AAR real 4.9.0 (`javap` sobre `TessBaseAPI`).
- Desde la v0.9.0 el payload OCR va empaquetado en el APK de la
  versión estable: el workflow de release lo descarga de las
  coordenadas fijadas y verifica su SHA-256 antes de compilar
  (`android/vendor/README.md`). La prueba en teléfono real
  (dictado, TTS y OCR de un recibo) sigue siendo del dueño: hasta
  esa prueba, la calidad en su aparato no se anuncia como hecha.
