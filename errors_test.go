package core_test

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math/big"
	"net"
	"net/url"
	"os"
	"runtime"
	"sync"
	"syscall"
	"testing"
	"time"

	"darvaza.org/core"
)

// Compile-time verification that test case types implement TestCase interface
var (
	_ core.TestCase = quietWrapTestCase{}
	_ core.TestCase = coalesceErrorTestCase{}
	_ core.TestCase = isErrorTestCase{}
	_ core.TestCase = isErrorFnTestCase{}
	_ core.TestCase = isErrorFn2TestCase{}
	_ core.TestCase = isErrorFn3TestCase{}
	_ core.TestCase = checkErrorIsInTestCase{}
	_ core.TestCase = checkErrorIsIn2TestCase{}
	_ core.TestCase = temporaryErrorTestCase{}
	_ core.TestCase = permanentErrorTestCase{}
	_ core.TestCase = permanentErrorNilCauseTestCase{}
	_ core.TestCase = checkIsTemporaryTestCase{}
	_ core.TestCase = isTemporaryTestCase{}
	_ core.TestCase = checkIsTimeoutTestCase{}
	_ core.TestCase = isTimeoutTestCase{}
	_ core.TestCase = stdErrorAnswersTestCase{}
	_ core.TestCase = wrappedErrorTestCase{}
	_ core.TestCase = unwrapBranchesTestCase{}
)

const emptyString = ""

// nilCounter counts the calls a check function gets with a nil error.
type nilCounter int

// see counts err if it is nil.
func (n *nilCounter) see(err error) {
	if err == nil {
		*n++
	}
}

// isErrorFnTestCase checks what IsErrorFn answers for the given check
// function and errors, and that it passes the check no nil error.
type isErrorFnTestCase struct {
	checkFn  func(error) bool
	name     string
	errs     []error
	expected bool
}

func (tc isErrorFnTestCase) Name() string {
	return tc.name
}

func (tc isErrorFnTestCase) Test(t *testing.T) {
	var nilCalls nilCounter
	result := core.IsErrorFn(tc.countedCheck(&nilCalls), tc.errs...)
	core.AssertEqual(t, tc.expected, result, "IsErrorFn result")
	core.AssertEqual(t, 0, nilCalls, "check calls with nil")
}

// countedCheck wraps checkFn to count its calls with a nil error,
// keeping a nil checkFn nil.
func (tc isErrorFnTestCase) countedCheck(nilCalls *nilCounter) func(error) bool {
	if tc.checkFn == nil {
		return nil
	}

	return func(err error) bool {
		nilCalls.see(err)
		return tc.checkFn(err)
	}
}

func newIsErrorFnTestCase(name string, checkFn func(error) bool, expected bool, errs ...error) isErrorFnTestCase {
	return isErrorFnTestCase{
		name:     name,
		checkFn:  checkFn,
		errs:     errs,
		expected: expected,
	}
}

func TestIsErrorFn(t *testing.T) {
	testErr := errors.New("test error")
	differentErr := errors.New("different error")
	wrappedErr := fmt.Errorf("wrapped: %w", testErr)

	// isTestErr matches testErr by identity, leaving the unwrapping to
	// IsErrorFn.
	isTestErr := func(err error) bool {
		return err == testErr
	}

	testCases := []isErrorFnTestCase{
		newIsErrorFnTestCase("matching error", isTestErr, true, testErr),
		newIsErrorFnTestCase("non-matching error", isTestErr, false, differentErr),
		newIsErrorFnTestCase("nil check function", nil, false, testErr),
		newIsErrorFnTestCase("no errors", isTestErr, false),
		newIsErrorFnTestCase("wrapped error", isTestErr, true, wrappedErr),
		newIsErrorFnTestCase("nil error in slice", isTestErr, true, nil, testErr),
		newIsErrorFnTestCase("joined error", isTestErr, true,
			errors.Join(differentErr, testErr)),
		newIsErrorFnTestCase("non-matching joined error", isTestErr, false,
			errors.Join(differentErr)),
		newIsErrorFnTestCase("nil error, then wrapped error", isTestErr, true,
			nil, wrappedErr),
	}

	core.RunTestCases(t, testCases)
}

// isErrorFn2TestCase checks what IsErrorFn2 answers for the given check
// function and errors, and that it passes the check no nil error.
type isErrorFn2TestCase struct {
	checkFn       func(error) (bool, bool)
	name          string
	errs          []error
	expectedIs    bool
	expectedKnown bool
}

func (tc isErrorFn2TestCase) Name() string {
	return tc.name
}

func (tc isErrorFn2TestCase) Test(t *testing.T) {
	var nilCalls nilCounter
	is, known := core.IsErrorFn2(tc.countedCheck(&nilCalls), tc.errs...)
	core.AssertEqual(t, tc.expectedIs, is, "IsErrorFn2 is result")
	core.AssertEqual(t, tc.expectedKnown, known, "IsErrorFn2 known result")
	core.AssertEqual(t, 0, nilCalls, "check calls with nil")
}

// countedCheck wraps checkFn to count its calls with a nil error,
// keeping a nil checkFn nil.
func (tc isErrorFn2TestCase) countedCheck(nilCalls *nilCounter) func(error) (bool, bool) {
	if tc.checkFn == nil {
		return nil
	}

	return func(err error) (bool, bool) {
		nilCalls.see(err)
		return tc.checkFn(err)
	}
}

func newIsErrorFn2TestCase(name string, checkFn func(error) (bool, bool),
	expectedIs, expectedKnown bool, errs ...error) isErrorFn2TestCase {
	return isErrorFn2TestCase{
		name:          name,
		checkFn:       checkFn,
		errs:          errs,
		expectedIs:    expectedIs,
		expectedKnown: expectedKnown,
	}
}

func TestIsErrorFn2(t *testing.T) {
	testErr := errors.New("test error")
	differentErr := errors.New("different error")
	wrappedErr := fmt.Errorf("wrapped: %w", testErr)
	wrappedDifferentErr := fmt.Errorf("wrapped: %w", differentErr)
	wrapsNilErr := &core.CompoundError{Errs: []error{nil}}

	// isTestErr answers by identity: a certain yes for testErr, a certain
	// no for differentErr, and no known answer for any other error,
	// leaving the unwrapping to IsErrorFn2.
	isTestErr := func(err error) (bool, bool) {
		switch err {
		case testErr:
			return true, true
		case differentErr:
			return false, true
		default:
			return false, false
		}
	}

	// isTestErrOrUnknown gives a certain yes for testErr and no known
	// answer for any other error, leaving the unwrapping to IsErrorFn2.
	isTestErrOrUnknown := func(err error) (bool, bool) {
		if err == testErr {
			return true, true
		}
		return false, false
	}

	testCases := []isErrorFn2TestCase{
		newIsErrorFn2TestCase("matching error", isTestErr, true, true, testErr),
		newIsErrorFn2TestCase("non-matching error", isTestErr, false, true, differentErr),
		newIsErrorFn2TestCase("nil check function", nil, false, true, testErr),
		newIsErrorFn2TestCase("no errors", isTestErr, false, true),
		newIsErrorFn2TestCase("wrapped error", isTestErr, true, true, wrappedErr),
		newIsErrorFn2TestCase("unknown error type",
			func(_ error) (bool, bool) { return false, false }, false, false, testErr),
		newIsErrorFn2TestCase("joined error, unknown for others", isTestErrOrUnknown, true, true,
			errors.Join(differentErr, testErr)),
		newIsErrorFn2TestCase("non-matching joined error, unknown for others", isTestErrOrUnknown,
			false, false, errors.Join(differentErr)),
		newIsErrorFn2TestCase("past an empty layer, unknown for others", isTestErrOrUnknown,
			true, true, &singleUnwrapError{}, wrappedErr),
		newIsErrorFn2TestCase("past a layer of nil errors, unknown for others", isTestErrOrUnknown,
			true, true, wrapsNilErr, wrappedErr),
		newIsErrorFn2TestCase("nil error", isTestErr, false, true, nil),
		newIsErrorFn2TestCase("nil errors", isTestErr, false, true, nil, nil),
		newIsErrorFn2TestCase("layer of nil errors", isTestErr, false, false, wrapsNilErr),
		newIsErrorFn2TestCase("nil error in slice", isTestErr, true, true, nil, testErr),
		newIsErrorFn2TestCase("nil error, then wrapped error", isTestErr, true, true,
			nil, wrappedErr),
		newIsErrorFn2TestCase("join of no a level below and yes", isTestErr, true, true,
			errors.Join(wrappedDifferentErr, testErr)),
	}

	core.RunTestCases(t, testCases)
}

