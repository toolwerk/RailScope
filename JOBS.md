# Aufträge

**Deutsch** · [English](JOBS.en.md)

RailScope führt Aufträge aus: JSON-Dateien im Ordner `data\jobs\inbox\`. Die Oberfläche legt dieselben Dateien an,
deshalb kann jedes andere Programm – auch ein KI-Assistent mit Dateizugriff – RailScope so steuern. Die Ergebnisse
landen in `data\jobs\done\<id>\`: `job.json` (der Auftrag), `result.json` (Status, Protokoll, Bilder) und die Bilddateien.

```json
{
  "id": "km4-check",
  "title": "Bahnübergang km 4,0 prüfen",
  "steps": [
    { "op": "drive_to", "line": "5253", "km": 3.95, "speed": 40 },
    { "op": "camera", "view": "cab" },
    { "op": "screenshot", "name": "cab" },
    { "op": "camera", "view": "trackside" },
    { "op": "screenshot", "name": "trackside" },
    { "op": "camera", "view": "cab" }
  ]
}
```

| op | Felder | |
|---|---|---|
| `drive_to` | `line`, `km`, `speed` (km/h) | Zugspitze zum Kilometer fahren und anhalten; `line` leer = nächste Strecke; ein Ziel auf einer anderen Strecke wird über den Streckenwechsel erreicht |
| `stop` | | Fahrt beenden, voll bremsen |
| `wait` | `seconds` | warten |
| `camera` | `view` | `cab`, `external`, `rear`, `trackside`, `passenger`, `coupling`, `yard`, `free`, `headout` (Tasten in `config.json` → `camera.views`) |
| `screenshot` | `name`, `screen`, `window`, `size` | Simulatorfenster fotografieren (`screen: true` = ganzer Bildschirm; `window: "RailScope"` = anderes Fenster nach Titel, als PNG; `size: [b, h]` ändert vorher dessen Größe) |
| `map` | `ui`, `seconds` | Kartenansicht im RailScope-Fenster setzen, dann warten (Standard 4 s für die Kacheln) – siehe unten |
| `report` | `note` | Meldung anlegen wie mit der PAUSE-Taste |
| `set` | `control`, `value` | Hebel der Lok stellen (Namen: „Hebel der Lok“ in der Oberfläche) |
| `survey` | `line`, `from`, `to`, `every` (m), `speed`, `views` | alle `every` Meter halten und je Ansicht ein Bild machen |

`ui` des `map`-Schritts (alle Felder freiwillig):

```json
{ "view": [49.2983, 10.5785, 17], "base": "by_dop20", "compare": "osm", "ratio": 0.5, "follow": false,
  "layers": { "tracks": true, "platforms": true, "orm": false }, "open": ["drive", "survey"], "stop": "Neuendettelsau" }
```

- `base`/`compare`: `osm`, `by_webkarte`, `by_topo`, `by_dop`, `by_dop20`, `by_dop40`, `by_cir`, `by_hist` (`compare: ""` = aus).
- `layers`: Ebenen der Strecke (`tracks`, `roads`, `buildings`, …), Zusatzebenen (`orm`, `labels`, `relief`, `contours`,
  `landuse`), `reports`, `trail`, `shots`, `photos`.
- `open`: Bereiche der Seitenleiste nach Anfang (`drive`, `cam`, `survey`, `jobs`, `panel.compare`, `ctl`).
- Dasselbe Objekt lässt sich per POST an `/api/ui` schicken.

[`docs/docs-screenshots.job.json`](docs/docs-screenshots.job.json) ist der Auftrag, der die Bilder der README gemacht hat.

`result.json`:

```json
{ "id": "km4-check", "status": "done", "step": 6, "steps": 6, "log": ["…"],
  "shots": [ { "name": "cab", "file": "cab.jpg", "view": "", "line": "5253", "km": 3.9212, "lat": 49.29, "lon": 10.76 } ] }
```

`status`: `running`, `done`, `failed` (siehe `error`), `stopped`.

Hinweise: Der Zug muss auf einer Strecke der geladenen Streckendaten stehen (`routes\<strecke>\axis.geojson`). Die
Fahrautomatik beachtet keine Signale; eine Zugbeeinflussung der Lok (z. B. PZB) kann den Zug trotzdem anhalten – am
besten in der freien Fahrt oder einem Prüf-Szenario ohne anderen Verkehr. Zum Umschalten der Kamera schickt RailScope
Tasten an das Simulatorfenster, das dafür nach vorn kommt.
