//go:build !windows

package main

import "os"

func terminalColor(f *os.File) (bool, func()) {
	info, err := f.Stat()
	term := os.Getenv("TERM")
	return err == nil && info.Mode()&os.ModeCharDevice != 0 && term != "" && term != "dumb", func() {}
}
