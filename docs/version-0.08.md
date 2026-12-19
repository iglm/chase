# Chase 0.08 — Sin truncado en celular

Autor: Lucas Mateo Tabares Franco · Licencia MIT

[Español](version-0.08.md) · [English](version-0.08.en.md)

## Qué cambió

La causa raíz del truncado universal móvil era que la interfaz nació para computador y varias piezas conservaban medidas de escritorio: rejillas con mínimos fijos, botones que no envolvían su texto, títulos de chat con una sola línea y puntos suspensivos, pestañas en una fila desplazable y cajas que podían empujar el ancho total. En un celular eso se veía como textos cortados, botones partidos y líneas fuera de pantalla.

Ahora el ancho real del celular manda. Ningún contenido puede empujar la pantalla hacia los lados; los botones envuelven su texto completo; los títulos e indicios de chat se leen completos en móvil; rejillas, pestañas, campos y diálogos se adaptan al ancho disponible; imágenes y videos no superan su caja; y las tablas o bloques de código anchos desplazan dentro de su propia caja sin romper la página. La APK usa esta misma interfaz desktop, así que la corrección aplica igual en Android y en el desktop adaptado.

## Verificación

Renderizado real en anchos de 320, 360 y 412 píxeles: ancho del documento igual al ancho de pantalla en los tres casos, sin elementos visibles fuera de pantalla y sin textos recortados por desborde oculto. La barra lateral cerrada queda fuera de pantalla por diseño como cajón, y entra completa al abrirla.
