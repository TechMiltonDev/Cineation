package server

import (
	"embed"
	"io/fs"
)

//go:embed public
var embeddedPublic embed.FS

func publicFS() fs.FS { sub, _ := fs.Sub(embeddedPublic, "public"); return sub }
