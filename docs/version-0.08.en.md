# Chase 0.08 — No truncation on phones

Author: Lucas Mateo Tabares Franco · MIT License

[Español](version-0.08.md) · [English](version-0.08.en.md)

## What changed

The root cause of universal mobile truncation was that the interface was born for computers and several pieces kept desktop measurements: grids with fixed minimums, buttons that did not wrap their text, one-line chat titles with ellipsis, tabs in a scrolling row, and boxes that could push total width. On a phone that looked like cut text, split buttons, and lines off screen.

Now the phone's real width rules. No content can push the screen sideways; buttons wrap their full text; chat titles and hints read in full on mobile; grids, tabs, fields, and dialogs adapt to available width; images and videos never exceed their box; and wide tables or code blocks scroll inside their own box without breaking the page. The APK uses this same desktop interface, so the fix applies equally on Android and adapted desktop.

## Verification

Real rendering at 320, 360, and 412 pixel widths: document width equals screen width in all three cases, with no visible elements off screen and no text clipped by hidden overflow. The closed sidebar stays off screen by design as a drawer and enters fully when opened.
