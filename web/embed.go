package web

import (
	"embed"
	"io/fs"
)

// The frontend must be built before compiling the production binary.
//
//go:embed all:dist
var assets embed.FS

func Assets() fs.FS {
	f, err := fs.Sub(assets, "dist")
	if err != nil {
		panic(err)
	}
	return f
}
