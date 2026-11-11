//go:build embedspa

package webui

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var dist embed.FS

// FS devolve o build da SPA.
func FS() fs.FS {
	sub, err := fs.Sub(dist, "dist")
	if err != nil {
		panic(err) // "dist" existe: sem ele a compilação com embedspa falha antes
	}
	return sub
}
