# Chase 0.37 — Árbol reconciliado: ningún frente perdido

[Español](version-0.37.md) · [English](version-0.37.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Reparación coordinada única (2026-12-20 noche): los frentes paralelos subieron desde bases viejas y se pisaron entre sí; main llegó a perder las oleadas 5-9 dos veces (`internal/nucleo` con 0 archivos en el HEAD 0.36). Esta versión restaura el árbol completo sobre el HEAD vigente sin perder ningún frente: oleadas 5-9 (núcleo/memoria RAG multiusuario, ciencia general, campo vivo, datos/GIS, autonomía con compuertas), comandos 0.34 (/status y /restart reales y set completo), gestión general (contabilidad, notas, caficultores), herramientas locales fortalecidas con descubrimiento sin modelo, /model con número pelado y Excel de precios con HTTP 400 local reparado. Los dos frentes que publicaron «0.36» quedan fusionados y la versión crece coherente a 0.37.

Reparaciones del CI rojo de la 0.33: race en la inicialización perezosa de gestión entre clones en paralelo (mutex de inicialización), pedido compuesto memoria+cálculo que ya no secuestra el comando de memoria y cruza en el enjambre con cálculo determinista, ayuda general con la sección de enjambre y límites declarados, y batería de herramientas que ya no exige determinismo a ejemplos de red viva (latencia real) ni los corre dos veces contra internet.

Catálogo vivo: 133 entradas, 252 nombres invocables. Instaladores e ISO en espera de la palabra de Lucas; servidor desplegado en 0.37.

Acta de reconciliación: [reconciliacion-0.37.md](reconciliacion-0.37.md).
