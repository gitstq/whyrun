package main

import (
	"fmt"
	"os"
)

// ANSI attributes, emitted only when stdout is a terminal and NO_COLOR is unset.
const (
	ansiReset = "\033[0m"
	ansiBold  = "\033[1m"
	ansiDim   = "\033[2m"
	ansiCyan  = "\033[36m"
	ansiYel   = "\033[33m"
)

var colorEnabled = func() bool {
	if _, ok := os.LookupEnv("NO_COLOR"); ok {
		return false
	}
	fi, err := os.Stdout.Stat()
	if err != nil {
		return false
	}
	return fi.Mode()&os.ModeCharDevice != 0
}()

func paint(attr, s string) string {
	if !colorEnabled {
		return s
	}
	return attr + s + ansiReset
}

func bold(s string) string   { return paint(ansiBold, s) }
func dim(s string) string    { return paint(ansiDim, s) }
func yellow(s string) string { return paint(ansiYel, s) }

// cyan formats with fmt.Sprintf then paints the result cyan.
func cyan(format string, a ...any) string {
	return paint(ansiCyan, fmt.Sprintf(format, a...))
}