// isErrorFn3TestCase checks what IsErrorFn3 answers for the given check
// function and errors, and that it passes the check no nil error.
type isErrorFn3TestCase struct {
	checkFn  func(error) (bool, bool)
	name     string
	errs     []error
	expected bool
}

func newIsErrorFn3TestCase(name string, checkFn func(error) (bool, bool),
	expected bool, errs ...error) isErrorFn3TestCase {
	return isErrorFn3TestCase{
		checkFn:  checkFn,
		name:     name,
		errs:     errs,
		expected: expected,
	}
}

func (tc isErrorFn3TestCase) Name() string {
	return tc.name
}

func (tc isErrorFn3TestCase) Test(t *testing.T) {
	var nilCalls nilCounter
	got := core.IsErrorFn3(tc.countedCheck(&nilCalls), tc.errs...)
	core.AssertEqual(t, tc.expected, got, "IsErrorFn3")
	core.AssertEqual(t, 0, nilCalls, "check calls with nil")
}

// countedCheck wraps checkFn to count its calls with a nil error,
// keeping a nil checkFn nil.
func (tc isErrorFn3TestCase) countedCheck(nilCalls *nilCounter) func(error) (bool, bool) {
	if tc.checkFn == nil {
		return nil
	}

	return func(err error) (bool, bool) {
		nilCalls.see(err)
		return tc.checkFn(err)
	}
}

func isErrorFn3TestCases() []isErrorFn3TestCase {
	yesErr := errors.New("yes")
	noErr := errors.New("no")
	maybeErr := errors.New("maybe")
	maybeYesErr := errors.New("maybe yes")
	noOverYesErr := &singleUnwrapError{inner: yesErr}
	maybeYesOverYesErr := &singleUnwrapError{inner: yesErr}

	// check answers by identity: a certain yes, a certain no, or a yes
	// that is not known, and no known answer for any other error.
	check := func(err error) (bool, bool) {
		switch err {
		case yesErr:
			return true, true
		case noErr, noOverYesErr:
			return false, true
		case maybeYesErr, maybeYesOverYesErr:
			return true, false
		default:
			return false, false
		}
	}

	return core.S(
		newIsErrorFn3TestCase("yes", check, true, yesErr),
		newIsErrorFn3TestCase("no", check, false, noErr),
		newIsErrorFn3TestCase("no known answer", check, false, maybeErr),
		newIsErrorFn3TestCase("yes not known", check, false, maybeYesErr),
		newIsErrorFn3TestCase("yes under no known answer", check, true,
			fmt.Errorf("wrapped: %w", yesErr)),
		newIsErrorFn3TestCase("yes under a yes not known", check, true,
			maybeYesOverYesErr),
		newIsErrorFn3TestCase("yes under a no", check, false, noOverYesErr),
		newIsErrorFn3TestCase("no under no known answer", check, false,
			fmt.Errorf("wrapped: %w", noErr)),
		newIsErrorFn3TestCase("no, then yes", check, true, noErr, yesErr),
		newIsErrorFn3TestCase("yes, then no", check, true, yesErr, noErr),
		newIsErrorFn3TestCase("join of no and yes", check, true,
			errors.Join(noErr, yesErr)),
		newIsErrorFn3TestCase("join of yes and no", check, true,
			errors.Join(yesErr, noErr)),
		newIsErrorFn3TestCase("join of no and yes a level below", check, true,
			errors.Join(noErr, fmt.Errorf("wrapped: %w", yesErr))),
		newIsErrorFn3TestCase("nil check function", nil, false, yesErr),
		newIsErrorFn3TestCase("no errors", check, false),
		newIsErrorFn3TestCase("nil error", check, false, nil),
		newIsErrorFn3TestCase("nil error, then yes", check, true, nil, yesErr),
	)
}

// TestIsErrorFn3 checks that IsErrorFn3 answers true for a certain yes
// anywhere it walks, and false otherwise.
func TestIsErrorFn3(t *testing.T) {
	core.RunTestCases(t, isErrorFn3TestCases())
}

// quietWrapTestCase is a test case for the QuietWrap function.
type quietWrapTestCase struct {
	err      error
	name     string
	format   string
	expected string
	args     []any
}

func newQuietWrapTestCase(name string, err error, format, expected string, args ...any) quietWrapTestCase {
	return quietWrapTestCase{
		name:     name,
		err:      err,
		format:   format,
		expected: expected,
		args:     args,
	}
}

func (tc quietWrapTestCase) Name() string {
	return tc.name
}

func (tc quietWrapTestCase) Test(t *testing.T) {
	result := core.QuietWrap(tc.err, tc.format, tc.args...)

	if tc.expected == "" {
		core.AssertEqual(t, tc.err, result, "QuietWrap original")
	} else {
		// Test that it's wrappable
		wrapped := core.AssertMustTypeIs[core.Unwrappable](t, result, "QuietWrap")

		core.AssertEqual(t, tc.expected, result.Error(), "QuietWrap message")
		core.AssertEqual(t, tc.err, wrapped.Unwrap(), "QuietWrap unwrap")
	}
}

func TestQuietWrap(t *testing.T) {
	baseErr := errors.New("base error")

	testCases := core.S(
		newQuietWrapTestCase("nil error", nil, "message", ""),
		newQuietWrapTestCase("empty format", baseErr, "", ""),
		newQuietWrapTestCase("simple message", baseErr, "wrapped", "wrapped"),
		newQuietWrapTestCase("formatted message", baseErr, "wrapped: %s", "wrapped: test", "test"),
		newQuietWrapTestCase("multiple args", baseErr, "error %d: %s", "error 42: test", 42, "test"),
		newQuietWrapTestCase("nil error with format", nil, "message %s", "", "test"),
	)

	core.RunTestCases(t, testCases)
}

// coalesceErrorTestCase is a test case for the CoalesceError function.
type coalesceErrorTestCase struct {
	expected error
	name     string
	errs     []error
}

func newCoalesceErrorTestCase(name string, expected error, errs ...error) coalesceErrorTestCase {
	return coalesceErrorTestCase{
		name:     name,
		expected: expected,
		errs:     errs,
	}
}

func (tc coalesceErrorTestCase) Name() string {
	return tc.name
}

func (tc coalesceErrorTestCase) Test(t *testing.T) {
	result := core.CoalesceError(tc.errs...)
	core.AssertEqual(t, tc.expected, result, "CoalesceError")
}

func TestCoalesceError(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	err3 := errors.New("error 3")

	testCases := core.S(
		newCoalesceErrorTestCase("no errors", nil),
		newCoalesceErrorTestCase("single nil error", nil, nil),
		newCoalesceErrorTestCase("single non-nil error", err1, err1),
		newCoalesceErrorTestCase("first non-nil wins", err1, nil, err1, err2),
		newCoalesceErrorTestCase("first error wins", err1, err1, err2, err3),
		newCoalesceErrorTestCase("all nil", nil, nil, nil, nil),
		newCoalesceErrorTestCase("nil then non-nil", err2, nil, nil, err2),
		newCoalesceErrorTestCase("empty slice", nil),
	)

	core.RunTestCases(t, testCases)
}

// errorWithIs matches a single target via its Is method instead of
// identity, exercising the Is(error) bool support in IsError.
type errorWithIs struct {
	target error
}

func (*errorWithIs) Error() string { return "error with Is" }

func (e *errorWithIs) Is(target error) bool { return target == e.target }

// errNilSafeIsTarget is the target nilSafeIsError's Is method matches.
var errNilSafeIsTarget = errors.New("nil-safe Is target")

// nilSafeIsError matches errNilSafeIsTarget via an Is method that does
// not use its receiver, so a nil pointer to it answers too.
type nilSafeIsError struct{}

func (*nilSafeIsError) Error() string { return "nil-safe Is" }

func (*nilSafeIsError) Is(target error) bool { return target == errNilSafeIsTarget }

