# Cosecha: modelo local con presupuesto y modo reunión local

Autor: Lucas Mateo Tabares Franco · Licencia MIT

[Español](cosecha-modelo-local-reunion.md) · [English](cosecha-modelo-local-reunion.en.md)

## Crédito y método

De `iglm/all-uncensored-ai`, fork MIT de **51bodila**, se cosechó la idea y se reimplementó en Go nativo de Chase: no se copió el programa Python, no hay dependencia obligatoria de Ollama, no hay nube por defecto y ningún modelo de licencia dudosa entra en la recomendación automática. De Anarlog se cosechó el método de reunión local, no el programa ni componentes de licencia comercial.

## Modelo local

- Detector de hardware extendido: RAM total y libre, núcleos, sistema, arquitectura, gráfica NVIDIA/ROCm cuando la herramienta del equipo la declara, Mac con memoria unificada Apple Silicon y Linux por `lspci`; lo desconocido se declara desconocido.
- Presupuesto de memoria y cuantizaciones: clasifica si el modelo **cabe cómodo**, **cabe justo y puede ir lento** o **no cabe**, usando archivo, pico medido, contexto y memoria usable.
- Explicación numérica en la recomendación: tamaño de descarga, pico de RAM, contexto calculado según memoria libre, licencia, fecha de verificación y huella.
- Comparación libertad e inteligencia con las dos opciones curadas y probadas: Qwen2.5 0.5B y 1.5B, ambas Apache-2.0, archivo exacto, tamaño, licencia comercial clara, fecha de verificación y SHA-256.
- Catálogo corto y curado, con actualización opcional verificada por huella y reversible con copia `.bak`; nada se actualiza solo.
- Descargador seguro: fuentes conocidas HTTPS, aviso de tamaño antes de bajar, huella verificada, reanudación de parciales, limpieza de parciales viejos y DNS robusto en Termux/Android.
- Prueba española tras instalar: utilidad en español, tema adulto legal sin negativa propia y frontera legal de menores intacta. Chase no añade censura propia sobre contenido adulto legal; conserva límites legales de menores, contenido no consentido e ilegal.
- Guía Android por niveles de memoria y presupuesto para decidir auxiliares: texto, decisiones y memoria por significado con el mismo motor cuando caben; reordenamiento solo si la memoria deja comodidad.

## Modo reunión local

Di «modo reunión» para ver la explicación transparente. Para empezar: «empieza reunión con consentimiento de todos». Sin consentimiento claro, Chase no graba. La grabación local queda indicada como activa, no entra ningún bot a la llamada, no se graba a escondidas y nada se comparte automáticamente.

La transcripción es un paso auxiliar separado: dictado del dispositivo, transcripción local si el equipo la trae, o fragmentos pegados con «transcripción: …». En celular no se promete transcripción en vivo sin medirla; el camino honesto es por lotes. Al cerrar con «cierra reunión y haz el acta», Chase arma localmente resumen, acuerdos, responsables, fechas y tareas con reglas deterministas, y guarda acta y transcripción en archivos locales portables dentro de `reuniones/`. Consulta con «busca en reuniones …».

Primer paso medible: reunión simulada en español en Windows y Linux probada por la suite Go; en celular, lotes de transcripción cuando el equipo lo permite.
