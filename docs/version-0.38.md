# Chase 0.38 — Adopción RAM de jcode reconciliada: daemon único y heap que vuelve

[Español](version-0.38.md) · [English](version-0.38.en.md)

Autor: Lucas Mateo Tabares Franco · Licencia MIT

Reconciliación autorizada por Lucas: la adopción RAM nació sobre la
0.30 como otra «0.31» en paralelo y se integra ahora sobre el árbol
0.37 completo como 0.38, sin perder ningún frente (oleadas 5-9,
comandos, gestión, herramientas, /model pelado y Excel conviven con
las ocho técnicas de memoria). La «0.31» que manda en la historia es
la de las oleadas 5-9; el contenido RAM de aquella rama vive desde
ahora en esta nota. El daemon **no se activa en producción** en esta
versión: queda en el binario y en su unidad de despliegue, y los
modos de siempre siguen sirviendo. Instaladores e ISO en espera de
la palabra del dueño, sin tocar.

Adopción de las técnicas de memoria de jcode sobre la línea
base medida de la 0.30 (reposo ~21 MiB PSS por proceso; tabla de
200.000×8 con pico ~341 MiB y PSS posterior idéntico al pico
indefinidamente, porque el heap no se recolectaba ni se purgaba
sin presión ni límite).

## Qué cambió, por técnica

1. **Daemon único multi-canal.** `chase daemon` (o `-daemon`,
   canales con `-daemon-channels telegram,scheduler,whatsapp,api,desktop`
   o `CHASE_DAEMON_CHANNELS`) corre telegram + scheduler + WhatsApp
   + API/desktop como goroutines sobre **un** agente y **un**
   cerebro compartidos. Sin lista, arranca los canales configurados
   y salta declarados los que no lo están; con lista explícita, un
   canal pedido sin configurar es error antes de arrancar nada.
   API y desktop comparten un solo servidor HTTP (la UI vive en `/`
   y la API en `/v1`). Unidad nueva `deploy/chase-daemon.service`
   (con `MemoryHigh` suave y conflicto declarado contra las
   unidades viejas). Los modos `-telegram`, `-scheduler`,
   `-whatsapp`, `api` y `desktop` quedan intactos.
2. **Cerebro compartido.** La foto inmutable ya se intercambiaba
   con `atomic.Pointer`; ahora el refresco tiene debounce
   (`CHASE_CEREBRO_REFRESH_DEBOUNCE_MS`, defecto 1500 ms, la
   primera recarga nunca se difiere) y tras el intercambio la foto
   vieja se devuelve al sistema en segundo plano si el heap ocioso
   lo justifica.
3. **Límite blando y devolución tras picos.** También fuera de
   Termux: `GOMEMLIMIT` blando según RAM con suelo generoso de
   512 MiB, 1/8 de la RAM física y techo 1 GiB — calibrado contra
   la línea base, donde 64 MiB devolvía el heap pero hacía la
   tabla unas 5 veces más lenta. El `GOMEMLIMIT` del dueño manda;
   `CHASE_RAM_OFF=1` lo apaga y `CHASE_RAM_LIMIT_MIB` fija el valor
   del dueño. Tras un turno o herramienta pesada (heap ocioso
   >48 MiB) y en idle se llama `FreeOSMemory` con rate-limit, para
   que el PSS post vuelva cerca del reposo.
4. **Hibernación idle.** Tras `CHASE_IDLE_HIBERNATE_MIN` minutos
   sin turnos (defecto 15, 0 apaga) se sueltan las cachés
   derivadas: cuerpos de skills cargados, copia en RAM de sesiones
   (lo canónico, incluido el documento del hilo, queda en
   `sessions.json` y se recarga al usarlo), caché de búsqueda web
   y LRU de términos. Nunca con un turno en curso.
5. **Inmutables sin copiar.** El bucle de herramientas ya no
   acumula el prompt creciente ni duplica observaciones en otra
   cadena: prompt base inmutable, última observación íntegra
   (podada a 6000 runas), anteriores con presupuesto total de
   6000 runas y cadena de citas con techo total de 24.000 runas,
   cortes declarados.
6. **Límites antes de ejecutar.** Techo declarado de entrada
   `CHASE_MAX_INPUT_MIB` (defecto 16 MiB) en stdin canalizado,
   línea de terminal, JSONL del modo agente, chat desktop y
   `/v1/chat/completions` (413 declarado; antes 128 MiB o sin
   cota). Salida de herramienta con techo en origen de 16.000
   runas, corte declarado en el texto.
7. **Perezoso.** Skills: solo el frontmatter queda residente; el
   cuerpo se lee de `SKILL.md` al coincidir y se puede soltar.
   Catálogo y registry de herramientas se construyen una vez y se
   cachean (con índice por nombre/alias). Motor local: ya no
   arranca al nacer el proceso; arranca en la primera llamada real
   al modelo, una sola vez por proceso (la reserva offline igual).
   `CHASE_LOCAL_ENGINE_EAGER=1` restaura el arranque inmediato.
   Los slots auxiliares conservan sus propios endpoints.
8. **Benchmark y compuerta.** `scripts/medir-ram.py` mide PSS
   reproducible (reposo, tabla pico/post, daemon contra dos
   procesos) y el job `ram` de CI exige que el PSS post vuelva
   cerca del reposo.

## Medición

Medido sobre el binario real (PSS de `/proc/<pid>/smaps_rollup`,
HOME fresco por réplica, rutas deterministas; línea base 0.30
N=5, adopción N=5 en tabla/daemon y N=3 en sesiones/skills; la
medición se hizo sobre la rama de adopción antes de reconciliarla
como 0.38, detalle y datos crudos en el informe de adopción de la
casa):

| Escenario | 0.30 (base) | Adopción (0.38) | Δ |
|---|---|---|---|
| api reposo | 21.708 KiB | 22.332 KiB | ruido |
| api tabla 200k×8 pico | 351.288 KiB | 359.188 KiB | no baja, por diseño |
| api tabla post 6 s | 351.092 KiB (no volvía) | 36.516 KiB | **−89,6 %** |
| daemon scheduler+api (1 proceso) | — | 24.632 KiB | **−29,5 %** vs 2 procesos |
| api+scheduler (2 procesos, suma) | — | 34.960 KiB | referencia |
| reposo con 200 skills (cuerpo ~8 KiB) | 39.724 KiB | 30.224 KiB | **−23,9 %** |
| 1 sesión ×10 turnos, post | 26.692 KiB | 27.180 KiB | ruido |
| 10 sesiones ×1 turno, post | 26.752 KiB | 26.356 KiB | ruido |

El pico de la tabla no baja (el límite blando es generoso a
propósito para no castigar el trabajo); lo que cambia es que el
post vuelve cerca del reposo en vez de quedarse en el pico
indefinidamente. El daemon ahorra ~10,3 MiB frente a dos
procesos con solo dos canales; con telegram/whatsapp el ahorro
crece. Reposo y sesiones quedan en el mismo vecindario que la
0.30 (diferencias dentro del ruido entre réplicas).

## Límites declarados

Instaladores, ISO y workflows de release sin tocar, en espera de la
palabra del dueño. El daemon no se activa en producción en esta
versión y no se ha probado contra Telegram/WhatsApp reales: la
prueba real del dueño sigue siendo la compuerta. Con motor local, el primer turno que necesita modelo
paga el arranque del motor (antes lo pagaba el boot); el estado
puede mostrar el motor configurado antes de que esté residente.
