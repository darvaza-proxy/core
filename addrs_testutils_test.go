//go:build !tinygo || js || wasip1

package core_test

// canListInterfaces tells whether the net package lists the network
// interfaces, so a test can state what it finds there.
const canListInterfaces = true
