// Package refault embeds the lab catalogue, so the runner ships as one binary.
package refault

import "embed"

//go:embed all:labs
var Labs embed.FS
