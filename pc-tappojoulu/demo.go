//go:build demo

package main

import "flag"

// Bots play in development builds only: go run -tags demo . -demo 4
func demoFlags() (n, skip *int) {
	return flag.Int("demo", 0, "let `n` bots play (1-6)"),
		flag.Int("skip", 0, "with -demo: fast-forward `s` seconds before showing anything")
}
