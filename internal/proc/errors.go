package proc

import "errors"

// errLsofMissing is returned on POSIX systems without the lsof utility.
var errLsofMissing = errors.New("lsof is required for this operation but was not found on PATH")