// nonComparableError is a value-typed error carrying a slice, so its
// dynamic type does not support ==: comparing two of them panics
// rather than reporting false. It pins that IsError degrades the
// comparison to "no match" instead of panicking.
type nonComparableError struct {
	codes []int
}

func (nonComparableError) Error() string { return "non-comparable error" }

// nonComparableErrorWithIs is non-comparable like nonComparableError,
// and its Is accepts anything: it pins that the Is(error) bool probe
// still runs after the identity comparison degrades, so a
// non-comparable error can match through its own Is method.
type nonComparableErrorWithIs struct {
	codes []int
}

func (nonComparableErrorWithIs) Error() string {
	return "non-comparable error with Is"
}

func (nonComparableErrorWithIs) Is(error) bool { return true }

// newOpError wraps err as the net package wraps a failed operation.
func newOpError(op string, err error) error {
	return &net.OpError{Op: op, Net: "tcp", Err: err}
}

// newSyscallOpError wraps errno as the net package wraps a failed
// system call.
func newSyscallOpError(op string, errno syscall.Errno) error {
	return newOpError(op, os.NewSyscallError(op, errno))
}

// newPathError wraps err as the os package wraps a failed file
// operation.
func newPathError(op string, err error) error {
	return &fs.PathError{Op: op, Path: "file", Err: err}
}

// newURLError wraps err as the net/http client wraps a failed request.
func newURLError(op string, err error) error {
	return &url.Error{Op: op, URL: "http://example.com", Err: err}
}

// newDNSError wraps err as the net package wraps a context error that is
// not a net.Error itself, leaving IsTimeout and IsTemporary unset.
func newDNSError(err error) error {
	return &net.DNSError{UnwrapErr: err, Err: err.Error(), Name: "example.com"}
}

// newDNSNotFoundError returns what the net package gives for a name that
// does not exist.
func newDNSNotFoundError() error {
	return &net.DNSError{Err: "no such host", Name: "example.com", IsNotFound: true}
}

// isErrorTestCase is a test case for the IsError function.
type isErrorTestCase struct {
	name     string
	err      error
	errs     []error
	expected bool
}

func newIsErrorTestCase(name string, err error, expected bool, errs ...error) isErrorTestCase {
	return isErrorTestCase{
		name:     name,
		err:      err,
		errs:     errs,
		expected: expected,
	}
}

func (tc isErrorTestCase) Name() string {
	return tc.name
}

func (tc isErrorTestCase) Test(t *testing.T) {
	result := core.IsError(tc.err, tc.errs...)
	core.AssertEqual(t, tc.expected, result, "IsError result")
}

func TestIsError(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	err3 := errors.New("error 3")
	wrappedErr := fmt.Errorf("wrapped: %w", err1)
	errIs := &errorWithIs{target: err2}
	pathErr := newPathError("open", syscall.ENOENT)
	errNonComparable := nonComparableError{codes: []int{1}}
	errNonComparableIs := nonComparableErrorWithIs{codes: []int{2}}

	testCases := []isErrorTestCase{
		newIsErrorTestCase("nil error", nil, false, err1),
		newIsErrorTestCase("no target errors - non-nil", err1, true),
		newIsErrorTestCase("no target errors - nil", nil, false),
		newIsErrorTestCase("exact match", err1, true, err1, err2),
		newIsErrorTestCase("no match", err3, false, err1, err2),
		newIsErrorTestCase("wrapped error match", wrappedErr, true, err1),
		newIsErrorTestCase("wrapped error no match", wrappedErr, false, err2),
		newIsErrorTestCase("multiple targets", err2, true, err1, err2, err3),
		newIsErrorTestCase("empty targets", err1, true),
		newIsErrorTestCase("Is method match", errIs, true, err2),
		newIsErrorTestCase("Is method mismatch", errIs, false, err3),
		newIsErrorTestCase("wrapped Is method match",
			fmt.Errorf("wrapped: %w", errIs), true, err2),
		newIsErrorTestCase("target Is method not consulted",
			err2, false, errIs),
		newIsErrorTestCase("Errno match via Is method",
			pathErr, true, fs.ErrNotExist),
		newIsErrorTestCase("Is method self match", errIs, true, errIs),
		newIsErrorTestCase("Is method match second target",
			errIs, true, err3, err2),
		newIsErrorTestCase("Errno self match",
			syscall.ENOENT, true, syscall.ENOENT),
		newIsErrorTestCase("non-comparable no match",
			errNonComparable, false, errNonComparable),
		newIsErrorTestCase("non-comparable Is method match",
			errNonComparableIs, true, errNonComparableIs),
		newIsErrorTestCase("nil target left out",
			errNonComparableIs, false, nil),
		newIsErrorTestCase("nil target beside a match",
			err1, true, nil, err1),
	}

	core.RunTestCases(t, testCases)
}

// checkErrorIsInTestCase is a test case for the NewCheckErrorIsIn
// per-node closure.
type checkErrorIsInTestCase struct {
	err     error
	name    string
	targets []error

	want bool
}

func newCheckErrorIsInTestCase(name string, err error,
	targets []error, want bool) checkErrorIsInTestCase {
	return checkErrorIsInTestCase{
		name:    name,
		err:     err,
		targets: targets,
		want:    want,
	}
}

func (tc checkErrorIsInTestCase) Name() string { return tc.name }

func (tc checkErrorIsInTestCase) Test(t *testing.T) {
	check := core.NewCheckErrorIsIn(tc.targets)
	core.AssertEqual(t, tc.want, check(tc.err), "check result")
}

func checkErrorIsInTestCases() []checkErrorIsInTestCase {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	errIs := &errorWithIs{target: err2}
	var typedNil *typedNilError
	var nilSafeIs *nilSafeIsError

	return []checkErrorIsInTestCase{
		newCheckErrorIsInTestCase("identity match",
			err1, []error{err1}, true),
		newCheckErrorIsInTestCase("identity mismatch",
			err1, []error{err2}, false),
		newCheckErrorIsInTestCase("Is method match second target",
			errIs, []error{err1, err2}, true),
		newCheckErrorIsInTestCase("nil target never matches",
			err1, []error{nil}, false),
		newCheckErrorIsInTestCase("nil error, nil target",
			nil, []error{nil}, false),
		newCheckErrorIsInTestCase("nil error, real target",
			nil, []error{err1}, false),
		newCheckErrorIsInTestCase("typed nil target matches itself",
			typedNil, []error{typedNil}, true),
		newCheckErrorIsInTestCase("typed nil target, nil error",
			nil, []error{typedNil}, false),
		newCheckErrorIsInTestCase("typed nil error, nil target",
			typedNil, []error{nil}, false),
		newCheckErrorIsInTestCase("typed nil error, nil-safe Is",
			nilSafeIs, []error{errNilSafeIsTarget}, true),
		newCheckErrorIsInTestCase("no targets",
			err1, nil, false),
		newCheckErrorIsInTestCase("no unwrapping",
			fmt.Errorf("wrapped: %w", err1), []error{err1}, false),
	}
}

// TestNewCheckErrorIsIn exercises the per-node closure directly:
// matching is identity-or-Is per node, without unwrapping — traversal
// belongs to IsErrorFn.
func TestNewCheckErrorIsIn(t *testing.T) {
	core.RunTestCases(t, checkErrorIsInTestCases())
}

// TestNewCheckErrorIsInCopiesTargets checks that the closure keeps its
// own copy of the targets: changing the caller's slice after building it
// changes nothing.
func TestNewCheckErrorIsInCopiesTargets(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	targets := []error{err1}
	check := core.NewCheckErrorIsIn(targets)

	targets[0] = err2
	core.AssertTrue(t, check(err1), "match")
}

// checkErrorIsIn2TestCase is a test case for the NewCheckErrorIsIn2
// per-node closure.
type checkErrorIsIn2TestCase struct {
	err     error
	name    string
	targets []error

	wantIs    bool
	wantKnown bool
}

func newCheckErrorIsIn2TestCase(name string, err error,
	targets []error, wantIs, wantKnown bool) checkErrorIsIn2TestCase {
	return checkErrorIsIn2TestCase{
		name:      name,
		err:       err,
		targets:   targets,
		wantIs:    wantIs,
		wantKnown: wantKnown,
	}
}

