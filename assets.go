//go:build !compressed

package asueditor

import "embed"

//go:embed public languages config.example.toml COPYRIGHT.md docs/usage.md docs/ChangeLog licenses
var assets embed.FS

// Assets returns the embedded browser application and release documents.
func Assets() embed.FS { return assets }
