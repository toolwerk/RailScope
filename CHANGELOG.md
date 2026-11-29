# Changelog

Alle nennenswerten Änderungen an RailScope. Format nach [Keep a Changelog](https://keepachangelog.com/de/1.1.0/),
Versionen nach [SemVer](https://semver.org/lang/de/).

## [0.2.9] – 2026-11-29

### Hinzugefügt

- Haltepunkte der Strecke als Ziele: „Halt“ in der Fahrautomatik, „von Halt“ und „bis Halt“ in der Prüffahrt. Die Lok
  hält 10 m vor dem Bahnsteigende in Fahrtrichtung.
- Ziel auf einer anderen Strecke: Die Fahrautomatik fährt erst zum Streckenwechsel, wechselt bei Bedarf die Richtung und
  fährt dann weiter.
- Meldungen haben „Hinfahren“: Der Zug fährt zurück an die Stelle der Meldung.
- Aufträge setzen die Kartenansicht (`map`, auch `POST /api/ui`) und fotografieren andere Fenster (`screenshot` mit
  `window` und `size`). Damit sind die Bilder der README entstanden.
- Selbst-Update: Liegt `RailScope.new.exe` neben dem Programm, bietet RailScope den Neustart in die neue Version an.
  Startet man RailScope, während noch eine ältere Instanz läuft, übernimmt die neue.
- Lizenz GPL-3.0, README auf Deutsch und Englisch, Anleitung zum Übersetzen, automatischer Build mit Release.

### Geändert

- Loks mit virtuellen Eingabehebeln (z. B. DB BR 648) werden richtig gefahren; beim Bremsen wirkt zusätzlich die
  Druckluftbremse.
- Fehler der Fahrautomatik stehen rot direkt unter „Hinfahren“ und „Prüffahrt starten“, mit den Werten der Hebel.
- Die Karte folgt dem Zug wieder, sobald die Fahrautomatik startet.

### Behoben

- Stopp bremst immer voll, auch wenn gerade keine Fahrt läuft; jeder Fehler während einer Fahrt bremst den Zug.
- Die Karte blieb stehen, solange ein Auftrag lief.
- Fensterfotos zeigten Fenster, die über RailScope lagen.

## [0.2.0] – 2026-11-29

### Hinzugefügt

- Eigenes Programmfenster, Oberfläche auf Deutsch und Englisch.
- Karten und Luftbilder Bayern, Vergleichsschieber, Ebenen der eigenen Strecke.
- Meldungen mit Bildschirmfoto, Fahrautomatik, Kamera und Bildschirmfoto, Prüffahrt, Aufträge, eigene Fotos mit GPS.

[0.2.9]: https://github.com/toolwerk/RailScope/releases/tag/v0.2.9
