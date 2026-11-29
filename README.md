# RailScope

*[Deutsch](#deutsch) · [English](#english)*

![RailScope in Neuendettelsau: OpenStreetMap links, Luftbild Bayern DOP20 rechts vom Vergleichsschieber / OpenStreetMap left, Bavarian DOP20 aerial image right of the compare slider](docs/compare-dop20-station.jpg)

---

## Deutsch

RailScope ist ein Begleitprogramm für alle, die Strecken für Eisenbahn-Simulatoren bauen und prüfen.
Es läuft in einem eigenen Fenster neben dem Simulator, zeigt live, wo der Zug gerade fährt, legt amtliche Karten und
Luftbilder darunter und kann den Zug selbstständig an bestimmte Stellen fahren und dort Bildschirmfotos machen.

> **Status:** frühe Version (0.2.9). Entwickelt und getestet mit Train Simulator Classic unter Windows 11.

### Funktionen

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

### Bilder

| | |
|---|---|
| ![Fahrautomatik in Neuendettelsau](docs/main.jpg) | ![Bahnhof Ansbach mit allen Gütergleisen auf dem Luftbild DOP20](docs/ansbach-dop20.jpg) |
| Live-Karte und Fahrautomatik: Halt wählen, „Hinfahren“ | Gleise der eigenen Strecke über dem Luftbild DOP20 (Bahnhof Ansbach) |
| ![Ansbach: OSM mit OpenRailwayMap links, Luftbild rechts](docs/ansbach-compare-orm.jpg) | ![Vergleich OSM gegen Luftbild in Neuendettelsau](docs/compare-dop20-station.jpg) |
| Vergleichsschieber mit OpenRailwayMap, Aufträge und Ergebnisse | Vergleich OpenStreetMap gegen Luftbild |

### Voraussetzungen

- Windows 10 oder 11 mit Microsoft Edge (für das Programmfenster, ist auf jedem Windows vorhanden).
- Train Simulator Classic mit RailDriver-Schnittstelle (`RailWorks\plugins\RailDriver64.dll`, gehört zum Spiel).
- Internet für Karten und Luftbilder.

### Installation und Start

1. `RailScope.exe` aus den [Releases](../../releases) laden.
2. In einen eigenen Ordner im RailWorks-Verzeichnis legen, z. B. `…\steamapps\common\RailWorks\RailScope\`.
3. Doppelklick. Das Programmfenster öffnet sich; Schließen des Fensters beendet RailScope.
4. Train Simulator Classic starten (am besten im Fenstermodus) und ein Szenario laden.

Beim ersten Start entsteht `config.json` neben der exe. Meldungen liegen in `data\reports\`, Aufträge in
`data\jobs\`, eigene Fotos in `data\photos\`, Streckendaten in `routes\<strecke>\`.

### Fahrautomatik und Prüffahrt – bitte beachten

- RailScope bedient Fahr- und Bremshebel der Lok über die RailDriver-Schnittstelle. Es beachtet **keine Signale und
  keine Weichen** – am besten in einer freien Fahrt oder einem eigenen Prüf-Szenario ohne anderen Verkehr verwenden.
- Weichen stellt der Simulator (im Szenario der Fahrdienstleiter, in der freien Fahrt die Taste G).
- Für die Fahrautomatik braucht die Strecke eine Kilometrierung (`axis.geojson`).
- Viele Loks haben eigene „virtuelle“ Eingabehebel; RailScope erkennt die üblichen Namen. Unter „Hebel der Lok“
  steht, welche Hebel eine Lok hat; abweichende Namen lassen sich in `config.json` unter `levers` festlegen.

### Simulatoren

Der Zugriff auf den Simulator ist gekapselt (`internal/sim`), weitere Simulatoren lassen sich ergänzen.

| id | Simulator | Schnittstelle | Stand |
|---|---|---|---|
| `tsc` | Train Simulator Classic | `RailWorks\plugins\RailDriver64.dll` | getestet |
| `demo` | ohne Spiel: kleines Fahrmodell auf der Strecke | `routes\<strecke>\axis.geojson` | getestet |
| `tsw` | Train Sim World | HTTP-API (Spiel mit `-HTTPAPI` starten) | experimentell, ungetestet |

Auswahl mit `"sim"` in `config.json` oder `RailScope.exe -sim demo`.

### Weitere Sprachen

Die Texte liegen in [`i18n/`](i18n/). Für eine neue Sprache `en.json` nach `<code>.json` kopieren (z. B. `fr.json`),
übersetzen und einen Pull-Request schicken – oder die Datei zum Ausprobieren in einen Ordner `i18n` neben die exe
legen. Mehr in [CONTRIBUTING.md](CONTRIBUTING.md).

### Selbst bauen

Go ≥ 1.24, keine weiteren Abhängigkeiten:

```sh
./build.sh            # erzeugt dist/RailScope.exe (Windows, 64 bit), auch unter Linux/macOS
```

### Kartendaten und Lizenzen der Quellen

- © [OpenStreetMap](https://www.openstreetmap.org/copyright)-Mitwirkende (ODbL); Kacheln von openstreetmap.org
  nach deren [Nutzungsregeln](https://operations.osmfoundation.org/policies/tiles/).
- [OpenRailwayMap](https://www.openrailwaymap.org/) (CC BY-SA).
- Bayerische Vermessungsverwaltung – [www.geodaten.bayern.de](https://geodaten.bayern.de/opengeodata/) (CC BY 4.0):
  Webkarte, Topographische Karte, Luftbilder, Relief, Höhenlinien, ALKIS-Nutzung.
- [Leaflet](https://leafletjs.com/) (BSD-2-Clause).

RailScope steht in keiner Verbindung zu Dovetail Games. „Train Simulator“, „Train Sim World“ und „RailDriver“ sind
Marken ihrer jeweiligen Inhaber.

### Lizenz

GNU General Public License v3.0 oder später – siehe [LICENSE](LICENSE). Copyright © 2026 Frank Neumann-Staude.

---

## English

RailScope is a companion for people who build and check routes for train simulators. It runs in its own window next
to the simulator, shows live where the train is, puts official maps and aerial imagery underneath, and can drive the
train to given spots by itself and take screenshots there.

> **Status:** early version (0.2.9). Developed and tested with Train Simulator Classic on Windows 11.

### Features

- **Live map**: position of the train front with direction, driven trail, game time, speed, gradient.
- **Base maps and aerial imagery**: OpenStreetMap, Bavarian web map and topographic map, Bavarian aerial images
  (DOP20 at 20 cm, DOP40, colour infrared, historical images 2004–2025).
- **Overlays**: OpenRailwayMap, hillshade, contour lines, actual land use (ALKIS), labels.
- **Compare slider**: a second map right of the divider – e.g. aerial image against OSM, or today against 2010.
- **Your own route data** as layers: tracks, roads, buildings, platforms, furniture, ponds, catenary masts, level
  crossings, stops, chainage (GeoJSON, see [routes/README.md](routes/README.md)).
- **Reports**: press PAUSE or SCROLL LOCK in the game (or “Report here”) to store position, game time, loco and a
  screenshot. Add a note, tick it off later – “Drive there” takes the train back to the spot.
- **Driving automation**: pick a stop, enter a km or click on the map – RailScope drives the train front there and
  stops within a metre. If the target is on another line, the train first drives to the junction. Stop always applies
  full brake.
- **Camera & screenshot**: switches the simulator camera and captures only the simulator window.
- **Survey run**: drives along a section, stops every n metres and takes screenshots from the chosen views.
  The pictures appear as points on the map.
- **Jobs**: every action is a JSON file in `data\jobs\inbox`. Other programs – including an AI assistant with file
  access – can drive RailScope this way. See [JOBS.md](JOBS.md).
- **Your own photos**: JPEGs with GPS (e.g. from a phone) in `data\photos` appear on the map with viewing direction.
- **Bilingual** (German, English); more languages via simple JSON files.
- **Self-update**: if `RailScope.new.exe` lies next to the program, RailScope offers to restart into the new version.

### Pictures

| | |
|---|---|
| ![Driving automation in Neuendettelsau](docs/main.jpg) | ![Ansbach station with all freight tracks on the DOP20 aerial image](docs/ansbach-dop20.jpg) |
| Live map and driving automation: pick a stop, “Drive there” | The route's own tracks on the DOP20 aerial image (Ansbach station) |
| ![Ansbach: OSM with OpenRailwayMap left, aerial image right](docs/ansbach-compare-orm.jpg) | ![OSM against aerial image in Neuendettelsau](docs/compare-dop20-station.jpg) |
| Compare slider with OpenRailwayMap, jobs and results | OpenStreetMap against aerial image |

### Requirements

- Windows 10 or 11 with Microsoft Edge (used for the program window; present on every Windows).
- Train Simulator Classic with the RailDriver interface (`RailWorks\plugins\RailDriver64.dll`, ships with the game).
- Internet access for maps and aerial imagery.

### Install and start

1. Download `RailScope.exe` from the [releases](../../releases).
2. Put it into its own folder inside RailWorks, e.g. `…\steamapps\common\RailWorks\RailScope\`.
3. Double-click it. The program window opens; closing the window quits RailScope.
4. Start Train Simulator Classic (preferably windowed) and load a scenario.

On the first start `config.json` is created next to the exe. Reports are stored in `data\reports\`, jobs in
`data\jobs\`, your photos in `data\photos\`, route data in `routes\<route>\`.

### Driving automation and survey runs – please note

- RailScope moves the loco's throttle and brake through the RailDriver interface. It **does not obey signals and does
  not set points** – best used in free roam or in a dedicated test scenario without other traffic.
- Points are set by the simulator (the dispatcher in a scenario, the G key in free roam).
- The driving automation needs a chainage for the route (`axis.geojson`).
- Many locos have their own “virtual” input levers; RailScope knows the usual names. “Loco controls” lists the controls
  of the current loco; other names can be set in `config.json` under `levers`.

### Simulators

Simulator access is encapsulated (`internal/sim`), more simulators can be added.

| id | Simulator | Interface | State |
|---|---|---|---|
| `tsc` | Train Simulator Classic | `RailWorks\plugins\RailDriver64.dll` | tested |
| `demo` | no game: small driving model on the route | `routes\<route>\axis.geojson` | tested |
| `tsw` | Train Sim World | HTTP API (start the game with `-HTTPAPI`) | experimental, untested |

Choose with `"sim"` in `config.json` or `RailScope.exe -sim demo`.

### More languages

The texts live in [`i18n/`](i18n/). For a new language copy `en.json` to `<code>.json` (e.g. `fr.json`), translate it
and open a pull request – or, to try it out, put the file into an `i18n` folder next to the exe. See
[CONTRIBUTING.md](CONTRIBUTING.md).

### Building

Go ≥ 1.24, no other dependencies:

```sh
./build.sh            # creates dist/RailScope.exe (Windows, 64 bit), works on Linux/macOS too
```

### Map data and source licences

- © [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors (ODbL); tiles from openstreetmap.org under
  their [tile usage policy](https://operations.osmfoundation.org/policies/tiles/).
- [OpenRailwayMap](https://www.openrailwaymap.org/) (CC BY-SA).
- Bayerische Vermessungsverwaltung – [www.geodaten.bayern.de](https://geodaten.bayern.de/opengeodata/) (CC BY 4.0):
  web map, topographic map, aerial images, hillshade, contour lines, ALKIS land use.
- [Leaflet](https://leafletjs.com/) (BSD-2-Clause).

RailScope is not affiliated with Dovetail Games. “Train Simulator”, “Train Sim World” and “RailDriver” are trademarks
of their respective owners.

### Licence

GNU General Public License v3.0 or later – see [LICENSE](LICENSE). Copyright © 2026 Frank Neumann-Staude.
