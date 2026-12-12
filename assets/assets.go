package assets

import "embed"

const URLPrefix = "/assets/"

// Serve from embedded files rather than the filesystem so the binary alone can serve them even in a Lambda container
//
//go:embed style.css js/*.js
var FS embed.FS
