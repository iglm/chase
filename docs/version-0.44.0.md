# Chase 0.44.0 — Plásmidos Wasm en el núcleo

Autor: Lucas Mateo Tabares Franco · Licencia MIT

WebAssembly entra al núcleo de Chase con wazero v1.10.1 (Go puro, sin CGO, Apache-2.0; fork `iglm/wazero`, estrella puesta). Un plásmido es un módulo `.wasm` con manifiesto: hash SHA-256 verificado, capacidades contra lista permitida (`calculations`), sandbox sin archivos/red/secretos, tope 16 MiB de memoria y 5 s por llamada, local a 0 tokens. Di «plásmido wasm» y corre el demo embebido add(19, 23) = 42. Peso medido en CI: binario Linux amd64 de 16.654.596 bytes con wazero dentro; Lucas decidió que el peso no importa frente a tenerlo en el núcleo. Detalle: [plasmidos-wasm.md](plasmidos-wasm.md) · medición: [wasm-medicion-resultado.md](wasm-medicion-resultado.md).