func (tc checkErrorIsIn2TestCase) Name() string { return tc.name }

func (tc checkErrorIsIn2TestCase) Test(t *testing.T) {
	is, known := core.NewCheckErrorIsIn2(tc.targets)(tc.err)
	core.AssertEqual(t, tc.wantIs, is, "is")
	core.AssertEqual(t, tc.wantKnown, known, "known")
}

func checkErrorIsIn2TestCases() []checkErrorIsIn2TestCase {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	errIs := &errorWithIs{target: err2}
	var typedNil *typedNilError
	var nilSafeIs *nilSafeIsError

	return []checkErrorIsIn2TestCase{
		newCheckErrorIsIn2TestCase("identity match",
			err1, []error{err1}, true, true),
		newCheckErrorIsIn2TestCase("miss is not final",
			err1, []error{err2}, false, false),
		newCheckErrorIsIn2TestCase("Is method match second target",
			errIs, []error{err1, err2}, true, true),
		newCheckErrorIsIn2TestCase("Is method miss not final",
			errIs, []error{err1}, false, false),
		newCheckErrorIsIn2TestCase("nil target final miss",
			err1, []error{nil}, false, true),
		newCheckErrorIsIn2TestCase("nil beside real target",
			err1, []error{nil, err2}, false, false),
		newCheckErrorIsIn2TestCase("nil error, nil target",
			nil, []error{nil}, false, true),
		newCheckErrorIsIn2TestCase("nil error, real target",
			nil, []error{err1}, false, false),
		newCheckErrorIsIn2TestCase("typed nil target matches itself",
			typedNil, []error{typedNil}, true, true),
		newCheckErrorIsIn2TestCase("typed nil target, nil error",
			nil, []error{typedNil}, false, false),
		newCheckErrorIsIn2TestCase("typed nil error, nil target",
			typedNil, []error{nil}, false, true),
		newCheckErrorIsIn2TestCase("typed nil error, nil-safe Is",
			nilSafeIs, []error{errNilSafeIsTarget}, true, true),
		newCheckErrorIsIn2TestCase("no targets final miss",
			err1, nil, false, true),
		newCheckErrorIsIn2TestCase("no unwrapping",
			fmt.Errorf("wrapped: %w", err1), []error{err1},
			false, false),
	}
}

// TestNewCheckErrorIsIn2 exercises the two-result per-node closure:
// a match is final, a miss is final only when no target could match
// deeper nodes either.
func TestNewCheckErrorIsIn2(t *testing.T) {
	core.RunTestCases(t, checkErrorIsIn2TestCases())
}

// TestNewCheckErrorIsIn2CopiesTargets checks that the closure keeps its
// own copy of the targets: changing the caller's slice after building it
// changes nothing.
func TestNewCheckErrorIsIn2CopiesTargets(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	targets := []error{err1}
	check := core.NewCheckErrorIsIn2(targets)

	targets[0] = err2
	is, known := check(err1)
	core.AssertTrue(t, is, "is")
	core.AssertTrue(t, known, "known")
}

// TestNewCheckErrorIsIn2Compose pins composition with IsErrorFn2: a
// per-node miss is not final, so traversal descends into wrapped
// errors and still finds the match.
func TestNewCheckErrorIsIn2Compose(t *testing.T) {
	target := errors.New("target")
	check := core.NewCheckErrorIsIn2([]error{target})
	is, known := core.IsErrorFn2(check, fmt.Errorf("wrapped: %w", target))
	core.AssertTrue(t, is, "is")
	core.AssertTrue(t, known, "known")
}

// temporaryErrorTestCase is a test case for the TemporaryError
// constructors and methods.
type temporaryErrorTestCase struct {
	err       error
	testFunc  func(error) error
	name      string
	expected  string
	isTimeout bool
}

func newTemporaryErrorTestCase(name string, err error, expected string, isTimeout bool,
	testFunc func(error) error) temporaryErrorTestCase {
	return temporaryErrorTestCase{
		name:      name,
		err:       err,
		expected:  expected,
		isTimeout: isTimeout,
		testFunc:  testFunc,
	}
}

func (tc temporaryErrorTestCase) Name() string {
	return tc.name
}

func (tc temporaryErrorTestCase) Test(t *testing.T) {
	result := tc.testFunc(tc.err)

	// Test error message
	core.AssertEqual(t, tc.expected, result.Error(), "message")

	// Test interface methods
	if tempErr, ok := result.(interface{ IsTemporary() bool }); ok {
		core.AssertTrue(t, tempErr.IsTemporary(), "IsTemporary result")
	}

	if timeoutErr, ok := result.(interface{ IsTimeout() bool }); ok {
		core.AssertEqual(t, tc.isTimeout, timeoutErr.IsTimeout(), "IsTimeout result")
	}

	// Test legacy methods
	if tempErr, ok := result.(interface{ Temporary() bool }); ok {
		core.AssertTrue(t, tempErr.Temporary(), "Temporary result")
	}

	if timeoutErr, ok := result.(interface{ Timeout() bool }); ok {
		core.AssertEqual(t, tc.isTimeout, timeoutErr.Timeout(), "Timeout result")
	}
}

func TestNewTimeoutError(t *testing.T) {
	baseErr := errors.New("base error")

	testCases := core.S(
		newTemporaryErrorTestCase("nil error", nil, "time-out", true, core.NewTimeoutError),
		newTemporaryErrorTestCase("with cause", baseErr, "time-out: base error", true, core.NewTimeoutError),
		newTemporaryErrorTestCase("empty cause", errors.New(emptyString), "time-out", true, core.NewTimeoutError),
	)

	core.RunTestCases(t, testCases)
}

func TestNewTemporaryError(t *testing.T) {
	baseErr := errors.New("base error")

	testCases := core.S(
		newTemporaryErrorTestCase("nil error", nil, "", false, core.NewTemporaryError),
		newTemporaryErrorTestCase("with cause", baseErr, "base error", false, core.NewTemporaryError),
		newTemporaryErrorTestCase("empty cause", errors.New(emptyString), "", false, core.NewTemporaryError),
	)

	core.RunTestCases(t, testCases)
}

// TestTemporaryErrorNilReceiver tests a nil *TemporaryError.
func TestTemporaryErrorNilReceiver(t *testing.T) {
	var tempErr *core.TemporaryError

	core.AssertEqual(t, "", tempErr.Error(), "nil TemporaryError should return empty string")
	core.AssertFalse(t, tempErr.IsTimeout(), "nil TemporaryError IsTimeout")
	core.AssertFalse(t, tempErr.Timeout(), "nil TemporaryError Timeout")
}

// permanentErrorTestCase wraps a cause with NewPermanentError, and checks
// the wrapper answers neither temporary nor a timeout, alone and further
// down a chain, while it still unwraps to the cause.
type permanentErrorTestCase struct {
	cause error
	name  string
}

// newPermanentOverTemporaryCase wraps a cause that reports itself
// temporary but not a timeout.
func newPermanentOverTemporaryCase(name string, cause error) permanentErrorTestCase {
	if !core.IsTemporary(cause) || core.IsTimeout(cause) {
		panic("permanentErrorTestCase: every temporary row must wrap a temporary error that is not a timeout")
	}

	return permanentErrorTestCase{
		cause: cause,
		name:  name,
	}
}

// newPermanentOverTimeoutCase wraps a cause that reports itself a
// timeout.
func newPermanentOverTimeoutCase(name string, cause error) permanentErrorTestCase {
	if !core.IsTimeout(cause) {
		panic("permanentErrorTestCase: every timeout row must wrap a timeout")
	}

	return permanentErrorTestCase{
		cause: cause,
		name:  name,
	}
}

// newPermanentOverPlainCase wraps a cause that reports itself neither
// temporary nor a timeout.
func newPermanentOverPlainCase(name string, cause error) permanentErrorTestCase {
	if cause == nil || core.IsTemporary(cause) || core.IsTimeout(cause) {
		panic("permanentErrorTestCase: every plain row must wrap an error that is neither temporary nor a timeout")
	}

	return permanentErrorTestCase{
		cause: cause,
		name:  name,
	}
}

func (tc permanentErrorTestCase) Name() string {
	return tc.name
}

