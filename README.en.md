# RailScope

[![Windows 10/11](https://img.shields.io/badge/Windows-10%2F11-0078D6?logo=windows&logoColor=white)](#requirements)
[![Go 1.24](https://img.shields.io/badge/Go-1.24-00ADD8?logo=go&logoColor=white)](go.mod)
[![Train Simulator Classic](https://img.shields.io/badge/Train%20Simulator-Classic-8B0000)](#simulators)
[![CI](https://github.com/toolwerk/RailScope/actions/workflows/build.yml/badge.svg)](https://github.com/toolwerk/RailScope/actions/workflows/build.yml)
[![License: GPL-3.0](https://img.shields.io/badge/License-GPL--3.0-blue)](LICENSE)

[Deutsch](README.md) · **English**

![RailScope in Neuendettelsau: OpenStreetMap left, Bavarian DOP20 aerial image right of the compare slider](docs/compare-dop20-station.jpg)

RailScope is a companion for people who build and check routes for train simulators. It runs in its own window next
to the simulator, shows live where the train is, puts official maps and aerial imagery underneath, and can drive the
train to given spots by itself and take screenshots there.

> **Status:** early version (0.2.9). Developed and tested with Train Simulator Classic on Windows 11.

## Features

- **Live map**: position of the train front with direction, driven trail, game time, speed, gradient.
- **Base maps and aerial imagery**: OpenStreetMap, Bavarian web map and topographic map, Bavarian aerial images
  (DOP20 at 20 cm, DOP40, colour infrared, historical images 2004–2025).
- **Overlays**: OpenRailwayMap, hillshade, contour lines, actual land use (ALKIS), labels.
- **Compare slider**: a second map right of the divider – e.g. aerial image against OSM, or today against 2010.
- **Your own route data** as layers: tracks, roads, buildings, platforms, furniture, ponds, catenary masts, level
  crossings, stops, chainage (GeoJSON, see [routes/README.en.md](routes/README.en.md)).
- **Reports**: press PAUSE or SCROLL LOCK in the game (or “Report here”) to store position, game time, loco and a
  screenshot. Add a note, tick it off later – “Drive there” takes the train back to the spot.
- **Driving automation**: pick a stop, enter a km or click on the map – RailScope drives the train front there and
  stops within a metre. If the target is on another line, the train first drives to the junction. Stop always applies
  full brake.
- **Camera & screenshot**: switches the simulator camera and captures only the simulator window.
- **Survey run**: drives along a section, stops every n metres and takes screenshots from the chosen views.
  The pictures appear as points on the map.
- **Jobs**: every action is a JSON file in `data\jobs\inbox`. Other programs – including an AI assistant with file
  access – can drive RailScope this way. See [JOBS.en.md](JOBS.en.md).
- **Your own photos**: JPEGs with GPS (e.g. from a phone) in `data\photos` appear on the map with viewing direction.
- **Bilingual** (German, English); more languages via simple JSON files.
- **Self-update**: if `RailScope.new.exe` lies next to the program, RailScope offers to restart into the new version.

## Pictures

| | |
|---|---|
| ![Driving automation in Neuendettelsau](docs/main.jpg) | ![Ansbach station with all freight tracks on the DOP20 aerial image](docs/ansbach-dop20.jpg) |
| Live map and driving automation: pick a stop, “Drive there” | The route's own tracks on the DOP20 aerial image (Ansbach station) |
| ![Ansbach: OSM with OpenRailwayMap left, aerial image right](docs/ansbach-compare-orm.jpg) | ![OSM against aerial image in Neuendettelsau](docs/compare-dop20-station.jpg) |
| Compare slider with OpenRailwayMap, jobs and results | OpenStreetMap against aerial image |

## Requirements

- Windows 10 or 11 with Microsoft Edge (used for the program window; present on every Windows).
- Train Simulator Classic with the RailDriver interface (`RailWorks\plugins\RailDriver64.dll`, ships with the game).
- Internet access for maps and aerial imagery.

## Install and start

1. Download `RailScope.exe` from the [releases](../../releases).
2. Put it into its own folder inside RailWorks, e.g. `…\steamapps\common\RailWorks\RailScope\`.
3. Double-click it. The program window opens; closing the window quits RailScope.
4. Start Train Simulator Classic (preferably windowed) and load a scenario.

On the first start `config.json` is created next to the exe. Reports are stored in `data\reports\`, jobs in
`data\jobs\`, your photos in `data\photos\`, route data in `routes\<route>\`.

## Driving automation and survey runs – please note

- RailScope moves the loco's throttle and brake through the RailDriver interface. It **does not obey signals and does
  not set points** – best used in free roam or in a dedicated test scenario without other traffic.
- Points are set by the simulator (the dispatcher in a scenario, the G key in free roam).
- The driving automation needs a chainage for the route (`axis.geojson`).
- Many locos have their own “virtual” input levers; RailScope knows the usual names. “Loco controls” lists the controls
  of the current loco; other names can be set in `config.json` under `levers`.

## Simulators

Simulator access is encapsulated (`internal/sim`), more simulators can be added.

| id | Simulator | Interface | State |
|---|---|---|---|
| `tsc` | Train Simulator Classic | `RailWorks\plugins\RailDriver64.dll` | tested |
| `demo` | no game: small driving model on the route | `routes\<route>\axis.geojson` | tested |
| `tsw` | Train Sim World | HTTP API (start the game with `-HTTPAPI`) | experimental, untested |

Choose with `"sim"` in `config.json` or `RailScope.exe -sim demo`.

## More languages

The texts live in [`i18n/`](i18n/). For a new language copy `en.json` to `<code>.json` (e.g. `fr.json`), translate it
and open a pull request – or, to try it out, put the file into an `i18n` folder next to the exe. See
[TRANSLATING.md](TRANSLATING.md).

## Building

Go ≥ 1.24, no other dependencies:

```sh
./build.sh            # creates dist/RailScope.exe (Windows, 64 bit), works on Linux/macOS too
```

## Contributing

Bugs, wishes, translations and more simulators: see [CONTRIBUTING.en.md](CONTRIBUTING.en.md).

## Map data and source licences

- © [OpenStreetMap](https://www.openstreetmap.org/copyright) contributors (ODbL); tiles from openstreetmap.org under
  their [tile usage policy](https://operations.osmfoundation.org/policies/tiles/).
- [OpenRailwayMap](https://www.openrailwaymap.org/) (CC BY-SA).
- Bayerische Vermessungsverwaltung – [www.geodaten.bayern.de](https://geodaten.bayern.de/opengeodata/) (CC BY 4.0):
  web map, topographic map, aerial images, hillshade, contour lines, ALKIS land use.
- [Leaflet](https://leafletjs.com/) (BSD-2-Clause).

RailScope is not affiliated with Dovetail Games. “Train Simulator”, “Train Sim World” and “RailDriver” are trademarks
of their respective owners.

## Licence

GNU General Public License v3.0 or later – see [LICENSE](LICENSE). Copyright © 2026 Frank Neumann-Staude.
