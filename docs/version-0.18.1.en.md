# Chase 0.18.1 — /update without depending on the GitHub API quota

[Español](version-0.18.1.md)

If GitHub answers 403/429 on `/update` (temporary limit of its
unauthenticated public API, 60 requests/hour per IP), Chase no
longer gets stuck: it follows the public Releases redirect to learn
the new tag and builds the known download URLs. Installing still
requires a verified SHA-256 against `SHA256SUMS.txt` and a `.prev`
backup. Includes everything from 0.18.0 (safe local hands and the
OpenRouter model picker).
