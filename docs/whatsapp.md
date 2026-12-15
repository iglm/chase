# Canal WhatsApp de Chase: evaluación y uso

[Español](whatsapp.md) · [English](whatsapp.en.md)

WhatsApp sí abre una puerta grande: es donde ya vive la conversación
diaria. Pero hay tres rutas y solo dos son sanas.

## Evaluación de rutas

| Ruta | Cómo funciona | Riesgo | Veredicto |
|---|---|---|---|
| **Cloud API oficial (Meta)** | App de Meta + número propio + webhook HTTPS; envío por Graph API | Bajo: es la vía oficial. Exige número dedicado y, para iniciar conversaciones fuera de la ventana de 24 h, plantillas aprobadas | **Recomendada** si hay un número para Chase |
| **Evolution API, instancia separada** | Instancia nueva con número nuevo, emparejado por QR como WhatsApp Web | Medio: no oficial, riesgo de bloqueo del número; el dueño escanea el QR | Válida para probar, con número sacrificable |
| Reutilizar la instancia/número de Raquel | Dos agentes sobre los mismos chats | Alto: respuestas duplicadas, pelea por la sesión, se rompe lo que ya funciona | **Prohibido en esta casa** |

La regla de fondo es la misma que en Telegram: un canal, un dueño.
Hermes/Raquel conservan lo suyo intacto; Chase entra en paralelo con
número e instancia propios, y solo migra lo que demuestre gastar
menos sin bajar calidad.

## Lo ya implementado

- Webhook `POST /webhook` que entiende los dos formatos: Cloud API
  oficial y Evolution `messages.upsert`.
- `GET /webhook` con el apretón de manos de verificación de Meta y
  firma `X-Hub-Signature-256` opcional.
- Allowlist de números que **falla cerrado**: número fuera de la
  lista = silencio y 0 tokens. Grupos, estados y mensajes propios
  se ignoran. Entregas duplicadas del webhook no responden dos veces.
- Envío por Cloud API o por Evolution, según el entorno. Sin
  credenciales de envío, el canal recibe, enruta y registra: así se
  prueba antes de que exista el número.
- Escucha en `127.0.0.1:18123` por defecto. Exponerlo a internet es
  un paso deliberado de proxy inverso HTTPS, nunca el defecto.

## Variables de entorno

```bash
CHASE_WHATSAPP_ALLOWED_NUMBERS=<números con indicativo, separados por coma>
# Ruta oficial:
CHASE_WHATSAPP_VERIFY_TOKEN=<lo inventas tú, va en Meta y en el servidor>
CHASE_WHATSAPP_APP_SECRET=<secreto de la app de Meta>
CHASE_WHATSAPP_ACCESS_TOKEN=<token de acceso, solo en el servidor>
CHASE_WHATSAPP_PHONE_NUMBER_ID=<id del número en Meta>
# O ruta Evolution separada:
CHASE_WHATSAPP_EVOLUTION_URL=http://127.0.0.1:8080
CHASE_WHATSAPP_EVOLUTION_INSTANCE=chase
CHASE_WHATSAPP_EVOLUTION_APIKEY=<clave, solo en el servidor>
```

## Qué falta para usarlo de verdad

1. Elegir ruta y número: oficial con número dedicado, o Evolution
   con número sacrificable y escaneo QR del dueño.
2. Poner las variables en `/etc/chase/chase.env` (600) y los números
   permitidos en la allowlist.
3. Si es Cloud API: publicar el webhook por HTTPS (proxy inverso) y
   registrarlo en la app de Meta con el mismo verify token.
4. Probar con un mensaje real y mirar el ledger: lo frecuente debe
   costar 0 tokens.
