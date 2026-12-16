# Filita tipo persona

[Español](filita.md) · [English](filita.en.md)

Si le pones una tarea a Chase y, mientras la está haciendo, le pones
otra, Chase no se bloquea ni se queda en silencio. Como una persona:

> 🐶 Ando terminando esta misión: «…». Una vez terminada sigo con lo
> que me pides: quedó en la filita en el puesto 1, no se pierde y no
> te bloqueo.

## Cómo se comporta

- **Acuse inmediato.** Cada petición que llega con una misión en
  curso se acusa al momento, con la misión actual y su puesto en la
  filita. El polling de Telegram y el webhook de WhatsApp nunca
  esperan a que termine una misión larga.
- **Filita FIFO por chat.** Las peticiones se resuelven en orden,
  una por una, sin activarse como loco: una misión a la vez por
  chat. Dentro de una misión, el [Swarm](swarm-subagentes.md) sí
  paraleliza cuando la tarea tiene partes independientes.
- **Lo rápido se resuelve de una.** Si lo nuevo es una herramienta
  local determinista (cuenta, conversión, hash…), Chase lo resuelve
  en el momento, a 0 tokens, sin parar el proceso en curso.
- **Aviso al avanzar.** Al terminar cada misión, Chase avisa con
  cuál petición de la filita sigue.
- **Chats distintos en paralelo.** Cada chat tiene su filita y su
  clon; un chat ocupado no frena a los demás.
- **Tope honesto.** Máximo 20 peticiones encoladas por chat; si se
  llena, Chase lo dice en claro en vez de tragarse la petición.

## En lenguaje natural

- `filita` o `¿qué estás haciendo?` — misión en curso y fila en orden.
- `cancela la filita` — limpia lo pendiente; la misión en curso
  termina, no se para a mitad de camino.

## Persistencia y límites honestos

- En Telegram, lo encolado en texto persiste junto al offset
  (`telegram-filita.json`, permisos 0600, escritura atómica): si
  Chase reinicia, retoma la filita y lo anuncia, sin perder ninguna.
  En WhatsApp, con `CHASE_WHATSAPP_FILITA_PATH` configurada.
- Notas de voz y documentos entran a la misma filita, pero son
  efímeros: si el proceso muere antes de atenderlos, no se retoman
  (el texto sí).
- La misión que ya estaba corriendo al reiniciar no se reanuda: se
  retoma desde la primera petición encolada.
- Terminal y escritorio no usan la filita: la terminal atiende en
  su prompt y el escritorio ya tiene chats paralelos.
