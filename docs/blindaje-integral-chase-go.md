# Blindaje integral de Chase — 7 frentes

[English](blindaje-integral-chase-go.en.md)

Evaluación aplicada del documento de Lucas Mateo Tabares Franco y
Gemini (v3), implementada en Go con biblioteca estándar, 0 tokens en
operación local y sin dependencias nuevas. El código se escribió
contra el Chase real; no se pegó el código del documento.

## Frentes

1. **Router sin colisiones** (`internal/router/guard.go`):
   arbitraje por confianza 0–100; <40 no dispara, empate cercano o
   confianza media pide desambiguación en 1 línea, ≥70 ejecuta.
   Charla abierta sin datos estructurados nunca se secuestra
   («no tengo un plan para hoy», «mi meta es descansar»).
2. **UX humana** (`internal/session/human_ux.go`): fusión de
   ráfagas de mensajes en ventana corta y pila de deshacer acotada
   (10) persistida atómica 0600, con «deshacer» en lenguaje natural.
3. **Puente híbrido** (`internal/agent/hybrid_bridge.go`): el
   modelo barato solo normaliza parámetros (máx. 80 tokens de
   salida, texto cercado como dato no confiable); la salida se
   valida contra lista permitida y el cálculo exacto lo hace Go.
   Sin modelo o presupuesto: falla cerrado pidiendo el dato.
4. **Móvil** (`internal/ui/mobile_format.go`): modo compacto
   resultado-primero con truncamiento declarado y lock de archivo
   portable con TTL que se recupera si Android mató el proceso.
5. **Recolector de basura** (`internal/storage/gc.go`): temporales
   huérfanos, locks vencidos y rotación de ledgers JSONL >5 MiB,
   solo dentro del directorio de estado; enlaces simbólicos nunca
   se siguen ni se borra a través de ellos.
6. **Telemetría de falsos positivos**
   (`internal/telemetry/false_positive.go`): detecta «no me refería
   a eso», registra solo herramienta/conteo/fecha (nunca el texto
   privado) y sube el umbral de disparo +5 por reincidencia (tope 92).
7. **Gobernanza por tandas** (`docs/protocolo-tandas.md`): puerta
   dura de pruebas entre tandas A→B→C→D.

## Evidencia

`go vet` y `go test` verdes en router, telemetry, session, ui,
storage y agent (servidor, copia temporal), con pruebas de
no-secuestro conversacional, desambiguación, ráfaga+deshacer
persistido, lock vencido, GC con perímetro anti-symlink, puente con
lista permitida y umbral autoajustado.

## Límites honestos

Los paquetes quedan probados como biblioteca; el cableado completo
en el flujo de mensajes (ráfaga en Telegram/WhatsApp, deshacer sobre
planes/notas, GC programado, puente híbrido en vivo) entra en la
siguiente tanda para no pisar la misión del motor de planes que
corre en paralelo sobre `internal/agent`. Prueba en teléfono real
pendiente.
