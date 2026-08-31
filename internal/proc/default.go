package proc

// NewDefaultInspector returns the platform-native inspector for the current OS.
func NewDefaultInspector() Inspector { return newDefaultInspector() }