func (tc permanentErrorTestCase) Test(t *testing.T) {
	err := core.NewPermanentError(tc.cause)
	pe := core.AssertMustTypeIs[*core.PermanentError](t, err, "type")
	core.AssertEqual(t, tc.cause.Error(), pe.Error(), "message")
	core.AssertEqual(t, tc.cause, pe.Unwrap(), "Unwrap")
	core.AssertErrorIs(t, err, tc.cause, "errors.Is")

	// errors.As finds in the wrapper what it finds in the cause
	var wantAs, gotAs *core.TemporaryError
	wantOK := errors.As(tc.cause, &wantAs)
	gotOK := errors.As(err, &gotAs)
	core.AssertEqual(t, wantOK, gotOK, "errors.As found")
	core.AssertSame(t, wantAs, gotAs, "errors.As target")

	assertPermanentAnswers(t, pe)

	// further down a chain, the walk still stops at the wrapper
	chained := fmt.Errorf("chained: %w", err)
	core.AssertFalse(t, core.IsTemporary(chained), "chained IsTemporary")
	core.AssertFalse(t, core.IsTimeout(chained), "chained IsTimeout")
}

func permanentErrorTestCases() []permanentErrorTestCase {
	timeoutErr := core.NewTimeoutError(errors.New("i/o timeout"))

	return core.S(
		newPermanentOverTemporaryCase("temporary error",
			core.NewTemporaryError(errors.New("too many open files"))),
		newPermanentOverTimeoutCase("timeout error", timeoutErr),
		newPermanentOverTimeoutCase("wrapped timeout error",
			fmt.Errorf("read: %w", timeoutErr)),
		newPermanentOverTimeoutCase("context deadline", context.DeadlineExceeded),
		newPermanentOverPlainCase("plain error", errors.New("closed")),
		newPermanentOverPlainCase("typed nil error", (*typedNilError)(nil)),
	)
}

func TestNewPermanentError(t *testing.T) {
	core.RunTestCases(t, permanentErrorTestCases())
}

// TestNewPermanentErrorNil checks NewPermanentError returns a nil error,
// not a typed nil, for a nil err.
func TestNewPermanentErrorNil(t *testing.T) {
	core.AssertNoError(t, core.NewPermanentError(nil), "NewPermanentError(nil)")
}

// permanentErrorNilCauseTestCase checks a PermanentError with no cause,
// a nil receiver or the zero value: it has no text, unwraps to nil, and
// answers as any PermanentError does.
type permanentErrorNilCauseTestCase struct {
	pe   *core.PermanentError
	name string
}

// newPermanentNilCauseCase takes a PermanentError that has no cause.
func newPermanentNilCauseCase(name string, pe *core.PermanentError) permanentErrorNilCauseTestCase {
	if pe != nil && pe.Unwrap() != nil {
		panic("permanentErrorNilCauseTestCase: every row must have no cause")
	}

	return permanentErrorNilCauseTestCase{
		pe:   pe,
		name: name,
	}
}

func (tc permanentErrorNilCauseTestCase) Name() string {
	return tc.name
}

func (tc permanentErrorNilCauseTestCase) Test(t *testing.T) {
	core.AssertEqual(t, "", tc.pe.Error(), "message")
	core.AssertNil(t, tc.pe.Unwrap(), "Unwrap")
	assertPermanentAnswers(t, tc.pe)
}

func TestPermanentErrorNilCause(t *testing.T) {
	core.RunTestCases(t, core.S(
		newPermanentNilCauseCase("nil receiver", nil),
		newPermanentNilCauseCase("zero value", &core.PermanentError{}),
	))
}

// assertPermanentAnswers fails unless pe answers neither temporary nor a
// timeout through any of its methods, and core's checks take that as a
// known answer, alone and walking its chain.
func assertPermanentAnswers(t *testing.T, pe *core.PermanentError) {
	t.Helper()

	core.AssertFalse(t, pe.Temporary(), "Temporary")
	core.AssertFalse(t, pe.IsTemporary(), "IsTemporary method")
	core.AssertFalse(t, pe.Timeout(), "Timeout")
	core.AssertFalse(t, pe.IsTimeout(), "IsTimeout method")

	is, known := core.CheckIsTemporary(pe)
	core.AssertFalse(t, is, "CheckIsTemporary is")
	core.AssertTrue(t, known, "CheckIsTemporary known")
	is, known = core.CheckIsTimeout(pe)
	core.AssertFalse(t, is, "CheckIsTimeout is")
	core.AssertTrue(t, known, "CheckIsTimeout known")

	core.AssertFalse(t, core.IsTemporary(pe), "IsTemporary")
	core.AssertFalse(t, core.IsTimeout(pe), "IsTimeout")
}

// checkIsTemporaryTestCase is a test case for the CheckIsTemporary
// function.
type checkIsTemporaryTestCase struct {
	err           error
	name          string
	expectedIs    bool
	expectedKnown bool
}

func (tc checkIsTemporaryTestCase) Name() string {
	return tc.name
}

func (tc checkIsTemporaryTestCase) Test(t *testing.T) {
	is, known := core.CheckIsTemporary(tc.err)
	core.AssertEqual(t, tc.expectedIs, is, "CheckIsTemporary is result")
	core.AssertEqual(t, tc.expectedKnown, known, "CheckIsTemporary known result")
}

func newCheckIsTemporaryTestCase(name string, err error, expectedIs, expectedKnown bool) checkIsTemporaryTestCase {
	return checkIsTemporaryTestCase{
		err:           err,
		name:          name,
		expectedIs:    expectedIs,
		expectedKnown: expectedKnown,
	}
}

func checkIsTemporaryTestCases() []checkIsTemporaryTestCase {
	tempErr := core.NewTemporaryError(errors.New("temp error"))
	timeoutErr := core.NewTimeoutError(errors.New("timeout error"))
	regularErr := errors.New("regular error")

	return core.S(
		newCheckIsTemporaryTestCase("nil error", nil, false, true),
		newCheckIsTemporaryTestCase("temporary error", tempErr, true, true),
		newCheckIsTemporaryTestCase("timeout error", timeoutErr, true, true),
		newCheckIsTemporaryTestCase("regular error", regularErr, false, false),
		newCheckIsTemporaryTestCase("IsTemporary-only interface",
			&isTemporaryOnlyError{}, true, true),
		newCheckIsTemporaryTestCase("timeout without Temporary or IsTemporary",
			newPathError("read", os.ErrDeadlineExceeded), true, true),
		newCheckIsTemporaryTestCase("not a timeout, without Temporary or IsTemporary",
			newPathError("open", syscall.ENOENT), false, false),
		newCheckIsTemporaryTestCase("timeout with Temporary false",
			newTLSPermanentError(timeoutErr), false, true),
		newCheckIsTemporaryTestCase("OpError with Temporary false",
			newOpError("read", net.ErrClosed), false, false),
		newCheckIsTemporaryTestCase("DNSError with Temporary false",
			newDNSError(context.Canceled), false, false),
		newCheckIsTemporaryTestCase("connection reset from accept in OpError",
			newOpError("accept", connectionReset), true, true),
	)
}

// TestCheckIsTemporary tests the CheckIsTemporary function.
func TestCheckIsTemporary(t *testing.T) {
	core.RunTestCases(t, checkIsTemporaryTestCases())
}

// isTemporaryTestCase is a test case for the IsTemporary function.
type isTemporaryTestCase struct {
	err      error
	name     string
	expected bool
}

func (tc isTemporaryTestCase) Name() string {
	return tc.name
}

func (tc isTemporaryTestCase) Test(t *testing.T) {
	result := core.IsTemporary(tc.err)
	core.AssertEqual(t, tc.expected, result, "IsTemporary result")
}

func newIsTemporaryTestCase(name string, err error, expected bool) isTemporaryTestCase {
	return isTemporaryTestCase{
		err:      err,
		name:     name,
		expected: expected,
	}
}

