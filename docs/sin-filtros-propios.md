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
