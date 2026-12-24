# Chase 0.62 — candidato local de texto catalogado, no recomendado

Lucas trajo el repo `pengsonal/DeepSeek-V4-All-Devices-GGUF` (verificado por API de Hugging Face el 2026-12-24: 9 likes, 101 descargas, modificado ese día). No es DeepSeek V4 oficial: los archivos 4B y 9B son destilados Qwen3.5 etiquetados UNCENSORED-heretic en GGUF.

Quedan catalogados en `internal/localmodel` (`LocalTextCandidates`) los ocho archivos de texto con tamaño exacto, huella SHA-256 y RAM mínima estimada (archivo + unos 2 GB): 4B Q3_K_M 2,32 GB, Q4_K_M 2,78 GB, Q6_K 3,56 GB y Q8_0 4,61 GB; 9B Q3_K_M 4,74 GB, Q4_K_M 5,78 GB, Q6_K 7,56 GB y Q8_0 9,79 GB. Los mmproj de visión (4B 0,37 GB y 9B 0,62 GB) no se catalogan todavía.

Puerta de licencia: la ficha declara `other` / `mixed-mit-apache-2.0`; su sección de fuentes atribuye los archivos alojados a una cadena Apache-2.0 (base Qwen, heretic de xtools-at y GGUF de mradermacher, cada ficha Apache-2.0 al revisarla). Hasta verificar esa cadena completa y probar la calidad en español en equipo real, cada candidato queda `Available=false`: no se recomienda, no se precarga, no se escoge automáticamente y no se descarga desde el catálogo. Cuando la puerta pase, la descarga será la misma de siempre: solo con confirmación, reanudable, con tamaño y SHA-256 comprobados.
