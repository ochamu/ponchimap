// Package firstrun embeds the fictional findings for the offline demo.
package firstrun

import "embed"

//go:embed findings/*.json
var Files embed.FS
