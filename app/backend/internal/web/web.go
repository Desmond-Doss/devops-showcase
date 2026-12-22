// Package web embeds the built frontend. The container build fills dist/.
package web

import (
	"embed"
	"io/fs"
	"net/http"
)

//go:embed all:dist
var files embed.FS

// Handler serves the single-page app.
func Handler() http.Handler {
	dist, err := fs.Sub(files, "dist")
	if err != nil {
		panic(err) // impossible: dist is embedded at compile time
	}
	return http.FileServerFS(dist)
}
