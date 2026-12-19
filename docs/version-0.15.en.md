# Chase 0.15 — Five local capabilities, ideas harvested in depth

On 2026-12-19 Lucas Mateo Tabares Franco approved harvesting
the five capabilities from an X post, with express orders to
review each repository in depth in its real source before
implementing. ripgrep (BurntSushi, Unlicense or MIT), fd
(sharkdp, MIT or Apache-2.0), ast-grep (MIT), tokei (MIT or
Apache-2.0) and hyperfine (sharkdp, MIT or Apache-2.0) were
reviewed, licenses verified in their own files. No code was
copied and no external binary was bundled: the ideas were
reimplemented in native Go, so they work the same on Windows,
Linux, macOS, Termux and the APK, with no installs to ask for
and at 0 model tokens.

Fast text search with short context, a file finder by name,
extension, size and date, folder statistics counted in
parallel, a before/after measurer with warmup, repetitions
and variation, and structural Go search with the standard
library parser, including a two-step mass rename that only
writes after express confirmation. Measured on a 6,000-file
corpus: search time at parity with sequential reading on a
CPU-limited machine, honestly declared, and an estimated
token saving from about 38,300 tokens for reading the matching
files whole down to about 2,027 for the matching lines with
short context. Searching your own files never goes to the web.
Full Spanish note: [version-0.15.md](version-0.15.md).
