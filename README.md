# RailScope

[![Windows 10/11](https://img.shields.io/badge/Windows-10%2F11-0078D6?logo=windows&logoColor=white)](#voraussetzungen)
[![Go 1.24](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](go.mod)
[![Train Simulator Classic](https://img.shields.io/badge/Train%20Simulator-Classic-8B0000)](#simulatoren)
[![CI](https://github.com/toolwerk/RailScope/actions/workflows/build.yml/badge.svg)](https://github.com/toolwerk/RailScope/actions/workflows/build.yml)
[![Lizenz: GPL-3.0](https://img.shields.io/badge/Lizenz-GPL--3.0-blue)](LICENSE)

**Deutsch** · [English](README.en.md)

![RailScope in Neuendettelsau: OpenStreetMap links, Luftbild Bayern DOP20 rechts vom Vergleichsschieber](docs/compare-dop20-station.jpg)

RailScope ist ein Begleitprogramm für alle, die Strecken für Eisenbahn-Simulatoren bauen und prüfen.
Es läuft in einem eigenen Fenster neben dem Simulator, zeigt live, wo der Zug gerade fährt, legt amtliche Karten und
Luftbilder darunter und kann den Zug selbstständig an bestimmte Stellen fahren und dort Bildschirmfotos machen.

> **Status:** frühe Version (0.2.9). Entwickelt und getestet mit Train Simulator Classic unter Windows 11.

## Funktionen

- **Live-Karte**: Position der Zugspitze mit Fahrtrichtung, gefahrene Spur, Spielzeit, Geschwindigkeit, Steigung.
- **Grundkarten und Luftbilder**: OpenStreetMap, Webkarte und Topographische Karte Bayern, Luftbild Bayern
  (DOP20 mit 20 cm, DOP40, Colorinfrarot, historische Luftbilder 2004–2025).
- **Zusatzebenen**: OpenRailwayMap, Geländerelief, Höhenlinien, tatsächliche Nutzung (ALKIS), Beschriftung.
- **Vergleichsschieber**: rechts von der Linie eine zweite Karte – z. B. Luftbild gegen OSM oder heute gegen 2010.
- **Daten der eigenen Strecke** als Ebenen: Gleise, Straßen, Gebäude, Bahnsteige, Ausstattung, Teiche,
  Oberleitungsmasten, Bahnübergänge, Haltepunkte, Kilometrierung (GeoJSON, siehe [routes/README.md](routes/README.md)).
- **Meldungen**: Taste PAUSE oder ROLLEN im Spiel (oder „Meldung hier“) speichert Position, Spielzeit, Lok und ein
  Bildschirmfoto. Notiz dazuschreiben, später abhaken – mit „Hinfahren“ fährt der Zug wieder an die Stelle.
- **Fahrautomatik**: Haltepunkt auswählen, km eingeben oder auf die Karte klicken – RailScope fährt die Zugspitze
  dorthin und bremst auf den Meter. Liegt das Ziel auf einer anderen Strecke, fährt der Zug erst zum Streckenwechsel.
  Stopp bremst immer voll.
- **Kamera & Bildschirmfoto**: schaltet die Kamera im Simulator um und fotografiert nur das Simulatorfenster.
- **Prüffahrt**: fährt einen Abschnitt ab, hält alle n Meter und macht Fotos aus den gewählten Ansichten.
  Die Fotos erscheinen als Punkte auf der Karte.
- **Aufträge**: Jede Aktion ist eine JSON-Datei in `data\jobs\inbox`. Andere Programme – auch ein KI-Assistent mit
  Dateizugriff – können RailScope so steuern. Siehe [JOBS.md](JOBS.md).
- **Eigene Fotos**: JPEGs mit GPS (z. B. vom Handy) in `data\photos` erscheinen mit Blickrichtung auf der Karte.
- **Zweisprachig** (Deutsch, Englisch), weitere Sprachen über einfache JSON-Dateien.
- **Selbst-Update**: liegt `RailScope.new.exe` neben dem Programm, bietet RailScope den Neustart in die neue Version an.

## Bilder

| | |
|---|---|
| ![Fahrautomatik in Neuendettelsau](docs/main.jpg) | ![Bahnhof Ansbach mit allen Gütergleisen auf dem Luftbild DOP20](docs/ansbach-dop20.jpg) |
| Live-Karte und Fahrautomatik: Halt wählen, „Hinfahren“ | Gleise der eigenen Strecke über dem Luftbild DOP20 (Bahnhof Ansbach) |
| ![Ansbach: OSM mit OpenRailwayMap links, Luftbild rechts](docs/ansbach-compare-orm.jpg) | ![Vergleich OSM gegen Luftbild in Neuendettelsau](docs/compare-dop20-station.jpg) |
| Vergleichsschieber mit OpenRailwayMap, Aufträge und Ergebnisse | Vergleich OpenStreetMap gegen Luftbild |

## Voraussetzungen

- Windows 10 oder 11 mit Microsoft Edge (für das Programmfenster, ist auf jedem Windows vorhanden).
- Train Simulator Classic mit RailDriver-Schnittstelle (`RailWorks\plugins\RailDriver64.dll`, gehört zum Spiel).
- Internet für Karten und Luftbilder.

## Installation und Start

1. `RailScope.exe` aus den [Releases](../../releases) laden.
2. In einen eigenen Ordner im RailWorks-Verzeichnis legen, z. B. `…\steamapps\common\RailWorks\RailScope\`.
3. Doppelklick. Das Programmfenster öffnet sich; Schließen des Fensters beendet RailScope.
4. Train Simulator Classic starten (am besten im Fenstermodus) und ein Szenario laden.

Beim ersten Start entsteht `config.json` neben der exe. Meldungen liegen in `data\reports\`, Aufträge in
`data\jobs\`, eigene Fotos in `data\photos\`, Streckendaten in `routes\<strecke>\`.

## Fahrautomatik und Prüffahrt – bitte beachten

- RailScope bedient Fahr- und Bremshebel der Lok über die RailDriver-Schnittstelle. Es beachtet **keine Signale und
  keine Weichen** – am besten in einer freien Fahrt oder einem eigenen Prüf-Szenario ohne anderen Verkehr verwenden.
- Weichen stellt der Simulator (im Szenario der Fahrdienstleiter, in der freien Fahrt die Taste G).
- Für die Fahrautomatik braucht die Strecke eine Kilometrierung (`axis.geojson`).
- Viele Loks haben eigene „virtuelle“ Eingabehebel; RailScope erkennt die üblichen Namen. Unter „Hebel der Lok“
  steht, welche Hebel eine Lok hat; abweichende Namen lassen sich in `config.json` unter `levers` festlegen.

## Simulatoren

Der Zugriff auf den Simulator ist gekapselt (`internal/sim`), weitere Simulatoren lassen sich ergänzen.

| id | Simulator | Schnittstelle | Stand |
|---|---|---|---|
| `tsc` | Train Simulator Classic | `RailWorks\plugins\RailDriver64.dll` | getestet |
| `demo` | ohne Spiel: kleines Fahrmodell auf der Strecke | `routes\<strecke>\axis.geojson` | getestet |
| `tsw` | Train Sim World | HTTP-API (Spiel mit `-HTTPAPI` starten) | experimentell, ungetestet |

Auswahl mit `"sim"` in `config.json` oder `RailScope.exe -sim demo`.

## Weitere Sprachen

Die Texte liegen in [`i18n/`](i18n/). Für eine neue Sprache `en.json` nach `<code>.json` kopieren (z. B. `fr.json`),
übersetzen und einen Pull-Request schicken – oder die Datei zum Ausprobieren in einen Ordner `i18n` neben die exe
legen. Mehr in [TRANSLATING.md](TRANSLATING.md) (englisch).

## Selbst bauen

Go ≥ 1.24, keine weiteren Abhängigkeiten:

```sh
./build.sh            # erzeugt dist/RailScope.exe (Windows, 64 bit), auch unter Linux/macOS
```

## Mitmachen

Fehler, Wünsche, Übersetzungen und weitere Simulatoren: siehe [CONTRIBUTING.md](CONTRIBUTING.md).

## Kartendaten und Lizenzen der Quellen

- © [OpenStreetMap](https://www.openstreetmap.org/copyright)-Mitwirkende (ODbL); Kacheln von openstreetmap.org
  nach deren [Nutzungsregeln](https://operations.osmfoundation.org/policies/tiles/).
- [OpenRailwayMap](https://www.openrailwaymap.org/) (CC BY-SA).
- Bayerische Vermessungsverwaltung – [www.geodaten.bayern.de](https://geodaten.bayern.de/opengeodata/) (CC BY 4.0):
  Webkarte, Topographische Karte, Luftbilder, Relief, Höhenlinien, ALKIS-Nutzung.
- [Leaflet](https://leafletjs.com/) (BSD-2-Clause).

RailScope steht in keiner Verbindung zu Dovetail Games. „Train Simulator“, „Train Sim World“ und „RailDriver“ sind
Marken ihrer jeweiligen Inhaber.

## Lizenz

GNU General Public License v3.0 oder später – siehe [LICENSE](LICENSE). Copyright © 2026 Frank Neumann-Staude.
