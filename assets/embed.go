package assets

import (
	"embed"
	"io/fs"
)

//go:embed css js fonts
var embedded embed.FS

// PublicFS returns the embedded static assets filesystem.
func PublicFS() fs.FS {
	return embedded
}
