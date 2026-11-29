# Translating RailScope

RailScope speaks German and English. You can add your language without programming: all texts of the user interface
are in one JSON file per language.

## 1. Get the file

- **New language:** copy [`i18n/en.json`](i18n/en.json) and name the copy after your language code, e.g. `fr.json`.
- **Update an existing language:** take `i18n/<code>.json`. Keys that are missing in it are shown in English.

## 2. Translate

- Translate the **values**, keep the **keys** (`"drive.go": "Drive there"` → `"drive.go": "Aller"`).
- Put the name of your language in your language into `"_language"`, e.g. `"Français"`.
- Keep placeholders and technical names as they are: `km`, `km/h`, key names like PAUSE, file names like
  `config.json`, and anything in `{…}`.
- Missing texts are fine – RailScope shows them in English, so a partial translation helps too.
- [`i18n/de.json`](i18n/de.json) is the original; it can help with the meaning.

## 3. Try it

Create a folder `i18n` next to `RailScope.exe` and put your file there. Restart RailScope and choose the language at
the top of the side panel. Files in that folder win over the built-in ones, so you can also correct an existing
translation this way.

## 4. Send it

Open a pull request with the file in `i18n/`, or attach it to an issue.
