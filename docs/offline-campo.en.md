# Field offline and local reserve

[Español](offline-campo.md)

Author: Lucas Mateo Tabares Franco · MIT License

Say **"prepárame para offline"** (prepare me for offline, or
"modo campo"). Chase recommends the tested model for your
machine's RAM, asks first, and only on yes downloads the model
and its own engine once. They become a **reserve**: your API,
daily model and key are untouched. Online your API answers;
offline, the fallback chain (backup models, your local
9Router/OmniRoute gateway if configured — note: the gateway
runs locally but its providers are online, it is not offline—)
finally lands on the local model, which truly works without
internet at zero per-use cost. Say no and Chase remembers
(`CHASE_OFFLINE_OFFER=declined`) and won't insist.

Config: `CHASE_LOCAL_MODEL_FILE` (absolute path),
`CHASE_OFFLINE_MODEL_ID`, `CHASE_OFFLINE_FALLBACK=on|off`.
The engine port is dynamic and never saved to the config file.
