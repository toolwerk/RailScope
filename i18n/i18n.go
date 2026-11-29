// Package i18n holds the translation files of the user interface.
// To add a language, copy en.json to <code>.json (e.g. fr.json), translate the
// values and send a pull request. Users can also drop a file into the i18n
// folder next to RailScope.exe; it overrides or adds to the built-in ones.
package i18n

import "embed"

//go:embed *.json
var Files embed.FS
