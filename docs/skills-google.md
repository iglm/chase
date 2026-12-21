# Skills cosechadas de google/skills

Análisis de https://github.com/google/skills (Apache-2.0, commit
7a82f41, 243 SKILL.md: 217 cloud, 17 ads, 4 developers, 2 analytics,
2 identity, 1 platform-devices; index.json con 241 entradas) y cosecha
para Chase sin bloat cloud.

## Qué se cosechó y qué no

El repo es casi todo Google Cloud: GKE, BigQuery, IAM, SecOps, Ads.
Meterlo entero ataría a Chase a una nube y a cuentas que el usuario
quizá no tiene. Se cosecharon los patrones transferibles a cualquier
oficio, adaptados en formato Chase (frontmatter compatible con Agent
Skills: name + description con «Use when / Don't use», más trigger en
palabras ordinarias, Ejemplos y Límites), con atribución Apache-2.0
en cada skill:

- buscar-skill (patrón finding-google-skills + index.json)
- documentacion-oficial (retrieving-developer-knowledge)
- nube-google-segura (gcloud: validar sintaxis hoja, dry-run, confirmar)
- identidad-y-permisos (IAM: mínimo privilegio)
- arquitectura-confiable (Well-Architected: seis pilares)
- datos-y-analitica (BigQuery/Analytics: costo antes de consultar)
- desplegar-servicio (Cloud Run: salud, reversa, costo)
- tierra-y-satelite (Earth Engine: fecha, resolución, fuente)
- agentes-en-go (Genkit Go, bajado a Go nativo sin framework)

No se cosecharon GKE, SecOps, Ads, TPU ni el resto cloud-específico:
quedan alcanzables por el catálogo remoto si el dueño los pide, sin
vivir en el binario. Instalación tipo `npx skills add` no se adopta:
Chase instala desde su catálogo embebido, sin Node.

## Catálogo seleccionable

`index.json` generado (nombre, descripción, categoría,
requires_cloud, entrypoint) y paquete Go `catalogo` con Load, Search
y LocalOnly probados con vet+race. Solo la skill elegida se carga; el
núcleo local (requires_cloud=no) funciona sin ninguna cuenta.

## Contraste con lo existente

Las 16 skills de la casa (contabilidad, campo, documentos, memoria,
programación…) no se duplican: las 9 nuevas cubren nube opcional,
identidad, arquitectura, datos a escala, despliegue, satélite y el
propio buscador de skills. Hallazgo: el pack de 16 aún no está en
main (internal/automejora sin skills/), así que la integración debe
meter ambos packs juntos y cablear el comando de skills.
