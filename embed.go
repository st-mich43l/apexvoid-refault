// Package refault embeds the lab catalogue, so the runner ships as one binary.
package refault

import "embed"

//go:embed all:labs
var Labs embed.FS

// Interviews holds the material of the rounds that do not belong to one lab.
//
//go:embed interviews
var Interviews embed.FS
