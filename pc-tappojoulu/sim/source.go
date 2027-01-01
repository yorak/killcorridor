package sim

import "embed"

// Source is this package itself, for telling versions of the game apart.
//
//go:embed *.go
var Source embed.FS