func isTemporaryTestCases() []isTemporaryTestCase {
	tempErr := core.NewTemporaryError(errors.New("temp error"))
	timeoutErr := core.NewTimeoutError(errors.New("timeout error"))
	wrappedTempErr := fmt.Errorf("wrapped: %w", tempErr)
	regularErr := errors.New("regular error")
	permanentErr := core.NewPermanentError(regularErr)

	return core.S(
		newIsTemporaryTestCase("nil error", nil, false),
		newIsTemporaryTestCase("temporary error", tempErr, true),
		newIsTemporaryTestCase("timeout error", timeoutErr, true),
		newIsTemporaryTestCase("wrapped temporary error", wrappedTempErr, true),
		newIsTemporaryTestCase("regular error", regularErr, false),
		newIsTemporaryTestCase("timeout with Temporary false",
			newTLSPermanentError(timeoutErr), false),
		newIsTemporaryTestCase("temporary error joined after a permanent one",
			errors.Join(permanentErr, tempErr), true),
		newIsTemporaryTestCase("temporary error joined before a permanent one",
			errors.Join(tempErr, permanentErr), true),
		newIsTemporaryTestCase("wrapped temporary error joined after a permanent one",
			errors.Join(permanentErr, wrappedTempErr), true),
		newIsTemporaryTestCase("wrapped temporary error joined before a permanent one",
			errors.Join(wrappedTempErr, permanentErr), true),
	)
}

// TestIsTemporary tests the IsTemporary function.
func TestIsTemporary(t *testing.T) {
	core.RunTestCases(t, isTemporaryTestCases())
}

// checkIsTimeoutTestCase is a test case for the CheckIsTimeout function.
type checkIsTimeoutTestCase struct {
	err           error
	name          string
	expectedIs    bool
	expectedKnown bool
}

func (tc checkIsTimeoutTestCase) Name() string {
	return tc.name
}

func (tc checkIsTimeoutTestCase) Test(t *testing.T) {
	is, known := core.CheckIsTimeout(tc.err)
	core.AssertEqual(t, tc.expectedIs, is, "CheckIsTimeout is result")
	core.AssertEqual(t, tc.expectedKnown, known, "CheckIsTimeout known result")
}

func newCheckIsTimeoutTestCase(name string, err error, expectedIs, expectedKnown bool) checkIsTimeoutTestCase {
	return checkIsTimeoutTestCase{
		err:           err,
		name:          name,
		expectedIs:    expectedIs,
		expectedKnown: expectedKnown,
	}
}

func checkIsTimeoutTestCases() []checkIsTimeoutTestCase {
	tempErr := core.NewTemporaryError(errors.New("temp error"))
	timeoutErr := core.NewTimeoutError(errors.New("timeout error"))
	regularErr := errors.New("regular error")

	return core.S(
		newCheckIsTimeoutTestCase("nil error", nil, false, true),
		newCheckIsTimeoutTestCase("temporary error", tempErr, false, true),
		newCheckIsTimeoutTestCase("timeout error", timeoutErr, true, true),
		newCheckIsTimeoutTestCase("regular error", regularErr, false, false),
		newCheckIsTimeoutTestCase("IsTimeout-only interface",
			&isTimeoutOnlyError{}, true, true),
		newCheckIsTimeoutTestCase("timeout in PathError",
			newPathError("read", os.ErrDeadlineExceeded), true, true),
		newCheckIsTimeoutTestCase("not a timeout in PathError",
			newPathError("open", syscall.ENOENT), false, false),
		newCheckIsTimeoutTestCase("not a timeout in SyscallError",
			os.NewSyscallError("wait", syscall.ECHILD), false, false),
		newCheckIsTimeoutTestCase("not a timeout in DNSError",
			newDNSError(context.Canceled), false, false),
	)
}

// TestCheckIsTimeout tests the CheckIsTimeout function.
func TestCheckIsTimeout(t *testing.T) {
	core.RunTestCases(t, checkIsTimeoutTestCases())
}

// isTimeoutTestCase is a test case for the IsTimeout function.
type isTimeoutTestCase struct {
	err      error
	name     string
	expected bool
}

func (tc isTimeoutTestCase) Name() string {
	return tc.name
}

func (tc isTimeoutTestCase) Test(t *testing.T) {
	result := core.IsTimeout(tc.err)
	core.AssertEqual(t, tc.expected, result, "IsTimeout result")
}

func newIsTimeoutTestCase(name string, err error, expected bool) isTimeoutTestCase {
	return isTimeoutTestCase{
		err:      err,
		name:     name,
		expected: expected,
	}
}

func isTimeoutTestCases() []isTimeoutTestCase {
	tempErr := core.NewTemporaryError(errors.New("temp error"))
	timeoutErr := core.NewTimeoutError(errors.New("timeout error"))
	wrappedTimeoutErr := fmt.Errorf("wrapped: %w", timeoutErr)
	regularErr := errors.New("regular error")
	permanentErr := core.NewPermanentError(regularErr)

	return core.S(
		newIsTimeoutTestCase("nil error", nil, false),
		newIsTimeoutTestCase("temporary error", tempErr, false),
		newIsTimeoutTestCase("timeout error", timeoutErr, true),
		newIsTimeoutTestCase("wrapped timeout error", wrappedTimeoutErr, true),
		newIsTimeoutTestCase("regular error", regularErr, false),
		newIsTimeoutTestCase("timeout with Temporary false",
			newTLSPermanentError(timeoutErr), true),
		newIsTimeoutTestCase("timeout error joined after a permanent one",
			errors.Join(permanentErr, timeoutErr), true),
		newIsTimeoutTestCase("timeout error joined before a permanent one",
			errors.Join(timeoutErr, permanentErr), true),
		newIsTimeoutTestCase("wrapped timeout error joined after a permanent one",
			errors.Join(permanentErr, wrappedTimeoutErr), true),
		newIsTimeoutTestCase("wrapped timeout error joined before a permanent one",
			errors.Join(wrappedTimeoutErr, permanentErr), true),
	)
}

// TestIsTimeout tests the IsTimeout function.
func TestIsTimeout(t *testing.T) {
	core.RunTestCases(t, isTimeoutTestCases())
}

// tlsPermanentError has the shape of crypto/tls's permanentError: its
// Temporary answers false whatever it wraps, while Timeout and Unwrap
// pass through to the error it wraps.
type tlsPermanentError struct{ err net.Error }

// newTLSPermanentError wraps err, which must implement net.Error, as
// crypto/tls wraps the net.Error that fails a read or a write.
func newTLSPermanentError(err error) error {
	return &tlsPermanentError{err: core.MustT[net.Error](err)}
}

func (e *tlsPermanentError) Error() string { return e.err.Error() }
func (e *tlsPermanentError) Unwrap() error { return e.err }
func (e *tlsPermanentError) Timeout() bool { return e.err.Timeout() }
func (*tlsPermanentError) Temporary() bool { return false }

// tlsTestTimeout bounds the TLS handshake newTLSPipe runs.
const tlsTestTimeout = 5 * time.Second

// newTLSWriteDeadlineError returns what a write past its deadline gets
// from a crypto/tls connection: the deadline error in a *net.OpError, in
// crypto/tls's permanentError.
func newTLSWriteDeadlineError(t *testing.T) error {
	t.Helper()
	client := newTLSPipe(t)
	core.AssertMustNoError(t,
		client.SetWriteDeadline(time.Now().Add(-time.Second)), "write deadline")

	_, err := client.Write([]byte("x"))
	core.AssertMustErrorIs(t, err, os.ErrDeadlineExceeded, "write")
	return err
}

// newTLSPipe completes a TLS handshake over a net.Pipe and returns its
// client end. The test's clean-up closes both ends.
func newTLSPipe(t *testing.T) *tls.Conn {
	t.Helper()
	clientConfig, serverConfig := newTLSTestConfigs(t)
	c, s := net.Pipe()
	t.Cleanup(func() {
		_ = c.Close()
		_ = s.Close()
	})

	deadline := time.Now().Add(tlsTestTimeout)
	core.AssertMustNoError(t, c.SetDeadline(deadline), "client deadline")
	core.AssertMustNoError(t, s.SetDeadline(deadline), "server deadline")

	client, server := tls.Client(c, clientConfig), tls.Server(s, serverConfig)
	done := make(chan error, 1)
	go func() { done <- server.Handshake() }()
	core.AssertMustNoError(t, client.Handshake(), "client handshake")
	core.AssertMustNoError(t, <-done, "server handshake")
	return client
}

