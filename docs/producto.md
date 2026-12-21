# Chase como producto: estrategia, primer arranque y contrato de datos

Chase convierte el equipo que ya tienes —teléfono viejo, computadora
modesta o servidor— en una estación de trabajo con agente: lo
determinista corre en Go a 0 tokens, lo pequeño y offline en un
modelo local diminuto, y lo pesado escala a la nube. No se ata a
ningún proveedor: el router usa el catálogo vivo completo de
proveedores configurados, con fallback automático, y el dueño
elige con `/provider` y `/model`.

## Estrategia comercial (sin precios publicados)

- **Valor, no fierros:** el cliente no compra hardware nuevo;
  exprime el que tiene. Campo sin señal, ciudad con presupuesto
  ajustado y oficina con equipos modestos son el mismo producto.
- **Puerta única y sencilla:** un icono, un panel (`chase webui`
  o el desktop), tarjetas grandes y lenguaje ordinario. La
  profundidad técnica queda detrás del modo técnico, opcional.
- **Confianza como diferenciador:** datos locales primero,
  aprobaciones humanas para lo irreversible, auditoría sin
  secretos y degradación honesta cuando falta hardware o señal.
- **Libertad de proveedor:** ningún plan ni perfil encierra al
  usuario en un solo proveedor de modelos; local, nube o híbrido
  se eligen por tarea y se pueden cambiar en cualquier momento.
- **Precios:** no se publican en el repo. Cualquier precio,
  paquete o condición comercial lo fija Lucas Mateo Tabares
  Franco por pieza, fuera de esta documentación.

## Primer arranque: onboarding en 3 pasos

1. **Instala y abre.** Un solo comando (ver README) o la APK.
   En Termux, el atajo «Abrir Chase» levanta el panel local.
   Sin cuenta obligatoria para las herramientas deterministas.
2. **Elige tu motor.** Con señal, dile «descárgalo» y queda el
   modelo local recomendado para tu RAM, listo offline. O pega
   la clave de *cualquiera* de los proveedores del catálogo vivo
   con `/provider`; `/api` y `/cli` dan el bloque listo para
   copiar. Puedes usar varios a la vez: local primero, nube
   cuando haga falta, fallback si uno cae.
3. **Haz tu primera tarea real.** «modo campo híbrido» muestra
   los semáforos; captura una nota, compara dos documentos con
   `chase diff-audit` o revisa tu consumo con
   `chase usage-summary`. Si algo no cabe en tu equipo, Chase lo
   declara y degrada limpio, nunca finge.

## Medición en teléfonos viejos (protocolo honesto)

Ninguna cifra se publica sin medirla en el equipo real:

- Antes/después en el mismo teléfono: RAM libre, batería por
  hora, temperatura, latencia del primer turno y tiempo de
  arranque, con y sin modelo local residente.
- `chase doctor` y `chase webui` dan el estado vivo; la
  telemetría (`usage-summary`, filtros por sesión/proveedor)
  mide tokens y latencia por ruta sin guardar prompts.
- Regla de la casa: si una mejora no se mide, se declara
  [por verificar]; el tier de hardware recomienda, nunca bloquea
  la nube ni quita funciones.

## Contrato de datos

- **Local primero:** notas, colas, aprobaciones, auditoría y
  configuración viven en tu equipo (0600/0700), en una carpeta
  que puedes respaldar y mover a otro dispositivo.
- **Secretos nunca viajan:** filtro en la frontera de ingreso,
  redacción antes de salir a cualquier proveedor y auditoría
  NDJSON solo con huellas, jamás credenciales en claro.
- **Lo irreversible se aprueba:** SMS, llamadas y envíos exigen
  aprobación humana de un solo uso, anti-replay, con trazabilidad.
- **Al proveedor, lo mínimo:** solo el contexto recortado que la
  tarea necesita; sin señal, nada sale y todo se encola.
- **Tú mandas:** exportar, borrar o cambiar de proveedor no
  requiere permiso de nadie; Chase no retiene tus datos.
