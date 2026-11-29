# Changelog

## 0.2.7 – 2026-11-29
- Jobs can set the map view (`map`, also `POST /api/ui`) and photograph other windows (`screenshot` with `window`, `size`).
- Starting RailScope while an update waits replaces an older instance that is still running.
- Fixed: the map stopped following the train while a job was running.
- Stop always applies full brake; every error during a drive brakes the train.
- Driving automation reaches stops on another line via the junction.
- Stops (platform markers of the route) as targets for the driving automation and survey runs.
- Locos with virtual input levers (e.g. DB BR 648) are driven correctly; clearer error messages.
- Reports have a “Drive there” button; self-update via `RailScope.new.exe`.

## 0.2.0
- Own program window (Edge app mode), bilingual UI (de/en), Bavarian maps and aerial imagery, compare slider,
  route layers, reports, driving automation, camera and screenshots, survey runs, jobs, own GPS photos.
