//go:build darwin

package proc

func newDefaultInspector() Inspector { return &psInspector{platform: "darwin/ps+lsof"} }
