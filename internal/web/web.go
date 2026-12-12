// Package web embeds the single-page frontend (HTML, JavaScript, CSS) in the
// binary.
package web

import (
	"embed"
	"io/fs"
)

//go:embed static
var staticFiles embed.FS

// Files returns the frontend files, rooted at static/.
func Files() fs.FS {
	sub, err := fs.Sub(staticFiles, "static")
	if err != nil {
		panic(err) // static/ is embedded at build time, so this can't happen
	}
	return sub
}
