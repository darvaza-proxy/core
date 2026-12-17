package core

// ErrInvalidSpinLockUnlockForTest is what Unlock panics with on a
// SpinLock that is not locked, matched by identity.
var ErrInvalidSpinLockUnlockForTest = errInvalidSpinLockUnlock
