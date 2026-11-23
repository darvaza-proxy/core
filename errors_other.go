//go:build !(unix || js || wasip1 || windows)

package core

// isShortageCode reports false, as core has no list of the codes system
// calls give for a shortage on this platform.
func isShortageCode(error) bool { return false }

// isTemporaryAcceptCode reports false, as core has no list of accept's
// codes for this platform.
func isTemporaryAcceptCode(error) bool { return false }
