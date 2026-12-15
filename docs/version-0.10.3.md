# Chase 0.10.3

Arreglo: las citas de PDF con fuentes subset (WeasyPrint y similares) ya no salen corruptas. Chase interpreta el mapa ToUnicode de cada fuente siguiendo la selección con Tf, así los códigos CID se decodifican a las letras reales («Congreves», no «& R Q J U H Y H V»). Los glifos sin mapa se descartan y las líneas basura de fuentes sin ToUnicode se filtran: nunca se cita texto ilegible como si fuera prosa. Probado con el libro de ácidos húmicos de Lucas (341 páginas), cuyas referencias salían corruptas.

[English](version-0.10.3.en.md)
