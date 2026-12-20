// Package config embeds the shipped configuration tables, so that the
// application has one copy of each.
package config

import _ "embed"

// FilenameTitleMapping is config/filename-title-mapping.json.
//
//go:embed filename-title-mapping.json
var FilenameTitleMapping []byte

// JournalAbbreviations is config/journal-abbreviations.json.
//
//go:embed journal-abbreviations.json
var JournalAbbreviations []byte
