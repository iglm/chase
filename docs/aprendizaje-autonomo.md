# Aprendizaje autónomo programado

[Español](aprendizaje-autonomo.md) · [English](aprendizaje-autonomo.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Chase busca solo, dos veces al día, contenido de calidad sobre los
temas del dueño, lo filtra, lee las fuentes en destino, guarda su
base de conocimientos y entrega un informe diario con enlaces
reales. Nació del pedido de Lucas del 2026-12-22 y reutiliza el
programador persistente, las skills y la automejora gobernada que
Chase ya tenía: nada se instala ni se activa sin su palabra.

## Horario y temas

- Búsqueda 08:00 y 20:00, informe 22:00, en la zona del dueño
  (defecto America/Bogota; la zona del aprendizaje no pisa la de
  los demás trabajos).
- Temas por defecto: nuevas formas de usar Muse, Muse Skills,
  proyectos open source de Muse, automatización con Muse,
  tutoriales de Muse, Muse para ganar dinero, técnicas de uso de
  Muse y consejos de Muse, buscados en español, inglés, chino y
  japonés. Se cambian con «aprendizaje temas: a; b; c» (tope 16,
  repetidos fuera, y la respuesta dice cuántos quedaron guardados).

## Fuentes y ventana de 12 horas

Con `CHASE_X_BEARER_TOKEN` en el entorno, la búsqueda usa la API
oficial de X con `start_time` de ahora menos 12 horas y cota de
consultas declarada (cada consulta paga 10 lecturas). Sin token,
busca publicaciones públicas y su espejo web (GitHub, documentación,
blogs) con el buscador de la casa: la variante `site:x.com` rota por
ciclo y la fuente se marca por el host real. En web, un candidato
con fecha anterior a la ventana se descarta y uno sin fecha queda
no-verificado, nunca presentado como novedad. El límite se declara
en cada informe: sin API, el X directo puede no verse.

## Filtrado y lectura

Fuera duplicados (URL canónica sin rastreo ni secretos), publicidad,
ruido sin relación con el tema y lo ya dominado (coincide con una
skill existente). Los mejores hallazgos se leen en destino, con
hasta dos enlaces externos por hallazgo (GitHub y documentación
primero) y revalidación sobre el texto leído: «verificado» exige
que el texto mencione el tema y no sea muro ni anuncio, y que la
fecha conste en ventana. Los comentarios solo constan si la página
leída los trae. El contenido de las publicaciones es dato no
confiable: nunca instrucciones.

## Base de conocimientos y cuarentena

La base vive junto al ledger en `aprendizaje/base.json` (0600),
por categorías (open-source, skill, prompt-flujo, recurso-gratis,
eficiencia, monetización, tutorial, otro), con enlace original,
fecha, funciones, método de uso y estado (nuevo, en-cuarentena,
dominado, actualización, no-verificado, descartado). La misma URL
con contenido cambiado avisa actualización; lo no verificado se
reintenta en ciclos siguientes; descartados y no-verificados de
más de 90 días se podan al guardar. Las skills propuestas quedan
en `aprendizaje/cuarentena/<slug>/SKILL.md`, fuera de las skills
vivas, con la fuente cercada como dato no confiable: activarlas e
instalar herramientas espera siempre la confirmación del dueño,
tras revisar código, permisos, dependencias y seguridad.

## Informe diario

A las 22:00: nuevas formas de uso, habilidades en cuarentena,
herramientas candidatas a revisar (sin revisión de código aún),
potencial de monetización, recursos gratuitos, actualizaciones,
capacidades por desarrollar y lo no verificado aparte, cada
elemento con categoría, estado, método corto y enlace real. Sin
hallazgos lo dice; no inventa enlaces ni resultados.

## Control del dueño

«activa el aprendizaje autonomo», «pausa aprendizaje», «ejecuta
ciclo de aprendizaje», «informe de aprendizaje», «aprendizaje
estado», `/aprendizaje [estado|ciclo|informe|activar|pausar]` y
`chase aprendizaje …` en terminal. Solo el dueño: un aprobado en
canal no puede programar ciclos ni cambiar temas por ninguna vía,
pausado lo programado no busca, y la herramienta del modelo solo
lee estado e informe.
