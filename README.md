# RailScope

*[Deutsch](#deutsch) · [English](#english)*

## Deutsch

RailScope ist ein Begleitprogramm für den Bau und die Prüfung von Strecken in Eisenbahn-Simulatoren.
Es läuft neben dem Simulator und zeigt im Browser:

- eine **Live-Karte** mit der Position der Zugspitze und der gefahrenen Spur,
- **Grundkarten und Luftbilder**: OpenStreetMap, Webkarte und Topographische Karte Bayern,
  Luftbild Bayern (DOP20, DOP40, Colorinfrarot, historische Luftbilder 2004–2025),
- **Ebenen**: OpenRailwayMap, Geländerelief, Höhenlinien, tatsächliche Nutzung (ALKIS),
- die **eigenen Daten der gebauten Strecke** (Gleise, Straßen, Gebäude, Bahnsteige, Teiche, Masten, Haltepunkte …),
- einen **Vergleichsschieber**: rechts der Linie eine zweite Karte, z. B. Luftbild gegen OSM oder heute gegen 2010,
- **Meldungen**: Taste PAUSE oder ROLLEN im Spiel speichert Position, Spielzeit, Lok und ein Bildschirmfoto;
  im Browser kommt eine Notiz dazu.

### Starten

`RailScope.exe` in einen Ordner im RailWorks-Verzeichnis legen (z. B. `RailWorks\RailScope\`) und doppelklicken.
Der Browser öffnet die Karte. Das schwarze Fenster offen lassen – Schließen beendet das Programm.
Train Simulator Classic am besten im Fenstermodus betreiben.

Einstellungen stehen in `config.json` neben der exe (wird beim ersten Start angelegt).
Meldungen und Fotos liegen in `data\reports\`.

### Simulatoren

Der Zugriff auf den Simulator ist gekapselt (`internal/sim`). Vorhanden:

| id | Simulator | Schnittstelle |
|---|---|---|
| `tsc` | Train Simulator Classic | `RailWorks\plugins\RailDriver64.dll` |
| `demo` | ohne Spiel – ein Zug fährt die Strecke ab | `routes\<strecke>\axis.geojson` |

Geplant: `tsw` (Train Sim World über die HTTP-API).

### Sprachen

Die Oberfläche ist zweisprachig (Deutsch, Englisch). Übersetzungen liegen in [`i18n/`](i18n/).
Weitere Sprache: `en.json` nach `<code>.json` kopieren, übersetzen, Pull-Request schicken – oder die Datei
einfach in einen Ordner `i18n` neben der exe legen.

### Bauen

Go ≥ 1.24, keine weiteren Abhängigkeiten: `./build.sh` erzeugt `dist/RailScope.exe`.

## English

RailScope is a companion for building and checking routes in train simulators. It runs next to the simulator and shows
in the browser a live map (train front and driven trail), base maps and Bavarian aerial imagery (DOP20/DOP40, colour
infrared, historical 2004–2025), overlays (OpenRailwayMap, relief, contour lines, ALKIS land use), the route's own data
(tracks, roads, buildings, platforms, ponds, masts, station markers, …), a compare slider, and reports: press PAUSE or
SCROLL LOCK in the game to store position, game time, loco and a screenshot, then add a note in the browser.

Put `RailScope.exe` into a folder inside RailWorks (e.g. `RailWorks\RailScope\`) and double-click it.
Settings: `config.json`; reports: `data\reports\`.

Simulator access is encapsulated in `internal/sim`; adapters: `tsc` (Train Simulator Classic via RailDriver64.dll) and
`demo`. Planned: `tsw` (Train Sim World HTTP API).

The UI is bilingual (German, English). To add a language copy `i18n/en.json` to `i18n/<code>.json`, translate it and
open a pull request – or drop the file into an `i18n` folder next to the exe.

Build: Go ≥ 1.24, no dependencies – `./build.sh` creates `dist/RailScope.exe`.

Map data: © OpenStreetMap contributors, OpenRailwayMap, Bayerische Vermessungsverwaltung – www.geodaten.bayern.de (CC BY 4.0).
