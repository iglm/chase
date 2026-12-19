<div align="center">

[Español](README.md) · [English](README.en.md) · [中文](README.zh-CN.md) · [Português](README.pt.md) · [Français](README.fr.md) · [Deutsch](README.de.md) · [日本語](README.ja.md) · [한국어](README.ko.md) · [Русский](README.ru.md) · [हिन्दी](README.hi.md)

# 🐶 Chase

### Der leichte persönliche Agent, der mit den Händen arbeitet und den Mund nur ausgibt, wenn nötig

**[⬇️ Installieren](#-chase-installieren--ein-einziger-befehl)** ·
[Releases](https://github.com/iglm/chase/releases) ·
[Anbieter](docs/proveedores.md) ·
[Technologien des Autors](docs/tecnologias-del-autor.md) ·
[Stand](docs/ESTADO.md) ·
[Filita](docs/filita.md) · [Intelligente Warteschlange](docs/cola-inteligente.md) · [Bakterielles Design](docs/diseno-bacteriano.md) ·
[🎬 Tutorial-Videos](docs/videos-tutoriales.md)

**Autor: Lucas Mateo Tabares Franco · MIT-Lizenz · Go · Ein einziges Binary**

[![Release](https://img.shields.io/github/v/release/iglm/chase?label=release&color=84cc16)](https://github.com/iglm/chase/releases/latest)
[![CI](https://github.com/iglm/chase/actions/workflows/ci.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/ci.yml)
[![Android](https://github.com/iglm/chase/actions/workflows/android.yml/badge.svg)](https://github.com/iglm/chase/actions/workflows/android.yml)
[![License: MIT](https://img.shields.io/badge/license-MIT-blue.svg)](LICENSE)
[![Schaufenster](https://img.shields.io/badge/vitrina-chase.lucasmateo.cloud-84cc16)](https://chase.lucasmateo.cloud)

![Chase, der echte Shih Tzu von Lucas Mateo Tabares Franco](docs/assets/hero-chase.webp)

*Chase trägt den Namen von Lucas' Shih Tzu: klein, treu und immer aufmerksam. Er bellt nicht für alles. Zuerst schaut er, rechnet, sucht in seinem Gedächtnis… und nur wenn nötig, spricht er mit dem Modell.*

</div>

<div align="center">

## ⬇️ Chase installieren — ein einziger Befehl

**Kopieren, einfügen, Enter. Keine komplizierten URLs, nichts kompilieren.** Danach öffnet sich die geführte Einrichtung von selbst; danach nur `chase`.

</div>

### 🪟 Windows — PowerShell

```powershell
irm https://raw.githubusercontent.com/iglm/chase/main/scripts/install.ps1 | iex
```

### 📱 Termux (Android)

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🐧 Linux · 🍎 macOS

```bash
curl -fsSL https://raw.githubusercontent.com/iglm/chase/main/scripts/install.sh | sh
```

### 🤖 Android — direktes APK

**Android: aktuelles APK nicht veröffentlicht (Keystore-Blockade); Termux oder WhatsApp/Telegram nutzen**
· Alle Plattformen und Versionen:
[Releases](https://github.com/iglm/chase/releases)

### 📦 Installer direkt herunterladen (ohne Befehle)

| Dein Gerät | Herunterladen | Was du tust |
|---|---|---|
| 🪟 Windows 10/11 | **[⬇️ chase-windows-amd64.zip](https://github.com/iglm/chase/releases/latest/download/chase-windows-amd64.zip)** | Entpacken und `chase.exe setup` ausführen; dann `chase.exe` |
| 🤖 Android (Telefon) | APK noch nicht veröffentlicht — Termux | Termux oder Telegram/WhatsApp nutzen |
| 💾 Portabler USB | **[⬇️ chase-usb-portable.zip](https://github.com/iglm/chase/releases/latest/download/chase-usb-portable.zip)** | Auf dem USB entpacken, Telegram/Desktop-Starter öffnen; Anleitung: [docs/usb-portable.md](docs/usb-portable.md) |
| 🐶 USB-Mini-Betriebssystem | **[⬇️ chaseusb.apkovl.tar.gz](https://github.com/iglm/chase/releases/latest/download/chaseusb.apkovl.tar.gz)** | Startet einen x86_64-PC vom USB mit minimalem Alpine und Chase auf der Konsole; Anleitung: [docs/usb-mini-sistema-operativo.md](docs/usb-mini-sistema-operativo.md) |
| 🐧 Linux PC/Server | **[⬇️ chase-linux-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-amd64.deb)** | Entpacken (oder `sudo apt install ./chase-linux-amd64.deb`) und `chase setup` |
| 🍎 macOS Apple Silicon | **[⬇️ chase-macos-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-arm64.tar.gz)** | Entpacken und `./chase setup` |
| 🍎 macOS Intel | **[⬇️ chase-macos-amd64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-macos-amd64.tar.gz)** | Entpacken und `./chase setup` |
| 📱 Termux (Android) | **[⬇️ chase-termux-android-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-termux-android-arm64.tar.gz)** | In Termux entpacken und `chase setup` |
| 🐧 Linux ARM64 / Raspberry Pi 64-bit | **[⬇️ chase-linux-arm64.tar.gz](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.tar.gz)** · **[.deb](https://github.com/iglm/chase/releases/latest/download/chase-linux-arm64.deb)** | Entpacken oder `.deb` installieren und `chase setup` |
| 🐧 Linux ARMv7 / ARMv6 / 386 | **[ARMv7](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv7.tar.gz)** · **[ARMv6](https://github.com/iglm/chase/releases/latest/download/chase-linux-armv6.tar.gz)** · **[386](https://github.com/iglm/chase/releases/latest/download/chase-linux-386.tar.gz)** | Alte Geräte und kleine Boards |
| 🖥️ Linux RISC-V / ppc64le / s390x | **[RISC-V](https://github.com/iglm/chase/releases/latest/download/chase-linux-riscv64.tar.gz)** · **[ppc64le](https://github.com/iglm/chase/releases/latest/download/chase-linux-ppc64le.tar.gz)** · **[s390x](https://github.com/iglm/chase/releases/latest/download/chase-linux-s390x.tar.gz)** | Server und spezielle Architekturen |
| 🔐 Download verifizieren | **[SHA256SUMS.txt](https://github.com/iglm/chase/releases/latest/download/SHA256SUMS.txt)** | Vergleiche das SHA-256 deiner Datei |
| 🗂️ Alle Versionen | **[Releases](https://github.com/iglm/chase/releases)** | Vollständige Installer-Historie |

> Du hast Chase schon installiert: lade nichts herunter, schreibe **`/update`** im Chat und er steigt allein zur neuesten stabilen Version auf.

<div align="center">

Am Ende, auf jedem System:

**Die geführte Einrichtung öffnet sich beim Installieren von selbst**: kurzer Schritt-1-Bildschirm mit OpenRouter, MODELO LOCAL RECOMENDADO POR CHASE nach deinem RAM, vorkonfiguriertem 7API, geführtem Custom und allen Anbietern hinter „alle sehen“ → **`chase`** öffnet den Chat · **`chase desktop`** den Desktop. Telegram und WhatsApp sind optional, niemals Voraussetzung. Einmal installiert, aktualisiert er sich allein mit **`/update`**.

Detail pro Plattform: [docs/instalacion.md](docs/instalacion.md)

🎬 **Lieber als Video sehen?** Interaktiver Tutorial-Weg aus 30 Videos, in Lernreihenfolge und mit Übung nach jedem: [Chase von null — Playlist der Tutorial-Videos](docs/videos-tutoriales.md)

</div>

---

## 🔓 Keine eigene Zensur: Chase begrenzt legale Inhalte für Erwachsene nicht

**Chase setzt keine eigenen Filter und keine Zensur über legale Inhalte
für Erwachsene zwischen Erwachsenen.** Das ist die ausdrückliche und
dauerhafte Entscheidung seines Besitzers Lucas Mateo Tabares Franco:
Chase begrenzt, predigt und verweigert legale Themen für Erwachsene
nicht, die Suche behält deine Anfrage genau so, wie du sie geschrieben
hast, und wenn ein externes Modell sie ablehnt, versucht Chase einen
anderen Weg, statt die Ablehnung als endgültige Antwort zu liefern. Die
einzigen Grenzen sind rechtliche und operative: Minderjährige, nicht
einvernehmliche und illegale Inhalte werden immer abgelehnt, und
Zerstörerisches oder Folgenreiches verlangt die Bestätigung des
Besitzers. Diese Politik darf ohne das ausdrückliche Wort des Besitzers
nicht umgekehrt werden: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Aktueller Stand 0.06: die geführte Einrichtung öffnet sich beim
Installieren von selbst, Schritt 1 ist ein kurzer Bildschirm mit
OpenRouter, dem von Chase empfohlenen lokalen Modell nach deinem RAM,
vorkonfiguriertem 7API, geführtem Custom und der vollständigen
Anbieterliste hinter „alle sehen“; „diagnostica mi celular“ liest dein
Gerät lokal mit 0 Tokens und gibt ein ehrliches Urteil mit sicherem
Plan; der Gesprächsfaden bleibt erhalten, ohne Zehntausende Tokens pro
Runde zu verbrennen; das APK ist wegen der Keystore-Blockade noch nicht
veröffentlicht, auf Android nutzt du Termux oder Telegram/WhatsApp, und
Termux wurde bereits erfolgreich auf dem echten OPPO Reno 7a des
Besitzers installiert.

---

## 🧪 Adversarialer Benchmark: 1.000/1.000

Am 2026-12-17 bestand Chase eine echte adversariale Batterie gegen das kompilierte Binary: **1.000/1.000 Fälle mit Bezahlmodell (7API) und 1.000/1.000 mit lokalem Modell** (Qwen2.5-1.5B mit llama.cpp, ohne Ollama), 10 Kategorien × 100 Fälle, plus **versteckter Holdout 100/100 auf beiden Engines** und 30/30 schwere Aufgaben (CSV mit 500.001 Zeilen, 200-Seiten-Dokument, 100k-Zeilen-Logs). Wo Go rechnet, sucht oder aggregiert, hält lokal mit bezahlt mit; die Grenze des 1.5B ist lange offene Generierung. Ehrlicher Stand: Linux + Telegram batteriegetestet; ChaseOS in VM validiert, echte Hardware ausstehend. Download: [neueste Release](https://github.com/iglm/chase/releases/latest) (0.06 ausgerollt; neue Serie 0.01–0.06, nur letzte Release).




## 🚀 Neu in 0.01–0.06 (neue Serie, 0.06 ausgerollt)

Auf Anordnung von Lucas Mateo Tabares Franco (2026-12-18) wurden die früheren Releases gelöscht und die Nummerierung begann neu: **0.01 → 0.02 → 0.03 → 0.04 → 0.05 → 0.06**, und nur die letzte Release bleibt veröffentlicht. Notizen je Version in [CHANGELOG.md](CHANGELOG.md) und [docs/version-0.06.md](docs/version-0.06.md).

- **0.02 · PyBot-Regeln, Schatten-Schiedsrichter**: ein deterministischer Schiedsrichter mit 0 Tokens beobachtet jede Runde, protokolliert sie und hinterlässt eine wahrhaftige Fußzeile, entführt oder blockiert das Gespräch aber nie; Sicherheit und Anti-Injection gewinnen immer, Wissen reist als Daten mit Quelle, Gültigkeit und Hash und scheitert geschlossen, wenn es abgelaufen oder quellenlos ist, und ein Kurator stutzt den Überschuss ([PyBot-Regeln](docs/reglas-pybot.md)).
- **0.03 · Kondensat flüssiger Konversation, Modell zuerst**: das Modell conversiert, Werkzeuge sind die Hände und Regeln beschleunigen, ohne Türsteher zu sein; Gedächtnis in vier Schichten (Verlauf, Zustand, strukturierte Zusammenfassung und Langzeit), 12 breite Hände, Folgefragen erben typisierten Zustand mit Herkunft, validierte idempotente Werkzeugaufrufe mit Timeout, und nie Stille: Fehler werden erklärt ([flüssige Konversation](docs/conversacion-fluida.md)).
- **0.04 · Desktop-Kontrollzentrum**: `chase desktop` ist ein von Hermes inspiriertes Kontrollzentrum ohne kopierten Code, mit **102 verdrahteten Knöpfen** für Filita, Werkzeuge, Gedächtnis, Dateien und Budget, Sitzungen zum Duplizieren, Löschen und Exportieren, Systemthema, Tastenkürzeln und Barrierefreiheit sowie Anti-Symlink- und Anti-Geheimnis-Dateieingrenzung ([Desktop](docs/desktop-chats.md)).
- **0.05 · Installer repariert, einfacher Schritt 1**: Termux erhält eine echte Android-Binärdatei (PIE, kein „e_type 2“ mehr), der Installer öffnet die geführte Einrichtung selbst und Schritt 1 ist ein kurzer Bildschirm im Hermes-Stil mit unseren Optionen: MODELO LOCAL RECOMENDADO POR CHASE nach echtem Arbeitsspeicher mit lokalen Hilfsmodellen, vorkonfiguriertes 7API (nur Schlüssel einfügen) und geführtes Custom.
- **0.06 · Echte Handy-Diagnose**: Chase liest das Gerät, auf dem er läuft (Modell, Android, RAM, Speicher, Akku falls lesbar, große Ordner), mit 0 Tokens und ohne Modell, sagt, ob es noch taugt, was es bremst, und gibt einen sicheren Verbesserungsplan; nichts wird ohne deine Bestätigung gelöscht. Außerdem bleibt der Gesprächsfaden erhalten und legale Inhalte für Erwachsene werden nicht zensiert.
- **Parallele Subagenten-Filita, die nie blockiert**: bittest du um etwas anderes, während er arbeitet, bestätigt er sofort mit deinem Platz in der Schlange, Schnelles löst sich mit 0 Tokens ohne die Mission zu stoppen, verschiedene Chats laufen parallel und innerhalb einer Mission parallelisiert der Schwarm unabhängige Teile ([Filita](docs/filita.md) · [Schwarm](docs/swarm-subagentes.md)).
- **Experte für Termux und alle Plattformen**: zuerst Nur-Lese-Audit (`chase plataforma`, Alias `chase termux`), reversible bestätigte Änderungen, ohne Root und ohne proot, und Anleitung je Plattform für PC, Server, USB und Telefon ([Termux-Experte](docs/termux-experto.md) · [alle Plattformen](docs/plataformas-experto.md)).
- **Websuche zuerst**: bei einer aktuellen Frage sucht Chase im Web, bevor er antwortet, mit zweiter Engine und Umformulierung, falls die erste scheitert, zitiert die benutzten Quellen und ein Tor blockiert erfundene Zitate; ohne lebende Quelle sagt er es, statt zu füllen.
- **Fallback über lebenden Katalog**: die Ersatzkette baut sich aus den Modellen, die im lebenden Katalog deiner API wirklich verfügbar sind, per Sonden verifiziert (stark → günstig → lokal → Regeln); über die API sieht man nur ein Modell, `chase`, das intern skaliert.
- **Wasm-Plasmide**: kleine portable Fähigkeiten in einer WebAssembly-Box (wazero, reines Go) mit Manifest, SHA-256 und erlaubten Fähigkeiten; ohne Netz, ohne Dateien, ohne Geheimnisse, mit Speicher- und Zeitdeckeln, 0 Tokens ([Wasm-Plasmide](docs/plasmidos-wasm.md)).
- **Selbstverbesserung im Hermes-Stil, mit Bremsen**: Chase kann eigene Verbesserungen vorschlagen und vorbereiten, aber nichts Folgenreiches wird ohne Bestätigung des Besitzers angewendet, der Produzent genehmigt sich nie selbst und jede Verbesserung wird mit Evidenz geprüft, bevor sie versiegelt wird.

**Ehrlicher Stand der Serie**: kein APK veröffentlicht (Keystore-Blockade; auf Android Termux oder Telegram/WhatsApp nutzen), die ISO/ChaseOS ist in einer virtuellen Maschine validiert und **auf echter Hardware ungetestet**, und das Termux-Paket wurde bereits erfolgreich auf dem echten OPPO Reno 7a des Besitzers installiert, wenn auch nicht auf jedem Modell jeder Marke getestet: das Audit deines Telefons gilt über dem, was die Anleitung annimmt. Vollbild in [docs/ESTADO.md](docs/ESTADO.md).
---

## Die Idee in einem Satz

> **Die Hände machen die Arbeit; der Mund erklärt nur.**

Ein schwerer Agent steckt die vollständige Historie in jede Runde, lädt immer alle Skills und ruft das Modell sogar, um die Uhrzeit zu sagen. Chase macht das Gegenteil, wie auf einer gut geordneten Farm: die Waage wiegt, der Rechner rechnet, das Notizbuch erinnert und der Verwalter erklärt nur, was die Hände schon getan haben.

| Auf der Farm | In Chase | Kosten |
|---|---|---:|
| Die Waage meint nicht, wie viel der Kaffee wiegt | Exakte Go-Werkzeuge: Rechnung, Daten, Dokumente, Pläne | **0 Tokens** |
| Das Notizbuch behält nur das Wichtige | Markdown-Gehirn-Gedächtnis, relevante Fragmente | **0 Tokens** |
| Den bekannten Weg fragt man nicht | Deterministischer Router: Uhrzeit, Stand, Budget, Gedächtnis | **0 Tokens** |
| Den Chef ruft man nur zum Entscheiden | Billiges Alltagsmodell, starkes selten und explizit | Hartes Budget |
| Die Lagertür hat ein Schloss | Allowlist, Anti-SSRF, ohne Shell, Zustand 0600 | Sicherheit zuerst |

**Chase hängt nicht von einem Server, von GemBridge oder von Gemini ab.** Er funktioniert vollständig und allein, offline im Häufigen, auf deinem PC, deinem Server oder deinem Telefon. GemBridge ist eine **optionale** äußere Hand für große Aufträge; wenn er nicht da ist, läuft Chase gleich weiter und der Auftrag wartet.

> Mit Chase zu sprechen erfordert weder Telegram noch WhatsApp: `chase` öffnet den Terminal-Chat und `chase desktop` den lokalen Desktop.

Die geltende Version ist immer die des Badges oben und von [Releases](https://github.com/iglm/chase/releases/latest) —dieses README friert keine Zahl ein, die morgen alt ist—; Historie und Notizen pro Version in [CHANGELOG.md](CHANGELOG.md). Installer und APK werden pro stabiler Version in [Releases](https://github.com/iglm/chase/releases) veröffentlicht; ein bereits installierter Chase aktualisiert sich mit `/update` —SHA-256-Prüfsumme verifiziert, Backup der vorherigen Version und, ohne Prüfsumme, installiert er nicht—, damit kein Kunde alt wird, ohne es zu wissen.

## Belege, kein Rauch

![Tokens: Chase gegenüber Hermes](docs/assets/tokens-chase-vs-hermes.svg)

- Gleiche Aufgabe gemessen: **Chase 772 Tokens gegenüber 15.565 von Hermes** ([docs/chase-vs-hermes.md](docs/chase-vs-hermes.md)).
- Batterie von **1.000 Offline-Tests in 1.000/1.000** ([docs/pruebas-1000.md](docs/pruebas-1000.md)).
- Professioneller Benchmark mit dokumentierten, nicht versteckten Fehlern ([docs/benchmark-profesional.md](docs/benchmark-profesional.md)).
- Ehrlicher Vergleich Agent für Agent, mit Schwächen ([docs/comparativa-agentes.md](docs/comparativa-agentes.md)).
- Modelle im direkten Vergleich mit Kosten pro richtiger Antwort, gemessen und mit ihren Fehlern dokumentiert.

## So arbeitet er innen

![Chase-Architektur](docs/assets/arquitectura-chase.svg)

1. **Deterministischer Router** — Uhrzeit, Datum, Stand, Budget und Gedächtnissuche ohne Modell.
2. **Lokale Werkzeuge zuerst** — exakte Rechnung, Umwandlung, Daten, Dokumente und Planung in Go.
3. **Gehirn-Gedächtnis** — `MEMORY.md`-Index <10 KB + Themen + Tagebücher; lokale BM25-/semantische Suche und nur relevante Fragmente.
4. **Packer mit Budget** — kurzes System + Faden + passende Fragmente + Frage; Deckel pro Runde und pro Tag, JSONL-Ledger und geschlossener Fehler.
5. **Plan vor dem Ausführen** — Plan mit 5 Feldern, Schritte mit Stand und Beleg, Stapel-Ausführung lokaler Schritte und Done-Check.
6. **Modell in Stufen** — billig für den Alltag, stark nur selten; automatische Backup-Kette, durch Sonden verifiziert.
7. **Skills auf Nachfrage** — einzeiliger Index; der Körper lädt nur, wenn das Thema übereinstimmt.

## Karte der Fähigkeiten und Anleitungen

| Fähigkeit | Stand | Anleitung |
|---|---|---|
| Go-stdlib-Architektur, 0 Tokens lokal, minimales Modell | Verfügbar | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Technologien aus anderen Repos des Autors, mit Credits | Verfügbar | [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md) |
| Integration eigener Repos in Go (Welle 1) | Verfügbar | [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) |
| Universelle Fähigkeiten: Akten, Chronologien, Belege (0 Tokens) | Verfügbar | [docs/habilidades-universales.md](docs/habilidades-universales.md) |
| Phase A/B: Panzerung + lokale Werkzeuge (Duplikate, Tabellen, Hauptbuch, GPS-Foto, verschlüsseltes Backup, Doctor) | Nächste stabile via `/update` | [docs/fase-a-b-blindaje-herramientas.md](docs/fase-a-b-blindaje-herramientas.md) |
| Feldarbeit: Farm-/Excel-Register, Besuchsplanung, Spesen (0 Tokens) | Verfügbar | [docs/trabajo-de-campo.md](docs/trabajo-de-campo.md) |
| Lokaler Vernetzungsgraph (Desktop/Android) | Verfügbar | [docs/GRAPH_ENGINEERING.md](docs/GRAPH_ENGINEERING.md) |
| Offline mit kleinen Modellen + furchtlose Grenze | Verfügbar | [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md) |
| Hilfsmodelle nach Klasse: Definition, lokale ohne API und Live-Preis | Verfügbar | [docs/modelos-auxiliares.md](docs/modelos-auxiliares.md) · [docs/auxiliares-locales.md](docs/auxiliares-locales.md) |
| Sicheres Binance Spot, standardmäßig nur Lesen | Verfügbar | [docs/TRADING.md](docs/TRADING.md) |
| Universeller Trading- und technische-Analyse-Motor (optionales Modul) | Verfügbar, standardmäßig Paper/nur Lesen | [docs/TRADING.md](docs/TRADING.md) |
| Chase Negocios: CPM/PERT, Earned Value, KPIs, Pareto/RFM, Break-even (lokal und frei) | Verfügbar, 0 Tokens | [docs/negocios.md](docs/negocios.md) |
| Analytisches Paper-Trading: rollende Korrelation, Kalenderbänder, AR(p)-Basislinie, Register mit Kosten | Verfügbar, nur Analyse/Paper | [docs/TRADING.md](docs/TRADING.md) |
| Konnektoren, MCP und CLI | Verfügbar | [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md) |
| Binance-/Krypto-Spenden | Aktiv | [Chase unterstützen](#chase-unterstützen) · [.github/FUNDING.yml](.github/FUNDING.yml) |
| Handy-Diagnose, lebendiger Faden und legale Erwachseneninhalte ohne eigene Zensur (0.06) | Verfügbar | [docs/version-0.06.md](docs/version-0.06.md) · [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md) |
| Versionshistorie | Aktuell | [CHANGELOG.md](CHANGELOG.md) |

## Was er im Rucksack trägt

![120 deterministische Werkzeuge](docs/assets/herramientas-120.svg)

- **Natürliche Sprache ohne zu lernende Befehle**: Suchen, einen Link lesen, sich erinnern, programmieren, ein Projekt erstellen oder Gemini beauftragen wird in normalen Sätzen erbeten. `/update`, `/goal` und `/status` existieren, sind aber nicht Pflicht.
- **In Go vorgeladene Werkzeuge**: Rechner und Umwandlungen —Arroba, Kaffee-Carga und Fanegada inklusive—, mehrstufige Verkettung von Finanzen, Statistik und Agro, Hauptkatalog von **120 deterministischen Werkzeugen**, universelle Suite und fortgeschrittene Excel/PDF/Repo-Suite. Alles lokal, ohne Shell.
- **Daten, Formate und schwere Bücher**: CSV/TSV/JSON mit kolumbianischen Zahlen, Bürosoftware, Umwandlung mit SHA-256-Protokoll, PDF mit Zitaten pro Seite —ToUnicode-Karte, zitiert niemals unlesbaren Text—, EPUB und kompletter NotebookLM-artiger Ordner mit lokalem semantischem Gedächtnis und Zitaten pro Dokument.
- **Zitiertes Internet**: öffentliche Links ohne Konto und ohne Cookies mit [lectura-web-universal](https://github.com/iglm/lectura-web-universal) lesen, standardmäßig Suche ohne Schlüssel, Synthese mit Quellen [1][2] und Tor, das erfundene Zitate blockiert. Wetter, RSS-Schlagzeilen und offizielle TRM immer mit Quelle und Uhrzeit.
- **Tägliche Nutzung**: Erinnerungen mit Snooze, Notizen, Listen und Aufgaben, lokale Agenda mit `.ics`-Export, Dokumente, Projektmodus, lokale Mail, die **niemals allein sendet**, sichere Automatisierungen ohne Shell und deklarierte Sprachnotizen.
- **Vielfältige Konnektoren, MCP und CLI**: einziges Register in Desktop, Android, Termux und Linux; sage „Konnektoren“ und Chase listet für 0 Tokens, was auf diesem Gerät aktiv ist ([docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md)).
- **Sicheres Binance Spot**: nativer Go-stdlib-Client, standardmäßig Testnet und nur Lesen, Auszahlungen im Code blockiert; „saldo binance“, „precio binance BTCUSDT“ und Testorder für 0 Tokens ([docs/BINANCE.md](docs/BINANCE.md)).
- **Kanäle**: CLI, natives Android-APK —Chat, mit Keystore verschlüsselte Konfiguration, spanische Stimme und OCR auf dem Telefon—, Telegram mit vom Eigentümer genehmigtem Pairing, WhatsApp mit geschlossen fehlschlagender Allowlist und sicherer Cron ohne Shell.
- **`/goal`, Planer und Prompt-Verbesserer**: geplantes dauerhaftes Ziel, Planmotor mit Abhängigkeiten und Pflichtbeleg, und Autoübersetzer von Bitten für 0 Tokens. Gute Planung spart Stunden.
- **Optionale Delegation an Gemini via GemBridge**: Vertrag `chase-gembridge-v1`, Auftrag mit atomarem Lease und Heartbeat, Lieferung mit Beleg und Hashes, mechanische Verifizierung in Chase. Produzent ≠ Verifizierer. [docs/contrato-chase-gembridge.md](docs/contrato-chase-gembridge.md)

![Optionales GemBridge](docs/assets/gembridge-opcional.svg)

## Wähle deine Tür: der kurze Schritt-1-Selektor

![Chase wählt einen Anbieter unter mehreren Türen](docs/assets/proveedores-chase.webp)

Chase spricht **OpenAI-kompatible Chat Completions**, also bist du nicht mit einer einzigen API verheiratet. In `chase setup` und in Android **Configurar** wählst du aus der Liste und Chase füllt Basis-URL, Schlüsselvariable und Anfangsmodell aus —alles editierbar—:

**OpenRouter** (empfohlen) · Google Gemini · OpenAI · Groq · Together AI · DeepSeek · Mistral AI · xAI · **OmniRouter.app** · lokaler **9Router** · lokales **OmniRoute** · LiteLLM Proxy · Ollama Cloud · lokales Ollama · LM Studio · FreeLLM/freelm · llama.cpp · LocalAI · vLLM · Jan · GPT4All · anderer OpenAI-kompatibler.

Chase schlägt **OpenRouter**, die **offiziellen APIs** jeder Plattform oder ein **lokales Modell** auf deinem Gerät vor; er empfiehlt keine grauen Plattformen. Eine bereits existierende kompatible Konfiguration funktioniert weiter, ohne als Empfehlung zu erscheinen.

```bash
CHASE_PROVIDER=openrouter
OPENROUTER_API_KEY=tu-clave

# o un gateway local corriendo en tu equipo:
CHASE_PROVIDER=9router
NINE_ROUTER_API_KEY=tu-clave
```

Der Schlüssel eines Anbieters wird niemals still an einen anderen Host gesandt, und die Tür zu wechseln öffnet die Geldbörse nicht: hartes Budget und Ledger befehlen gleich. Vollständige Tabelle, erklärte Homonyme und Regeln: [docs/proveedores.md](docs/proveedores.md).

Ohne Schlüssel arbeitet Chase deterministisch + Gedächtnis für 0 Tokens. Schlüssel gehen nur über Umgebung oder Android-Keystore, niemals in Repo-Dateien oder im Chat; das Ledger speichert niemals den Text der Fragen.

## Installation und erster Test

> ⬆️ Die Ein-Schritt-Installationsbefehle stehen **ganz oben, in [Chase installieren](#-chase-installieren--ein-einziger-befehl)**. Dieser Abschnitt ist das Detail und die Kompilierung aus Code.

![Chase-Plattformen](docs/assets/plataformas-chase.svg)

Linux, macOS, Windows, Termux und Android-APK: [docs/instalacion.md](docs/instalacion.md) · [docs/android.md](docs/android.md) · [docs/plataformas.md](docs/plataformas.md) —was auf jeder Plattform zu erwarten ist, mit ehrlichen Android-Grenzen, ohne sie dem Desktop aufzuzwingen—.

```bash
go build -o chase ./cmd/chase
./chase setup                  # configuración guiada, selector corto del Paso 1
./chase "¿qué hora es?"         # determinista, 0 tokens
./chase "convierte 2 cargas a kilos"
./chase "planifica: vender mi libro sin gastar tokens"
./chase -dry "¿cómo ahorro tokens?"   # muestra prompt y estimación
```

Und in Telegram, ohne Befehle zu lernen:

```text
lee la carpeta /ruta/de/mis/libros
busca fertilización en café en mi carpeta
recuérdame mañana a las 7 buscar el precio del café
/goal vender mi libro sin gastar tokens
/update
```

## Repo-Struktur

```
cmd/chase/     CLI y servicios (Telegram, WhatsApp, scheduler)
internal/      110 paquetes: router, tools, memory, plan, goal,
               budget, model, library, pdfread, datatable,
               delegate, gembridge, telegram, whatsapp, updater…
android/       APK nativo; el mismo binario Go va como libchase.so
docs/          documentación bilingüe ES/EN con imágenes y diagramas
benchmarks/    arnés y datos crudos reproducibles
examples/      cerebro de ejemplo ficticio
deploy/        unidades systemd de ejemplo
scripts/       instaladores de una línea
```

Go 1.23, Standardbibliothek; einzige Abhängigkeit: `github.com/iglm/lectura-web-universal`, eigener Web-Lese-Motor. Ohne beliebige Shell, ohne Sitzungs-Cookies, ohne herunterladbare Plugins, Anti-SSRF, geschlossen fehlschlagende Allowlist und atomarer Zustand mit 0600-Rechten. Vollständige Härtung: [docs/endurecimiento.md](docs/endurecimiento.md) · [docs/blindaje-integral-chase-go.md](docs/blindaje-integral-chase-go.md).

## Technologien aus anderen Repos des Autors

Chase versammelt Technologien, die **Lucas Mateo Tabares Franco** in anderen eigenen Repos geschaffen hat, angepasst an Go und ein einziges Binary: [lectura-web-universal](https://github.com/iglm/lectura-web-universal) als einzige Abhängigkeit, den eigenen [turbovec-companion](https://github.com/iglm/turbovec-companion) im semantischen Gedächtnis, X/Facebook-Companions ohne Konto, optionale Delegation via [gembridge-companion-go](https://github.com/iglm/gembridge-companion-go) und die öffentliche Kontinuitäts- und Forschungsmethode. Das private Gehirn kommt nicht hinein; vom öffentlichen nur Methode. Kanonische Karte mit Credits, Lizenzen, was integriert ist, was optional ist und wie sich Chase aktualisiert, wenn der Autor einen Companion verbessert: [docs/tecnologias-del-autor.md](docs/tecnologias-del-autor.md). Integrationskarte Welle 1 (welches Go-Repo schon in Chase lebt, was Reimplementierung ist, was optional ist und was noch nicht behauptet wird): [docs/integracion-repos-go.md](docs/integracion-repos-go.md). Vernetzungsgraph des Gehirns, lokal und für 0 Tokens (Desktop, Android und `chase graph`): [docs/grafo-interconexiones.md](docs/grafo-interconexiones.md).

## Winzige Offline-Modelle und furchtlose Grenze

Weil Chase sehr wenige Tokens ausgibt, kann ein winziges lokales Modell ohne Agentenfähigkeiten ihn **offline** tragen —Chase ist der Agent: lokale Werkzeuge zuerst, Mikroaufgabe mit beschnittenem Kontext, strenger Vertrag, Reinigung und eine Reparatur— und ein **Grenz**-Modell wird furchtlos, selten und mit minimalem Kontext genutzt. **Wirklich getestet 6 Modelle von 360M bis 3B mit Kontext 2048** (RAM, Platte, Tokens und Ergebnis pro Modell): 2 GB RAM → Qwen2.5-0.5B, 4 GB oder mehr → Qwen2.5-1.5B (Apache-2.0, das größte mit freier kommerzieller Nutzung getestete; das 3B wurde wegen Nur-Forschung-Lizenz zurückgezogen). Rezept, Profile `tiny`/`frontier` und ehrliche Grenzen: [docs/modelos-pequenos-offline-frontera.md](docs/modelos-pequenos-offline-frontera.md).

## Chase-Ökosystem: welches Repo was tut

| Teil | Was es ist | Link |
|---|---|---|
| **Chase** (dieses Repo) | Der Agent: einziges Go-Binary, Markdown-Gehirn, lokale Hände, Modell nur wenn nötig | [iglm/chase](https://github.com/iglm/chase) · [Schaufenster](https://chase.lucasmateo.cloud) |
| **ChaseOS** | Boot-Schale: heute Alpine-USB, morgen nativer Rust-Kernel; steckt keine Agentenlogik in den Boot | [iglm/chase-os](https://github.com/iglm/chase-os) |
| **lectura-web-universal** | Einzige Go-Abhängigkeit: öffentliche Links ohne Konto und ohne Cookies lesen | [iglm/lectura-web-universal](https://github.com/iglm/lectura-web-universal) |
| **GemBridge** (optional) | Äußere Hand für große Aufträge mit Gemini; Chase ohne ihn vollständig | [docs/gembridge.md](docs/gembridge.md) |
| **Tutorial-Videos** | 30 Videos in Lernreihenfolge mit Übung | [docs/videos-tutoriales.md](docs/videos-tutoriales.md) |
| **Blockchain mit Kriterium** | Signierte Hash-Kette, did:key-Identität, kostenloser Bitcoin-Anker, ERC-8004 und x402; ohne Token und ohne persönliche Daten in der Kette | [docs/blockchain.md](docs/blockchain.md) |

## Lokales Modell ohne von jemandem abzuhängen

Chase **lädt selbst herunter und nutzt** das für deinen RAM passende lokale Modell, mit seinem eigenen per SHA-256 verifizierten Motor: ohne Ollama oder irgendein Programm von Hand zu installieren. Gleich in Terminal, Desktop und Telegram, in natürlicher Sprache:

| Dein RAM | Empfohlenes Modell | Wie |
|---|---|---|
| Weniger als 2 GB | Billige API oder deterministischer 0-Tokens-Modus | `chase setup` |
| 2 GB | Qwen2.5 0.5B (Apache-2.0) | Sage „descárgalo“ oder `chase modelo-local` |
| 4 GB oder mehr | Qwen2.5 1.5B (Apache-2.0) | Sage „descárgalo“ oder `chase modelo-local` |

Detail, optionale Motoren und Grenzen: [docs/modelo-local-segun-hardware.md](docs/modelo-local-segun-hardware.md) · [docs/OFFLINE_AND_MODELS.md](docs/OFFLINE_AND_MODELS.md).

## Frontend, Konnektoren und MCP

`chase desktop` ist die vollständige Oberfläche mit verdrahteten Knöpfen: Hauptchat und parallele Chats, Konnektoren und MCP-Server, die aus der Oberfläche selbst einbezogen werden können, Graph, Notizen und Einstellungen. Anleitung: [docs/desktop-chats.md](docs/desktop-chats.md) · [docs/conectores-mcp-cli.md](docs/conectores-mcp-cli.md).

## Stand und ehrliche Grenzen

Vollständiges und verifizierbares Foto: [docs/ESTADO.md](docs/ESTADO.md) · Architektur: [docs/arquitectura.md](docs/arquitectura.md) · Werkzeuge: [docs/herramientas-locales.md](docs/herramientas-locales.md).

Ohne eigene Themenfilter oder Predigten: jedes Thema fließt zum Modell, das du wählst; die einzigen eigenen Grenzen sind operative (Geheimnisse, Bestätigung für Destruktives/Folgenreiches, Anti-SSRF, keine versteckte Shell) und was Anbieter/Modell ablehnt, wird als seine Entscheidung deklariert, ohne Verkleidung: [docs/sin-filtros-propios.md](docs/sin-filtros-propios.md).

Deklarierte Ausstehende, nicht verkleidet: eigene WhatsApp-Nummer für echten Versand, Sprach-/OCR-Test auf dem echten Telefon des Eigentümers, entworfenes aber nicht gebautes iPhone —es verlangt Mac/Xcode—, mit lokalem Schlüssel signiertes APK —nicht Play Store; Chase hängt von keinem Laden ab— und echte 14-Tage-Ersparnismessung, um die Jahresprognose zu bestätigen. Repo-Beschneidungs-Audit: [docs/auditoria-poda-repo.md](docs/auditoria-poda-repo.md).

## Chase unterstützen

Chase ist kostenlos und quelloffen unter MIT-Lizenz und wird es bleiben. Wenn er dir nützlich ist und du seine Entwicklung unterstützen willst, kannst du über die Kanäle unten freiwillig spenden. Spenden ist keine Voraussetzung, ihn zu nutzen, kauft keine Funktionen oder keinen Support und ändert die Lizenz nicht.

- **Binance Pay ID (Binance-UID):** `73300140`

<details>
<summary>Spende mit Kryptowährungen</summary>

- **USDT (BEP20- / BNB-Smart-Chain-Netzwerk):** `0x21a82b85832c9bd69f09481ade36322aff25d125`
- **BTC (Bitcoin-Netzwerk):** `16QGQmpUQBnkSLtwcQQk8oYvLP9Er6EJQT`
- **TRX (Tron- / TRC20-Netzwerk):** `TT3zts896npdPcZgv8wTtJRQV7TJzSxaxv`

Verifiziere vor dem Senden von Kryptowährungen immer das Netzwerk und die vollständige Adresse in diesem Abschnitt: an das falsche Netzwerk zu senden kann die Mittel verloren gehen lassen. Für USDT nutze nur das oben angegebene BEP20-Netzwerk und für TRX nur das Tron-Netzwerk (TRC20); Mindesteinzahlung von TRX auf Binance: mehr als 0,99 TRX.

</details>

PayPal wird aktiviert, wenn ein bestätigter öffentlicher `paypal.me`-Link existiert; aus Privatsphäre wird keine persönliche Mail veröffentlicht.

---

<div align="center">

**Chase will nicht der Agent sein, der am meisten spricht. Er will der sein, der pro Token am meisten Arbeit macht.**

🐶 *Klein, treu und immer aufmerksam — ohne zu viel auszugeben.*

</div>
