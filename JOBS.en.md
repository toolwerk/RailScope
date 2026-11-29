# Jobs

[Deutsch](JOBS.md) · **English**

RailScope executes jobs: JSON files placed in `data\jobs\inbox\`. The user interface creates the same files, so any
other program (or an AI assistant with file access) can drive RailScope. Results go to `data\jobs\done\<id>\`:
`job.json` (the job), `result.json` (status, log, screenshots) and the picture files.

```json
{
  "id": "km4-check",
  "title": "Check level crossing at km 4.0",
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
| `drive_to` | `line`, `km`, `speed` (km/h) | drive the train front to the chainage and stop; `line` empty = nearest line; a target on another line is reached via the junction |
| `stop` | | stop driving, apply full brake |
| `wait` | `seconds` | |
| `camera` | `view` | `cab`, `external`, `rear`, `trackside`, `passenger`, `coupling`, `yard`, `free`, `headout` (keys in `config.json` → `camera.views`) |
| `screenshot` | `name`, `screen`, `window`, `size` | capture the simulator window (`screen: true` = whole desktop; `window: "RailScope"` = another window by title, saved as PNG; `size: [w, h]` resizes that window first) |
| `map` | `ui`, `seconds` | set the map view in the RailScope window, then wait (default 4 s for the tiles) – see below |
| `report` | `note` | create a report like the PAUSE key |
| `set` | `control`, `value` | move a control of the loco (names: see “Loco controls” in the UI) |
| `survey` | `line`, `from`, `to`, `every` (m), `speed`, `views` | stop every `every` metres and take a screenshot per view |

`ui` of the `map` step (all fields optional):

```json
{ "view": [49.2983, 10.5785, 17], "base": "by_dop20", "compare": "osm", "ratio": 0.5, "follow": false,
  "layers": { "tracks": true, "platforms": true, "orm": false }, "open": ["drive", "survey"], "stop": "Neuendettelsau" }
```

- `base`/`compare`: `osm`, `by_webkarte`, `by_topo`, `by_dop`, `by_dop20`, `by_dop40`, `by_cir`, `by_hist` (`compare: ""` = off).
- `layers`: route layers (`tracks`, `roads`, `buildings`, …), overlays (`orm`, `labels`, `relief`, `contours`, `landuse`),
  `reports`, `trail`, `shots`, `photos`.
- `open`: panels by prefix (`drive`, `cam`, `survey`, `jobs`, `panel.compare`, `ctl`).
- The same object can be POSTed to `/api/ui`.

[`docs/docs-screenshots.job.json`](docs/docs-screenshots.job.json) is the job that made the pictures of the README.

`result.json`:

```json
{ "id": "km4-check", "status": "done", "step": 6, "steps": 6, "log": ["…"],
  "shots": [ { "name": "cab", "file": "cab.jpg", "view": "", "line": "5253", "km": 3.9212, "lat": 49.29, "lon": 10.76 } ] }
```

`status`: `running`, `done`, `failed` (see `error`), `stopped`.

Notes: the train must be on a line of the loaded route (`routes\<route>\axis.geojson`). The automation does not obey
signals; a safety system of the loco (e.g. PZB) can still stop the train – use free roam or a test scenario without
other traffic. Camera switching sends keys to the simulator window, which comes to the front for that.