// newTLSTestConfigs returns a client and a server configuration for
// TLS 1.3, the server presenting a self-signed certificate for
// example.com that the client trusts. The server sends no session
// tickets, which would block its handshake on a net.Pipe until the
// client read them.
func newTLSTestConfigs(t *testing.T) (client, server *tls.Config) {
	t.Helper()
	const name = "example.com"

	pub, key, err := ed25519.GenerateKey(rand.Reader)
	core.AssertMustNoError(t, err, "key")

	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		DNSNames:     []string{name},
		NotBefore:    now.Add(-time.Hour),
		NotAfter:     now.Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, template, template, pub, key)
	core.AssertMustNoError(t, err, "certificate")
	cert, err := x509.ParseCertificate(der)
	core.AssertMustNoError(t, err, "parsed certificate")

	roots := x509.NewCertPool()
	roots.AddCert(cert)
	client = &tls.Config{MinVersion: tls.VersionTLS13, RootCAs: roots, ServerName: name}
	server = &tls.Config{
		MinVersion:             tls.VersionTLS13,
		Certificates:           []tls.Certificate{{Certificate: [][]byte{der}, PrivateKey: key}},
		SessionTicketsDisabled: true,
	}
	return client, server
}

// TestTLSWriteDeadlineAnswers tests the IsTemporary and IsTimeout
// functions with the error a crypto/tls connection returns for a write
// past its deadline.
func TestTLSWriteDeadlineAnswers(t *testing.T) {
	if runtime.Compiler == "tinygo" {
		t.Skip("TinyGo's crypto/tls leaves TLS to the network device")
	}
	err := newTLSWriteDeadlineError(t)
	core.AssertFalse(t, core.IsTemporary(err), "IsTemporary")
	core.AssertTrue(t, core.IsTimeout(err), "IsTimeout")
}

// stdErrorAnswersTestCase is a test case for the IsTemporary and
// IsTimeout functions with an error the standard library returns, bare
// or wrapped as the standard library wraps it.
type stdErrorAnswersTestCase struct {
	err           error
	name          string
	wantTemporary bool
	wantTimeout   bool
}

func newStdErrorAnswersTestCase(name string, err error,
	wantTemporary, wantTimeout bool) stdErrorAnswersTestCase {
	return stdErrorAnswersTestCase{
		err:           err,
		name:          name,
		wantTemporary: wantTemporary,
		wantTimeout:   wantTimeout,
	}
}

// newTemporaryTimeoutCase declares a row for an error that is temporary
// and a timeout.
func newTemporaryTimeoutCase(name string, err error) stdErrorAnswersTestCase {
	return newStdErrorAnswersTestCase(name, err, true, true)
}

// newTemporaryNotTimeoutCase declares a row for an error that is
// temporary but not a timeout.
func newTemporaryNotTimeoutCase(name string, err error) stdErrorAnswersTestCase {
	return newStdErrorAnswersTestCase(name, err, true, false)
}

// newNotTemporaryNotTimeoutCase declares a row for an error that is
// neither temporary nor a timeout.
func newNotTemporaryNotTimeoutCase(name string, err error) stdErrorAnswersTestCase {
	return newStdErrorAnswersTestCase(name, err, false, false)
}

func (tc stdErrorAnswersTestCase) Name() string {
	return tc.name
}

func (tc stdErrorAnswersTestCase) Test(t *testing.T) {
	core.AssertEqual(t, tc.wantTemporary, core.IsTemporary(tc.err), "IsTemporary")
	core.AssertEqual(t, tc.wantTimeout, core.IsTimeout(tc.err), "IsTimeout")
}

func stdErrorAnswersTestCases() []stdErrorAnswersTestCase {
	return core.S(
		newTemporaryTimeoutCase("os.ErrDeadlineExceeded", os.ErrDeadlineExceeded),
		newTemporaryTimeoutCase("os.ErrDeadlineExceeded in OpError",
			newOpError("read", os.ErrDeadlineExceeded)),
		newTemporaryTimeoutCase("os.ErrDeadlineExceeded in PathError",
			newPathError("read", os.ErrDeadlineExceeded)),
		newTemporaryTimeoutCase("context.DeadlineExceeded", context.DeadlineExceeded),
		newTemporaryTimeoutCase("ETIMEDOUT in SyscallError in OpError",
			newSyscallOpError("read", syscall.ETIMEDOUT)),
		newTemporaryTimeoutCase("wrapped context.DeadlineExceeded in PathError",
			newPathError("read", fmt.Errorf("wrapped: %w", context.DeadlineExceeded))),
		newTemporaryTimeoutCase("wrapped context.DeadlineExceeded in DNSError",
			newDNSError(fmt.Errorf("wrapped: %w", context.DeadlineExceeded))),
		newTemporaryTimeoutCase("wrapped context.DeadlineExceeded in DNSError in OpError",
			newOpError("dial", newDNSError(fmt.Errorf("wrapped: %w", context.DeadlineExceeded)))),

		newTemporaryNotTimeoutCase("EINTR", syscall.EINTR),
		newTemporaryNotTimeoutCase("EINTR in SyscallError in OpError",
			newSyscallOpError("read", syscall.EINTR)),
		newTemporaryNotTimeoutCase("EMFILE", syscall.EMFILE),
		newTemporaryNotTimeoutCase("EMFILE in SyscallError in OpError",
			newSyscallOpError("accept", syscall.EMFILE)),
		newTemporaryNotTimeoutCase("connection reset from accept in SyscallError in OpError",
			newSyscallOpError("accept", connectionReset)),
		newTemporaryNotTimeoutCase("connection aborted from accept in SyscallError in OpError",
			newSyscallOpError("accept", connectionAborted)),
		newTemporaryNotTimeoutCase("EMFILE in SyscallError",
			os.NewSyscallError("pipe2", syscall.EMFILE)),
		newTemporaryNotTimeoutCase("EMFILE in PathError",
			newPathError("open", syscall.EMFILE)),
		newTemporaryNotTimeoutCase("wrapped EMFILE in url.Error",
			newURLError("Get", fmt.Errorf("wrapped: %w", syscall.EMFILE))),
		newTemporaryNotTimeoutCase("wrapped EMFILE in OpError",
			newOpError("dial", fmt.Errorf("wrapped: %w", syscall.EMFILE))),

		newNotTemporaryNotTimeoutCase("context.Canceled", context.Canceled),
		newNotTemporaryNotTimeoutCase("context.Canceled in DNSError",
			newDNSError(context.Canceled)),
		newNotTemporaryNotTimeoutCase("host not found in DNSError",
			newDNSNotFoundError()),
		newNotTemporaryNotTimeoutCase("io.EOF", io.EOF),
		newNotTemporaryNotTimeoutCase("net.ErrClosed", net.ErrClosed),
		newNotTemporaryNotTimeoutCase("net.ErrClosed in OpError",
			newOpError("read", net.ErrClosed)),
		newNotTemporaryNotTimeoutCase("ECONNRESET in SyscallError in OpError",
			newSyscallOpError("read", syscall.ECONNRESET)),
		newNotTemporaryNotTimeoutCase("EINVAL from accept in SyscallError in OpError",
			newSyscallOpError("accept", syscall.EINVAL)),
		newNotTemporaryNotTimeoutCase("ENOENT in PathError",
			newPathError("open", syscall.ENOENT)),
		newNotTemporaryNotTimeoutCase("ECHILD in SyscallError",
			os.NewSyscallError("wait", syscall.ECHILD)),
	)
}

// TestStdErrorAnswers tests the IsTemporary and IsTimeout functions with
// errors the standard library returns.
func TestStdErrorAnswers(t *testing.T) {
	core.RunTestCases(t, stdErrorAnswersTestCases())
}

// emptyMessageError returns "" from Error() so that WrappedError.Error()
// takes the `s == ""` branch and falls back to the wrapper's note.
type emptyMessageError struct{}

func (emptyMessageError) Error() string { return "" }

// Types that implement only one of Unwrap/Errors/IsTemporary/IsTimeout
// to exercise the non-first branches of the type switches.

type errorsOnlyError struct{ errs []error }

func (*errorsOnlyError) Error() string     { return "errors-only" }
func (e *errorsOnlyError) Errors() []error { return e.errs }

type singleUnwrapError struct{ inner error }

func (*singleUnwrapError) Error() string   { return "single-unwrap" }
func (e *singleUnwrapError) Unwrap() error { return e.inner }

type isTemporaryOnlyError struct{}

