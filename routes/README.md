# Streckendaten

**Deutsch** · [English](README.en.md)

Jeder Unterordner ist eine Strecke: `route.json` und je Ebene eine GeoJSON-Datei (WGS84).

```json
{ "name": "Test Wicklesgreuth-Windsbach", "layers": ["tracks", "roads", "buildings", "platforms", "ponds", "markers", "axis"] }
```

Bekannte Ebenen: `tracks`, `roads`, `buildings`, `platforms`, `furniture`, `ponds`, `catenary`, `crossings`, `markers`,
`axis`.

- `axis` enthält Punkte entlang jeder Strecke mit den Eigenschaften `line` (z. B. `"5253"`) und `km` (Kilometrierung);
  Fahrautomatik, Prüffahrt und der Demo-Simulator brauchen sie.
- `markers` sind die Haltepunkte (Linien entlang der Bahnsteigkante, Eigenschaft `name`); sie füllen die Halt-Listen.

[`tools/export_tsc_route.py`](../tools/export_tsc_route.py) ist ein Beispiel-Exporter aus dem Streckenbau des Autors.
