// Package refault embeds the lab catalogue, so the runner ships as one binary.
package refault

import "embed"

//go:embed all:labs
var Labs embed.FS

// Interviews holds the material of the rounds that do not belong to one lab.
//
//go:embed interviews
var Interviews embed.FS

// TitleRules say which role, level and region a job ad's title and location
// point to.
//
//go:embed jobs/titles.json
var TitleRules []byte

// Drills holds the short exercises. The all: prefix takes their _files.
//
//go:embed all:drills
var Drills embed.FS
