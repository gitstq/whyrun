//go:build !linux && !darwin && !windows

package proc

func newDefaultInspector() Inspector { return &psInspector{platform: "posix/ps+lsof"} }
