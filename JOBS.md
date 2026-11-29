# Jobs / Aufträge

RailScope executes jobs: JSON files placed in `data\jobs\inbox\`. The user interface creates the same files, so any
other program (or an AI assistant with file access) can drive RailScope. Results go to `data\jobs\done\<id>\`:
`job.json` (the job), `result.json` (status, log, screenshots) and the JPEG files.

Aufträge sind JSON-Dateien in `data\jobs\inbox\`. Die Oberfläche legt dieselben Dateien an; jedes andere Programm kann
RailScope so steuern. Ergebnisse: `data\jobs\done\<id>\` mit `job.json`, `result.json` und den Bildern.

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

| op | fields | |
|---|---|---|
| `drive_to` | `line`, `km`, `speed` (km/h) | drive the train front to the chainage and stop; `line` empty = nearest line |
| `stop` | | stop driving, apply the brake |
| `wait` | `seconds` | |
| `camera` | `view` | `cab`, `external`, `rear`, `trackside`, `passenger`, `coupling`, `yard`, `free`, `headout` (keys in `config.json` → `camera.views`) |
| `screenshot` | `name`, `screen` | capture the simulator window (`screen: true` = whole desktop) |
| `report` | `note` | create a report like the PAUSE key |
| `set` | `control`, `value` | move a lever of the loco (names: see "Loco controls" in the UI) |
| `survey` | `line`, `from`, `to`, `every` (m), `speed`, `views` | stop every `every` metres and take a screenshot per view |

`result.json`:

```json
{ "id": "km4-check", "status": "done", "step": 6, "steps": 6, "log": ["…"],
  "shots": [ { "name": "cab", "file": "cab.jpg", "view": "", "line": "5253", "km": 3.9212, "lat": 49.29, "lon": 10.76 } ] }
```

`status`: `running`, `done`, `failed` (see `error`), `stopped`.

Notes: the train must be on a line of the loaded route (`routes\<route>\axis.geojson`). Signals at danger stop the
automation too – use a free-roam session without other trains for surveys. Camera switching sends keys to the
simulator window, which comes to the front for that.