func (*isTemporaryOnlyError) Error() string     { return "is-temporary-only" }
func (*isTemporaryOnlyError) IsTemporary() bool { return true }

type isTimeoutOnlyError struct{}

func (*isTimeoutOnlyError) Error() string   { return "is-timeout-only" }
func (*isTimeoutOnlyError) IsTimeout() bool { return true }

// wrappedErrorTestCase exercises WrappedError.Error and Unwrap,
// including the nil-receiver, nil-cause and empty-cause fallback
// branches.
type wrappedErrorTestCase struct {
	err        *core.WrappedError
	wantUnwrap error
	name       string
	wantError  string
}

func newWrappedErrorTestCase(name string, err *core.WrappedError,
	wantError string, wantUnwrap error) wrappedErrorTestCase {
	return wrappedErrorTestCase{
		err:        err,
		name:       name,
		wantError:  wantError,
		wantUnwrap: wantUnwrap,
	}
}

// newWrappedErrorTestCaseWrap declares a row over what Wrap builds from
// cause and note, which unwraps to cause.
func newWrappedErrorTestCaseWrap(name string, cause error,
	note, wantError string) wrappedErrorTestCase {
	err := core.MustT[*core.WrappedError](core.Wrap(cause, note))
	return newWrappedErrorTestCase(name, err, wantError, cause)
}

func (tc wrappedErrorTestCase) Name() string { return tc.name }

func (tc wrappedErrorTestCase) Test(t *testing.T) {
	core.AssertEqual(t, tc.wantError, tc.err.Error(), "WrappedError.Error")
	if tc.wantUnwrap == nil {
		core.AssertNil(t, tc.err.Unwrap(), "WrappedError.Unwrap")
		return
	}
	core.AssertErrorIs(t, tc.err.Unwrap(), tc.wantUnwrap, "WrappedError.Unwrap")
}

func wrappedErrorTestCases() []wrappedErrorTestCase {
	empty := emptyMessageError{}
	var nilError *core.WrappedError
	return core.S(
		newWrappedErrorTestCase("nil receiver", nil, "", nil),
		newWrappedErrorTestCase("nil cause", &core.WrappedError{}, "", nil),
		newWrappedErrorTestCaseWrap("empty cause", empty, "note", "note"),
		newWrappedErrorTestCaseWrap("typed nil cause", nilError, "note", "note"),
	)
}

// TestWrappedError covers the behaviour of WrappedError's methods across
// their main branches.
func TestWrappedError(t *testing.T) {
	core.RunTestCases(t, wrappedErrorTestCases())
}

// unwrapBranchesTestCase covers the three arms of the type switch Unwrap
// reads a layer through, plus the default branch, asserting that the
// returned slice contains the expected inner error(s) and has no room
// past them.
type unwrapBranchesTestCase struct {
	err       error
	name      string
	wantInner []error
}

func newUnwrapBranchesTestCase(name string, err error,
	wantInner []error) unwrapBranchesTestCase {
	return unwrapBranchesTestCase{err: err, name: name, wantInner: wantInner}
}

func (tc unwrapBranchesTestCase) Name() string { return tc.name }

func (tc unwrapBranchesTestCase) Test(t *testing.T) {
	got := core.Unwrap(tc.err)
	core.AssertSliceEqual(t, tc.wantInner, got, "Unwrap")
	core.AssertEqual(t, len(got), cap(got), "capacity")
}

// makeErrorsWithRoom returns errs in a slice with room past them, as one
// grown by append has.
func makeErrorsWithRoom(errs ...error) []error {
	return append(make([]error, 0, len(errs)+1), errs...)
}

func unwrapBranchesTestCases() []unwrapBranchesTestCase {
	inner := errors.New("inner")
	return core.S(
		newUnwrapBranchesTestCase("Unwrap []error branch",
			&core.CompoundError{Errs: []error{inner}}, []error{inner}),
		newUnwrapBranchesTestCase("Unwrap []error branch with nil",
			&core.CompoundError{Errs: []error{nil, inner}}, []error{inner}),
		newUnwrapBranchesTestCase("Unwrap []error branch with room",
			&core.CompoundError{Errs: makeErrorsWithRoom(inner)}, []error{inner}),
		newUnwrapBranchesTestCase("Unwrap []error branch, empty",
			&core.CompoundError{Errs: []error{}}, nil),
		newUnwrapBranchesTestCase("Errors() branch",
			&errorsOnlyError{errs: []error{inner}}, []error{inner}),
		newUnwrapBranchesTestCase("Unwrap error branch",
			&singleUnwrapError{inner: inner}, []error{inner}),
		newUnwrapBranchesTestCase("Unwrap error branch with nil",
			&singleUnwrapError{}, nil),
		newUnwrapBranchesTestCase("default branch",
			errors.New("plain"), nil),
	)
}

// TestUnwrapBranches tests that Unwrap reaches the three arms of the type
// switch it reads a layer through, and the default branch.
func TestUnwrapBranches(t *testing.T) {
	core.RunTestCases(t, unwrapBranchesTestCases())
}

// TestUnwrapLeavesSlice checks that Unwrap leaves the slice of the error
// it unwraps as it was, nil entries included.
func TestUnwrapLeavesSlice(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	ce := &core.CompoundError{Errs: []error{err1, nil, err2}}

	core.Unwrap(ce)
	core.AssertSliceEqual(t, []error{err1, nil, err2}, ce.Errs, "Errs")
}

// TestUnwrapSharesSlice checks that, without nil entries to drop,
// Unwrap returns the error's own slice.
func TestUnwrapSharesSlice(t *testing.T) {
	ce := &core.CompoundError{Errs: []error{errors.New("error 1"), errors.New("error 2")}}
	core.AssertSame(t, ce.Errs, core.Unwrap(ce), "slice")
}

// TestUnwrapConcurrent unwraps one joined error from two goroutines, so
// the race detector sees any write Unwrap makes into it, and checks what
// each got.
func TestUnwrapConcurrent(t *testing.T) {
	err1 := errors.New("error 1")
	err2 := errors.New("error 2")
	err := errors.Join(err1, err2)

	var got [2][]error
	var wg sync.WaitGroup
	for i := range got {
		wg.Go(func() { got[i] = core.Unwrap(err) })
	}
	wg.Wait()

	for i := range got {
		core.AssertSliceEqual(t, []error{err1, err2}, got[i], "goroutine %d", i)
	}
}

// TestErrInvalidAlias tests that ErrInvalid is an alias of the standard
// sentinel, so errors.Is matches across the boundary and the message text
// is unchanged.
func TestErrInvalidAlias(t *testing.T) {
	core.AssertSame(t, fs.ErrInvalid, core.ErrInvalid, "fs.ErrInvalid identity")
	core.AssertErrorIs(t, core.ErrInvalid, os.ErrInvalid, "os.ErrInvalid match")
	core.AssertErrorIs(t, os.ErrInvalid, core.ErrInvalid, "reverse match")
	core.AssertEqual(t, "invalid argument", core.ErrInvalid.Error(), "message")
}

// TestErrUnsupportedAlias tests that ErrUnsupported is an alias of the
// standard sentinel, so errors.Is matches across the boundary in both
// directions. A gap in the code is not an unsupported operation, so
// ErrNotImplemented and ErrTODO stay out of its chain.
func TestErrUnsupportedAlias(t *testing.T) {
	core.AssertSame(t, errors.ErrUnsupported, core.ErrUnsupported, "errors.ErrUnsupported identity")
	core.AssertErrorIs(t, core.Wrap(errors.ErrUnsupported, "note"), core.ErrUnsupported, "match")
	core.AssertErrorIs(t, core.Wrap(core.ErrUnsupported, "note"), errors.ErrUnsupported, "reverse match")

	core.AssertNotErrorIs(t, core.ErrNotImplemented, core.ErrUnsupported, "ErrNotImplemented apart")
	core.AssertNotErrorIs(t, core.ErrTODO, core.ErrUnsupported, "ErrTODO apart")
}

// TestErrTODO tests that ErrTODO is an ErrNotImplemented, so errors.Is
// matches it as one.
func TestErrTODO(t *testing.T) {
	core.AssertErrorIs(t, core.ErrTODO, core.ErrNotImplemented, "ErrNotImplemented match")
}
