package core_test

import (
	"errors"
	"fmt"
	"testing"

	"darvaza.org/core"
)

// newBenchmarkChain wraps a base error depth times through Unwrap() error.
func newBenchmarkChain(depth int) error {
	err := errors.New("base")
	for i := range depth {
		err = fmt.Errorf("layer %d: %w", i, err)
	}
	return err
}

// newBenchmarkJoined joins width chains of the given depth.
func newBenchmarkJoined(width, depth int) error {
	errs := make([]error, width)
	for i := range errs {
		errs[i] = newBenchmarkChain(depth)
	}
	return errors.Join(errs...)
}

// benchmarkNeverMatch is an IsErrorFn check that matches nothing, so the
// walk visits every error.
func benchmarkNeverMatch(error) bool { return false }

// benchmarkNeverKnown is an IsErrorFn2 and IsErrorFn3 check without a
// known answer for any error, so the walk visits every error.
func benchmarkNeverKnown(error) (is, known bool) { return false, false }

// BenchmarkIsErrorFnChain walks a chain of Unwrap() error layers.
func BenchmarkIsErrorFnChain(b *testing.B) {
	err := newBenchmarkChain(8)
	b.ReportAllocs()
	for b.Loop() {
		core.IsErrorFn(benchmarkNeverMatch, err)
	}
}

// BenchmarkIsErrorFnJoined walks a joined error of chains.
func BenchmarkIsErrorFnJoined(b *testing.B) {
	err := newBenchmarkJoined(4, 2)
	b.ReportAllocs()
	for b.Loop() {
		core.IsErrorFn(benchmarkNeverMatch, err)
	}
}

// BenchmarkIsErrorFn2Chain walks a chain of Unwrap() error layers.
func BenchmarkIsErrorFn2Chain(b *testing.B) {
	err := newBenchmarkChain(8)
	b.ReportAllocs()
	for b.Loop() {
		core.IsErrorFn2(benchmarkNeverKnown, err)
	}
}

// BenchmarkIsErrorFn2Joined walks a joined error of chains.
func BenchmarkIsErrorFn2Joined(b *testing.B) {
	err := newBenchmarkJoined(4, 2)
	b.ReportAllocs()
	for b.Loop() {
		core.IsErrorFn2(benchmarkNeverKnown, err)
	}
}

// BenchmarkIsErrorFn3Chain walks a chain of Unwrap() error layers.
func BenchmarkIsErrorFn3Chain(b *testing.B) {
	err := newBenchmarkChain(8)
	b.ReportAllocs()
	for b.Loop() {
		core.IsErrorFn3(benchmarkNeverKnown, err)
	}
}

// BenchmarkIsErrorFn3Joined walks a joined error of chains.
func BenchmarkIsErrorFn3Joined(b *testing.B) {
	err := newBenchmarkJoined(4, 2)
	b.ReportAllocs()
	for b.Loop() {
		core.IsErrorFn3(benchmarkNeverKnown, err)
	}
}
