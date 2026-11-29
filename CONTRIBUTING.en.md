# Contributing

[Deutsch](CONTRIBUTING.md) · **English**

- **Bugs and wishes:** please open an issue – with simulator, loco, route and, if possible, `data\railscope.log`.
- **Translations:** see [TRANSLATING.md](TRANSLATING.md).
- **More simulators:** write an adapter in `internal/sim/<id>` that implements `sim.Simulator`
  (`Connect`, `State`, `Controls`, `SetControl`, `Close`) and registers itself with `sim.Register`.
- **Route data:** the format is described in [routes/README.en.md](routes/README.en.md).
- **Code:** Go ≥ 1.24, no third-party libraries. Run `go vet ./...` and `go test ./...` before a pull request.
  The web UI (`internal/server/web`) needs no build step.
