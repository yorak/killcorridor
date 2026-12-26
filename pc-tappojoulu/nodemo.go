//go:build !demo

package main

// The game itself has no bots.
func demoFlags() (n, skip *int) { return new(int), new(int) }
