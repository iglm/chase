# Chase 0.10.2

Fix: reading a read-only folder (such as the server brain) no longer fails because `.chase-library.json` cannot be saved inside it. The index and semantic memory fall back outside the folder, into Chase's state directory, are reused on the next read, and the reply declares the path.

[Español](version-0.10.2.md)
