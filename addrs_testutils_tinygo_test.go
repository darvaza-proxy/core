//go:build tinygo && !js && !wasip1

package core_test

// canListInterfaces is false: outside js/wasm and wasip1/wasm, TinyGo's
// net package returns an error from net.Interfaces.
const canListInterfaces = false
