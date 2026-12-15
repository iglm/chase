# Chase 0.10.3

Fix: citations from PDFs with subsetted fonts (WeasyPrint and similar) no longer come out corrupted. Chase interprets each font's ToUnicode map following Tf selection, so CID codes decode to the real letters ("Congreves", not "& R Q J U H Y H V"). Unmapped glyphs are dropped and garbage lines from fonts without ToUnicode are filtered: unreadable text is never cited as prose. Tested against Lucas's humic-acids book (341 pages), whose references used to extract as garbage.

[Español](version-0.10.3.md)
