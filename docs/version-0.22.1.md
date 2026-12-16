# Chase 0.22.1 — Diseño bacteriano + Negocios y trading analítico paper

[English](version-0.22.1.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

- **Diseño bacteriano cableado (M-258):** Chase aprende de la
  bacteria sin disfraz. Di «estado bacteriano» y responde con
  números reales a 0 tokens. «haz espora» guarda el estado mínimo
  de revival en `spore.json` con checksum SHA-256 (nunca claves);
  «germina la espora» lo verifica entero y una copia alterada se
  rechaza. La puerta de seguridad aprende firmas CRISPR (solo
  hashes, nunca el mensaje): una reincidencia con palabras extra
  alrededor se reconoce y se rechaza, y sobrevive reinicio. Las
  habilidades transferidas con manifiesto `plasmid.json` solo
  entran si el hash de su `SKILL.md` coincide y cada capacidad
  pedida está permitida; lo cortado queda declarado. La cadena de
  respaldo ordena por quimiotaxis: el proveedor en enfriamiento
  es repelente y el sano sube primero; la reserva offline sigue
  última. Detalle: [docs/diseno-bacteriano.md](diseno-bacteriano.md).
- **Negocios (M-316):** cálculo determinista a 0 tokens en
  español natural: ruta crítica CPM con holguras, PERT, valor
  ganado (CPI/SPI/EAC/TCPI con `sin_dato` honesto en vez de cero
  inventado), salud de proyecto con reglas visibles, KPIs con
  fórmula segura y semáforo, Pareto/ABC y RFM sobre CSV local,
  punto de equilibrio genérico. Detalle:
  [docs/negocios.md](negocios.md).
- **Trading analítico paper (M-316):** indicadores que faltaban
  (OBV, CCI, Williams %R, ROC, MFI, Donchian, Keltner, pivotes,
  Supertrend), correlación Pearson/Spearman rodante sobre
  retornos, calendario económico con franjas operar/precaución/
  no operar alimentado por tu CSV (sin eventos inventados),
  línea base AR(p) honesta con intervalos y error walk-forward
  (no es ARIMA completo y cada salida lo declara) y registro
  paper con costos reales: spread, comisión y deslizamiento
  restan en cada lado, con el mismo veto de riesgo y kill switch
  por pérdida diaria. Dinero real no existe en esta fase: paper
  primero. Detalle: [docs/TRADING.md](TRADING.md).
- **Sin premium:** la versión libre sigue completa y funcional;
  lo premium se definirá después, sin precios publicados.
