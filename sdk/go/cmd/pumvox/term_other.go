//go:build !(darwin || linux || freebsd || netbsd || openbsd || dragonfly)

package main

import "os"

// columns is 0 where the terminal's width cannot be read, so the film falls back to 70 cells as the TS CLI does
// without a terminal.
func columns(*os.File) int { return 0 }
