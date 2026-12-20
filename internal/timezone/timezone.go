// Package timezone maps timezone names (Europe/London) to the POSIX codes the display device uses.
package timezone

import (
	_ "embed"
	"encoding/json"
)

//go:embed timezones.json
var timezonesJSON []byte

var codes = mustLoad()

func mustLoad() map[string]string {
	var m map[string]string
	if err := json.Unmarshal(timezonesJSON, &m); err != nil {
		panic("load timezones: " + err.Error())
	}
	return m
}

// Code returns the POSIX code of the timezone, ok is false for an unknown timezone
func Code(name string) (code string, ok bool) {
	code, ok = codes[name]
	return code, ok
}
