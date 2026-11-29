# Mitmachen

**Deutsch** · [English](CONTRIBUTING.en.md)

- **Fehler und Wünsche:** bitte als Issue melden – mit Simulator, Lok, Strecke und wenn möglich `data\railscope.log`.
- **Übersetzungen:** siehe [TRANSLATING.md](TRANSLATING.md).
- **Weitere Simulatoren:** einen Adapter in `internal/sim/<id>` schreiben, der `sim.Simulator` erfüllt
  (`Connect`, `State`, `Controls`, `SetControl`, `Close`) und sich mit `sim.Register` anmeldet.
- **Streckendaten:** das Format steht in [routes/README.md](routes/README.md).
- **Code:** Go ≥ 1.24, keine Fremdbibliotheken. Vor dem Pull-Request `go vet ./...` und `go test ./...`.
  Die Weboberfläche (`internal/server/web`) kommt ohne Build-Schritt aus.
