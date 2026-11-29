# Route data

[Deutsch](README.md) · **English**

Each sub-folder is one route: `route.json` plus one GeoJSON file (WGS84) per layer.

```json
{ "name": "Test Wicklesgreuth-Windsbach", "layers": ["tracks", "roads", "buildings", "platforms", "ponds", "markers", "axis"] }
```

Known layer names: `tracks`, `roads`, `buildings`, `platforms`, `furniture`, `ponds`, `catenary`, `crossings`,
`markers`, `axis`.

- `axis` holds points along each line with the properties `line` (e.g. `"5253"`) and `km` (chainage); the driving
  automation, survey runs and the demo simulator use it.
- `markers` are the stops (line strings along the platform edge, property `name`); they fill the stop lists.

[`tools/export_tsc_route.py`](../tools/export_tsc_route.py) is an example exporter from the author's own route build.
