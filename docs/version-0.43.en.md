# Chase 0.43 — Granting the Termux permission imports and restarts

[Español](version-0.43.md) · [English](version-0.43.en.md)

Lucas tested 0.42 on his Reno7 (2026-12-21): RUN_COMMAND permission
granted, allow-external-apps bridge green, Termux and Termux:API
green in the doctor panel, but the chat stayed degraded with no
model and the Gemini API he already had configured in Termux was
not imported.

## Root cause (proven in code)

1. `MainActivity.onRequestPermissionsResult` only handled the
   microphone (code 2) and ignored code 7 (RUN_COMMAND). Granting
   the permission — on open or from the panel's "Pedir permiso
   RUN_COMMAND" button — triggered neither import nor restart.
2. On open, the APK requested the permission and started the
   embedded binary immediately: the import ran before the grant,
   failed silently, and the degraded process stayed alive with the
   doctor all green.
3. The "Importar configuración de Termux" button only lived on the
   startup screen, which disappears once the interface loads: once
   degraded there was no reachable button and no declared result.
4. A stored but undecryptable key counted as own configuration and
   blocked import forever; and Gemini imported without a declared
   provider sat behind the keyless openrouter default provider,
   which discarded it.

## Fix

- Granting RUN_COMMAND imports the Termux configuration and
  restarts the embedded binary; denying it is declared plainly.
- Every open with no usable own configuration and the permission
  already granted imports by itself before starting, declaring the
  result; returning from system Settings with the permission newly
  granted retries once.
- Visible "Importar configuración de Termux" button in the Termux
  panel, in "Configurar Chase" and on the startup screen, with a
  declared result: what it imported (provider and key names, never
  values) or which link was missing (Termux, permission, panic
  bridge, Termux not answering, or no keys in its chase setup).
- Gemini alone without a declared provider rules as the google
  provider, also as a rescue when the APK had openrouter stored
  without a key; an undecryptable key no longer blocks import.
- Exact-case regression: Gemini in Termux's chase.env exports in
  full to the APK, and granting the permission afterwards imports.

## Activation

Install the 0.43 APK over the previous one (data kept) and open
Chase: if the permission is already granted it imports your Termux
Gemini by itself and enters with a model; if it asks, grant it and
the import runs right then. The Termux panel's "Importar
configuración de Termux" button repeats the import whenever you
want, declaring the result. Without Termux, "Configurar Chase"
inside, as always.

## Owner's real test

Lucas installed the 0.43 APK on his OPPO Reno7 on 2026-12-21 and confirmed: "it worked". The APK imported his Gemini configuration from Termux and entered with a model. The APK↔Termux chain is thus proven on a real phone, not only in tests.
