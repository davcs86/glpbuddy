// Package catalog is the medication catalogue embedded in the binary (design spec 7.1).
package catalog

import (
	_ "embed"
	"encoding/json"
)

// Entry is one substance and route.
type Entry struct {
	ID          string   `json:"id"`
	GenericName string   `json:"generic_name"`
	Brands      []string `json:"brands"`
	Route       string   `json:"route"`
	Unit        string   `json:"unit"`
}

//go:embed catalog.json
var raw []byte

var entries = mustLoad()

func mustLoad() []Entry {
	var f struct {
		Entries []Entry `json:"entries"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		panic("catalog: " + err.Error())
	}
	return f.Entries
}

// Entries returns the catalogue in its file's order.
func Entries() []Entry { return entries }
