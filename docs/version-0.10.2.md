# Chase 0.10.2

Arreglo: leer una carpeta de solo lectura (como el cerebro del servidor) ya no falla por no poder guardar `.chase-library.json` dentro de ella. El índice y la memoria semántica caen fuera de la carpeta, en la carpeta de estado de Chase, se reutilizan en la siguiente lectura y la respuesta declara la ruta.

[English](version-0.10.2.en.md)
