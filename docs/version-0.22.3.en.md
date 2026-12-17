# Chase 0.22.3 — Never return the task: gold, documents, freer AI

[Español](version-0.22.3.md)

Author: Lucas Mateo Tabares Franco · MIT License

- **Gold and markets (M-317):** market analysis questions go
  straight to cited web research with current price and weekly /
  monthly trend. Chase no longer asks you to rephrase as a search.
- **Document in thread (M-318/M-319):** a Telegram document is
  read from its bytes, never as a temp path treated as a command.
  No caption: deterministic card at 0 tokens. With caption:
  answered from relevant fragments. The follow-up "according to
  this document" answers from the bounded text kept in the
  thread, without re-uploading. A path with a second `/` is
  never a slash command.
- **Freer AI (M-320):** local still comes first, but without an
  image/speech auxiliary Chase delivers a local result now (SVG /
  read-aloud text) instead of "repeat your request"; the open
  budget rises to 4000 input / 1500 output under the same hard
  daily cap, and the system prompt chains tools in one turn,
  confirming only consequential actions.
- **No premium:** the free version stays complete and functional.
