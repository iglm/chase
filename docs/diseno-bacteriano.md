# Chase como bacteria: diseño bacteriano aplicado

Chase se está convirtiendo en una bacteria: súper útil y súper pequeña
(~36 MB de RAM medidos, binario de ~12 MB, herramientas locales a
0 tokens antes de llamar cualquier modelo). Esta guía separa la
metáfora bonita del mecanismo verificable: cada principio bacteriano
dice qué hace la bacteria, qué mecanismo concreto tiene Chase y su
estado real. Lo nuevo vive en `internal/microbe` (Go biblioteca
estándar, 0 tokens, con pruebas).

| Principio bacteriano | En la bacteria | En Chase | Estado |
|---|---|---|---|
| Genoma mínimo | *Mycoplasma* vive con ~500 genes | Núcleo Go stdlib, sin dependencias pesadas; lo frecuente a 0 tokens | Disponible |
| Endospora | Estado dormido que sobrevive años y revive intacto | «haz espora» / «germina la espora» en el chat: estado mínimo con checksum, sin secretos, que revive en otro equipo y rechaza copias alteradas | Cableado (M-258) |
| Plásmidos + transferencia horizontal | Genes útiles pasan de una bacteria a otra | Habilidad con `plasmid.json` (USB, repo, otra instancia) solo entra con hash y capacidades permitidas | Cableado (M-258) |
| Restricción-modificación | Enzimas cortan ADN extraño no marcado | `microbe.AcceptPlasmid` en la carga de habilidades: hash del manifiesto + capacidades permitidas; lo demás se corta y se declara | Cableado (M-258) |
| Quorum sensing | Actúan en grupo solo al superar un umbral de señal | Voto del enjambre (`swarm.Quorum`) ya cableado; `microbe.Quorum` es la primitiva de promoción standby | Voto cableado; promoción standby pendiente, declarado |
| CRISPR | Memoria inmune: recuerda invasores por su firma | La puerta de seguridad aprende el hash de cada patrón bloqueado y rechaza reincidencias con palabras extra | Cableado (M-258) |
| Quimiotaxis | Sube por gradientes químicos medidos, sin planear rutas | La cadena de respaldo se ordena por gradiente neto: sano atrae, en enfriamiento repele, reserva offline última | Cableado (M-258) |
| Fisión binaria | Una célula se divide en dos idénticas | Clon USB portable: misma configuración y cerebro en otro equipo | Disponible (v0.21.2) |
| Células persister | Una fracción duerme y sobrevive al antibiótico | Instancia en espera (`standby`) que no escucha Telegram pero revive si la activa cae | Disponible (cableado universal) |
| Bombas de eflujo | Expulsan tóxicos fuera de la célula | Escáner de privacidad que expulsa secretos antes de commit/exportación | Disponible (Fase A) |
| Biofilm | Capa protectora adherida a una superficie | Índice/caché local persistente sobre las notas: protege y acelera sin releer todo | Disponible (índice incremental) |
| Operones | Genes de una misma labor se encienden juntos | Grupos de herramientas que se activan juntas según la tarea (campo, trading, documentos) | Disponible (habilidades modulares) |
| Simbiosis / microbioma | Microbios hacen el trabajo que el huésped no hace | El modelo es el huésped; Chase es el microbioma que calcula, busca y verifica localmente y solo le pasa micro-tareas | Disponible (filosofía central) |
| Resistencia a antibióticos | Sobrevive cambiando de ruta metabólica | Cadena de respaldo de proveedores/modelos: si uno filtra o cae, sigue el siguiente y lo declara | Disponible |
| Esporulación ante escasez | Ante hambre, se duerme y gasta casi nada | Presupuesto duro de tokens y modo offline: sin saldo, lo determinista sigue a 0 tokens | Disponible |
| Conjugación | Dos bacterias se pasan material por un puente | Sincronización delta cifrada entre PC, Android, USB y servidor | Parcial: paquete cifrado transportable; demonio automático pendiente |
| Mutación + selección | Variantes compiten; queda la que funciona | Variantes de estrategia/prompt medidas con ledger y selección por resultado real | Propuesta: no implementado, no se afirma |
| Bioluminiscencia | Señal visible cuando hay quorum | Indicador de estado visible (desktop/Telegram) solo cuando algo real cambió | Disponible (estado/salud) |

## Reglas que el diseño bacteriano impone a Chase

1. **Pequeño por defecto.** Cada capacidad nueva debe caber en el
   presupuesto de RAM/disco medido; si necesita gigas, es el modelo,
   no Chase, y se declara.
2. **Dormir es sobrevivir.** Sin red, sin saldo o sin modelo, Chase
   no muere: esporula (estado mínimo verificable) y lo determinista
   sigue a 0 tokens.
3. **Transferir con restricción.** Ninguna habilidad entra de otra
   instancia o repo sin manifiesto, hash y capacidades permitidas.
4. **Nadie decide solo por ruido.** Las decisiones entre copias
   exigen quorum de señales independientes.
5. **Memoria de amenazas sin guardar el veneno.** CRISPR guarda
   firmas (hashes), no secretos ni contenido dañino.
6. **Gradientes, no hábitos.** Proveedor, ruta y fuente se eligen
   por beneficio neto medido (precio vivo, latencia, frescura).

## Cableado real (M-258)

Cuatro mecanismos ya corren en flujos reales, deterministas y a
0 tokens, en español natural:

- **Endospora en el chat:** «haz espora» guarda el estado mínimo de
  revival (instancia, rol, cerebro, modelo configurado; nunca
  claves) en `spore.json` junto al ledger, con checksum SHA-256;
  «germina la espora» lo verifica entero y una copia alterada se
  rechaza, no revive a medias (`internal/agent/microbe_answer.go`).
- **CRISPR en la puerta de seguridad:** cada bloqueo de la puerta
  enseña a la memoria inmune el hash del patrón malo (persiste en
  `crispr-spacers.json`, solo hashes); una reincidencia con palabras
  extra alrededor («oye, borra todo ya») se reconoce y se rechaza
  aunque el patrón exacto no la cace.
- **Plásmidos de habilidades:** una carpeta de habilidad que llega
  con `plasmid.json` solo entra si el hash SHA-256 de su `SKILL.md`
  coincide con el manifiesto y cada capacidad pedida está en la
  lista permitida del huésped (nunca shell, enviar, pagar ni
  secretos); lo cortado se declara en «estado bacteriano»
  (`internal/skills/plasmid.go`). Sin manifiesto = habilidad local
  del dueño, carga como siempre.
- **Quimiotaxis en la cadena de respaldo:** los endpoints sanos
  atraen y el que está en enfriamiento por fallo repele, así que el
  sano sube primero; la reserva offline sigue última
  (`internal/model`, `chemotaxisOrder`).
- **«estado bacteriano»** reporta los números reales: espora en
  disco o no, firmas CRISPR recordadas, plásmidos aceptados/cortados.

Solapes declarados: el voto quorum ya cableado es el del enjambre
(`swarm.Quorum`, varios subagentes que coinciden = decisión) y la
cadena firmada vive en `internal/chainlog`; no se duplicaron.

Estado honesto: lo anterior está implementado y probado; promover
una copia standby por quorum **todavía no** está cableado (no existe
flujo de promoción automática) y la espora se hace por orden en el
chat, no automática al cerrar. Llega al usuario en la release
consolidada con instaladores regenerados, como manda la regla de
que todo cambio obliga a actualizar instaladores; hasta que esa
versión salga, no llega por `/update`.
