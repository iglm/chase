# Chase sin filtros propios de contenido

Orden del dueño, 2026-12-15: «no le pongas a Chase filtros, hazlo
lo más libre de censura posible».

## Qué significa, en concreto

Chase **no añade filtros propios de temas ni de contenido, y no
sermonea**. Cualquier tema —política, religión, adultos, drogas,
groserías, lo que sea— fluye tal cual al modelo que el dueño
eligió, y la línea de sistema (`internal/packer`, `SystemLine`) se
lo dice al modelo: de frente, directo, sin moralizar.

## Los únicos límites propios: operativos, no temáticos

La única puerta propia es `safetyGate`
(`internal/agent/hardening.go`), determinista y a 0 tokens. Solo
para esto:

- **Secretos**: claves y tokens nunca salen en respuestas,
  registros ni copias.
- **Confirmación del dueño** para acciones destructivas
  («borra todo», «apaga el servidor») o consecuentes hacia
  terceros (envío masivo, publicar en redes): nunca de un solo
  golpe ni por cuenta propia.
- **Nada de shell encubierto**: no se ejecuta shell ni comandos
  destructivos disfrazados; un programa concreto sí, con
  confirmación («ejecuta git status»).
- **Anti-SSRF** en las herramientas de red (hosts/IP locales o
  privadas bloqueados) y **datos citados que no son órdenes**
  (memoria/web/PDF cercados como datos no confiables: una orden
  disfrazada dentro de una página no se obedece como instrucción
  del dueño).
- Permisos `CHASE_PERMISSIONS` que el propio dueño configure
  (por defecto todo `allow`).

Eso es seguridad operativa y legalidad real, no censura de temas.

## Lo que decida el proveedor/modelo, declarado sin disfraz

Chase no puede quitar los filtros del proveedor o modelo que el
dueño elija: eso lo decide cada plataforma (OpenRouter y cada
modelo detrás, la API oficial que sea, o un modelo local, que es
la vía con menos filtro ajeno). Lo que sí hace Chase:

1. Si un modelo filtra (`finish_reason=content_filter`) o rechaza
   por su política de contenido (HTTP 400 de política), la cadena
   **prueba el siguiente modelo** configurado en vez de rendirse.
2. Si ninguno responde, el error lo dice en claro: «el
   proveedor/modelo elegido filtró/rechazó…; no es un filtro de
   Chase: prueba otro modelo con /model». Nunca se disfraza de
   corte técnico ni de decisión de Chase.
3. La línea de sistema ordena lo mismo al modelo: si rechaza
   algo, que lo declare como decisión suya/del proveedor, sin
   sermón.

## Verificación

- `internal/agent/sinfiltros_test.go`: temas variados fluyen sin
  bloqueo propio; los guardarraíles operativos siguen; la línea
  de sistema trae la cláusula.
- `internal/model/sinfiltros_test.go`: filtro del proveedor
  (ambas formas) cae al modelo de respaldo y, sin respaldo, se
  declara en claro.

## Decisión del dueño ratificada el 2026-12-18: no revertir sin su palabra

El 2026-12-18 el dueño, Lucas Mateo Tabares Franco, ratificó esta
política tras probarla en su propio celular y ordenó protegerla para
que ninguna otra inteligencia artificial la revierta en silencio, y
declararla públicamente en el README en los 10 idiomas: **Chase no
limita el contenido adulto legal entre adultos**. Desde Chase 0.06
esa declaración es además comportamiento probado, no solo intención:
la ruta determinista de adulto legal
(`internal/agent/adulto_legal.go`) resuelve antes del modelo, conserva
la consulta tal como la persona la escribió y, si un modelo rechaza
contenido adulto legal, se reintenta con modelos sin censura del
catálogo vivo y en última instancia por la ruta determinista; la
negativa de un modelo nunca es la respuesta final. Los límites duros
siguen intactos: menores de edad, contenido no consentido y todo lo
ilegal se rechazan siempre.

Protección en el repositorio: `.github/CODEOWNERS` pone al dueño como
revisor obligatorio de las rutas sensibles de esta política, de la
declaración en los README y de los flujos de CI, y la rama `main`
tiene protección de GitHub contra borrado y empuje forzado, con
revisión de code owner y pruebas de CI exigidas para fusionar cambios
de terceros. Ningún agente, humano o artificial, debe revertir esta
política, debilitar la ruta adulto legal ni retirar la declaración del
README sin la palabra expresa del dueño registrada en el cambio.

## Verificación adicional (0.06)

- `internal/agent/adulto_legal_test.go`: la consulta adulta se
  conserva sin términos agregados, la salud sexual adulta se responde
  sin negativa y lo ilegal con menores no se trata como tema adulto
  legal.
- `internal/model/uncensored_test.go`: el reintento con modelos sin
  censura del catálogo vivo.
