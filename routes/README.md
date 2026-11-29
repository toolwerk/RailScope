# Route data / Streckendaten

Each sub-folder is one route: `route.json` plus one GeoJSON file (WGS84) per layer.

```json
{ "name": "Test Wicklesgreuth-Windsbach", "layers": ["tracks", "roads", "buildings", "platforms", "ponds", "markers", "axis"] }
```

Known layer names: `tracks`, `roads`, `buildings`, `platforms`, `furniture`, `ponds`, `catenary`, `crossings`, `markers`, `axis`.
`axis` holds points along the line with the chainage in metres (property `s`); it is also used by the demo simulator.

Jeder Unterordner ist eine Strecke: `route.json` und je Ebene eine GeoJSON-Datei (WGS84).
`tools/export_tsc_route.py` erzeugt sie aus dem Bauprozess unserer TS-Classic-Strecke.
