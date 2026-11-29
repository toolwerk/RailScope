# Mitmachen / Contributing

*[Deutsch](#deutsch) · [English](#english)*

## Deutsch

- **Fehler und Wünsche** bitte als Issue melden – mit Simulator, Lok, Strecke und wenn möglich `data\railscope.log`.
- **Übersetzungen**: `i18n/en.json` nach `i18n/<sprachcode>.json` kopieren (z. B. `fr.json`), die Werte übersetzen,
  die Schlüssel unverändert lassen. Ausprobieren ohne Neubau: Datei in einen Ordner `i18n` neben `RailScope.exe` legen.
  Den Namen der Sprache in ihrer eigenen Sprache unter `"_language"` eintragen.
- **Weitere Simulatoren**: einen Adapter in `internal/sim/<id>` schreiben, der `sim.Simulator` erfüllt
  (`Connect`, `State`, `Controls`, `SetControl`, `Close`) und sich mit `sim.Register` anmeldet.
- **Code**: Go ≥ 1.24, keine Fremdbibliotheken. `go vet ./...` und `go test ./...` vor dem Pull-Request.
  Die Weboberfläche (`internal/server/web`) kommt ohne Build-Schritt aus.

## English

- **Bugs and wishes**: please open an issue – with simulator, loco, route and if possible `data\railscope.log`.
- **Translations**: copy `i18n/en.json` to `i18n/<language code>.json` (e.g. `fr.json`), translate the values and keep
  the keys. To try it without rebuilding, put the file into an `i18n` folder next to `RailScope.exe`. Put the
  language's own name into `"_language"`.
- **More simulators**: write an adapter in `internal/sim/<id>` that implements `sim.Simulator`
  (`Connect`, `State`, `Controls`, `SetControl`, `Close`) and registers itself with `sim.Register`.
- **Code**: Go ≥ 1.24, no third-party libraries. Run `go vet ./...` and `go test ./...` before a pull request.
  The web UI (`internal/server/web`) needs no build step.
