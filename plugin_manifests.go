package asueditor

import "embed"

// PluginManifests keeps command declarations available in development builds.
//
//go:embed plugins/*/plugin.json
var PluginManifests embed.FS
