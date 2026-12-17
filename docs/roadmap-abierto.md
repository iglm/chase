# Roadmap abierto (idea 99)

Prioridades públicas y explicación de decisiones. La votación
comunitaria externa (formulario/sitio) requiere palabra de Lucas
antes de abrirse a terceros; este archivo es la fuente que se
publicaría, sin publicar nada todavía.

## Ahora
- Canales y accesibilidad (51–60): núcleos deterministas en
  `internal/canalesux`; cableado UI por canal.
- Confianza (62–70): `internal/confianza`; bóveda completa (61) y
  skills firmadas en sandbox (67) como siguiente paso.
- ChaseOS: audio PipeWire, transcripción offline, A/B, overlay,
  zram, energía, observabilidad, respaldo cifrado, verificación de
  arranque y compatibilidad (71–80) como scripts del rootfs.
- Kernel Rust: ring buffer de audio (81) y auditoría de `unsafe`
  (84/90); scheduler/DMA/IOMMU (82/83/85) requieren hardware y diseño.

## Decisiones que esperan a Lucas
- 94 creadores/embajadores (ingresos), 98 aprendizaje federado
  (privacidad), 100 créditos de impacto social (donación de cómputo).
- Firma Secure Boot (79) y de firmware (89): las claves las elige y
  guarda Lucas, nunca quedan en el repo.
