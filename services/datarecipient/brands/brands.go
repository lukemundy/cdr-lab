// Package brands holds the preset brands: the data recipient's brand directories. Each directory in this package is one
// preset, named after it. README.md describes how to add a brand.
package brands

import (
	"embed"
	"fmt"
	"io/fs"
	"slices"
	"strings"
)

//go:embed */*
var presets embed.FS

// Names lists the name of each preset brand, in order.
func Names() []string {
	entries, err := presets.ReadDir(".")
	if err != nil {
		panic(err)
	}

	names := make([]string, 0, len(entries))
	for _, entry := range entries {
		names = append(names, entry.Name())
	}

	return names
}

// Preset returns the preset's brand directory.
func Preset(name string) (fs.FS, error) {
	if !slices.Contains(Names(), name) {
		return nil, fmt.Errorf("%q is not a preset brand: give one of %s", name, strings.Join(Names(), ", "))
	}

	return fs.Sub(presets, name)
}
