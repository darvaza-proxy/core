package core_test

import (
	"errors"
	"fmt"
	"testing"

	"darvaza.org/core"
)

// Compile-time verification that test case types implement TestCase interface
var (
	_ core.TestCase = asRecoveredTestCase{}
	_ core.TestCase = catcherDoTestCase{}
	_ core.TestCase = catcherTryTestCase{}
	_ core.TestCase = catcherAbortTestCase{}
	_ core.TestCase = catchTestCase{}
	_ core.TestCase = mustTestCase[int]{}
	_ core.TestCase = maybeTestCase[int]{}
	_ core.TestCase = mustOKTestCase[int]{}
	_ core.TestCase = maybeOKTestCase[int]{}
	_ core.TestCase = mustTTestCase[int]{}
	_ core.TestCase = maybeTTestCase[int]{}
)

// asRecoveredTestCase states what AsRecovered wraps a payload in: a
// Recovered carrying that same payload, with a string converted to an
// error of the same text. A nil input and an already-recovered value
// are neither of them payloads being wrapped, and have their own tests.
type asRecoveredTestCase struct {
	input any
	name  string

	wantConverted bool
}

func newAsRecoveredTestCase(name string, input any) asRecoveredTestCase {
	return asRecoveredTestCase{
		input:         input,
		name:          name,
		wantConverted: false,
	}
}

// newAsRecoveredTestCaseString declares a row whose payload is a string,
// so the value recovered is an error carrying that same text.
func newAsRecoveredTestCaseString(name, payload string) asRecoveredTestCase {
	return asRecoveredTestCase{
		input:         payload,
		name:          name,
		wantConverted: true,
	}
}

func asRecoveredTestCases() []asRecoveredTestCase {
	testErr := errors.New("test error")

	return []asRecoveredTestCase{
		newAsRecoveredTestCaseString("string payload", "test panic"),
		newAsRecoveredTestCase("named string payload", namedString("test panic")),
		newAsRecoveredTestCase("error payload", testErr),
		newAsRecoveredTestCase("int payload", 42),
	}
}

func (tc asRecoveredTestCase) Name() string { return tc.name }

func (tc asRecoveredTestCase) Test(t *testing.T) {
	rec := core.AssertMustTypeIs[core.Recovered](t, core.AsRecovered(tc.input), "result")

	got := rec.Recovered()
	if tc.wantConverted {
		err := core.AssertMustTypeIs[error](t, got, "payload is an error")
		got = err.Error()
	}

	core.AssertEqual(t, tc.input, got, "payload")
}

func TestAsRecovered(t *testing.T) {
	core.RunTestCases(t, asRecoveredTestCases())
}

func TestAsRecoveredNil(t *testing.T) {
	core.AssertNil(t, core.AsRecovered(nil), "result")
}

// TestAsRecoveredPassThrough states that AsRecovered hands back a value
// that is already Recovered rather than wrapping it a second time.
func TestAsRecoveredPassThrough(t *testing.T) {
	var rec core.Recovered = core.NewPanicError(0, "wrapped error")

	core.AssertSame(t, rec, core.AsRecovered(rec), "result")
}

// catcherDoTestCase states what Catcher.Do reports for a function that
// returns an error, nil included, or panics with a payload: the error
// itself, or a Recovered carrying the payload, with a string converted
// to an error of the same text.
type catcherDoTestCase struct {
	payload any
	err     error
	name    string

	wantPanic     bool
	wantConverted bool
}

// newCatcherDoTestCase declares a row whose function returns err.
func newCatcherDoTestCase(name string, err error) catcherDoTestCase {
	return catcherDoTestCase{
		payload:       nil,
		err:           err,
		name:          name,
		wantPanic:     false,
		wantConverted: false,
	}
}

// newCatcherDoTestCasePanic declares a row whose function panics with
// payload, which comes back as it is.
func newCatcherDoTestCasePanic(name string, payload any) catcherDoTestCase {
	if payload == nil {
		panic("catcherDoTestCase: a panic row states its payload")
	}

	return catcherDoTestCase{
		payload:       payload,
		err:           nil,
		name:          name,
		wantPanic:     true,
		wantConverted: false,
	}
}

// newCatcherDoTestCasePanicString declares a row whose function panics
// with a string, which comes back as an error carrying that same text.
func newCatcherDoTestCasePanicString(name, payload string) catcherDoTestCase {
	return catcherDoTestCase{
		payload:       payload,
		err:           nil,
		name:          name,
		wantPanic:     true,
		wantConverted: true,
	}
}

func catcherDoTestCases() []catcherDoTestCase {
	return []catcherDoTestCase{
		newCatcherDoTestCase("successful function", nil),
		newCatcherDoTestCase("function returns error", core.ErrSentinelForTest),
		newCatcherDoTestCasePanicString("function panics with string",
			"test panic"),
		newCatcherDoTestCasePanic("function panics with named string",
			namedString("test panic")),
		newCatcherDoTestCasePanic("function panics with error", core.ErrSentinelForTest),
		newCatcherDoTestCasePanic("function panics with int", 42),
		newCatcherDoTestCasePanic("function panics with float", 3.14),
	}
}

func (tc catcherDoTestCase) Name() string {
	return tc.name
}

// fn is the function the row hands Catcher.Do.
func (tc catcherDoTestCase) fn() error {
	if tc.wantPanic {
		panic(tc.payload)
	}
	return tc.err
}

func (tc catcherDoTestCase) Test(t *testing.T) {
	var catcher core.Catcher
	err := catcher.Do(tc.fn)
	if !tc.wantPanic {
		core.AssertSame(t, tc.err, err, "error")
		return
	}

	rec := core.AssertMustTypeIs[core.Recovered](t, err, "result")

	got := rec.Recovered()
	if tc.wantConverted {
		payload := core.AssertMustTypeIs[error](t, got, "payload type")
		got = payload.Error()
	}

	core.AssertEqual(t, tc.payload, got, "payload")
}

func TestCatcherDo(t *testing.T) {
	core.RunTestCases(t, catcherDoTestCases())
}

func TestCatcherDoNil(t *testing.T) {
	var catcher core.Catcher

	core.AssertNoError(t, catcher.Do(nil), "result")
}

// TestCatcherDoPassThrough states that Catcher.Do hands back a payload
// that is already Recovered rather than wrapping it a second time.
func TestCatcherDoPassThrough(t *testing.T) {
	var catcher core.Catcher
	var rec core.Recovered = core.NewPanicError(0, core.ErrSentinelForTest)

	err := catcher.Do(func() error {
		panic(rec)
	})

	core.AssertSame(t, rec, err, "result")
}

// catcherTryTestCase states what Catcher.Try does with a function that
// returns an error, nil included, or panics with a payload: the error
// comes back with nothing stored, and a panic returns nil and stores a
// Recovered carrying the payload, with a string converted to an error
// of the same text.
type catcherTryTestCase struct {
	payload any
	err     error
	name    string

	wantPanic     bool
	wantConverted bool
}

// newCatcherTryTestCase declares a row whose function returns err.
func newCatcherTryTestCase(name string, err error) catcherTryTestCase {
	return catcherTryTestCase{
		payload:       nil,
		err:           err,
		name:          name,
		wantPanic:     false,
		wantConverted: false,
	}
}

// newCatcherTryTestCasePanic declares a row whose function panics with
// payload, which is stored as it is.
func newCatcherTryTestCasePanic(name string, payload any) catcherTryTestCase {
	if payload == nil {
		panic("catcherTryTestCase: a panic row states its payload")
	}

	return catcherTryTestCase{
		payload:       payload,
		err:           nil,
		name:          name,
		wantPanic:     true,
		wantConverted: false,
	}
}

// newCatcherTryTestCasePanicString declares a row whose function panics
// with a string, which is stored as an error carrying that same text.
func newCatcherTryTestCasePanicString(name, payload string) catcherTryTestCase {
	return catcherTryTestCase{
		payload:       payload,
		err:           nil,
		name:          name,
		wantPanic:     true,
		wantConverted: true,
	}
}

func catcherTryTestCases() []catcherTryTestCase {
	return []catcherTryTestCase{
		newCatcherTryTestCase("successful function", nil),
		newCatcherTryTestCase("function returns error", core.ErrSentinelForTest),
		newCatcherTryTestCasePanicString("function panics with string",
			"test panic"),
		newCatcherTryTestCasePanic("function panics with named string",
			namedString("test panic")),
		newCatcherTryTestCasePanic("function panics with error", core.ErrSentinelForTest),
		newCatcherTryTestCasePanic("function panics with int", 42),
		newCatcherTryTestCasePanic("function panics with float", 3.14),
	}
}

func (tc catcherTryTestCase) Name() string {
	return tc.name
}

// fn is the function the row hands Catcher.Try.
func (tc catcherTryTestCase) fn() error {
	if tc.wantPanic {
		panic(tc.payload)
	}
	return tc.err
}

func (tc catcherTryTestCase) Test(t *testing.T) {
	var catcher core.Catcher
	err := catcher.Try(tc.fn)
	rec := catcher.Recovered()
	if !tc.wantPanic {
		core.AssertSame(t, tc.err, err, "error")
		core.AssertNil(t, rec, "recovered")
		return
	}

	core.AssertNoError(t, err, "error")
	core.AssertMustNotNil(t, rec, "recovered")

	got := rec.Recovered()
	if tc.wantConverted {
		payload := core.AssertMustTypeIs[error](t, got, "payload type")
		got = payload.Error()
	}

	core.AssertEqual(t, tc.payload, got, "payload")
}

func TestCatcherTry(t *testing.T) {
	core.RunTestCases(t, catcherTryTestCases())
}

func TestCatcherTryNil(t *testing.T) {
	var catcher core.Catcher

	core.AssertNoError(t, catcher.Try(nil), "result")
	core.AssertNil(t, catcher.Recovered(), "recovered")
}

// TestCatcherTryPassThrough states that Catcher.Try stores a payload that
// is already Recovered rather than wrapping it a second time.
func TestCatcherTryPassThrough(t *testing.T) {
	var catcher core.Catcher
	var rec core.Recovered = core.NewPanicError(0, core.ErrSentinelForTest)

	err := catcher.Try(func() error {
		panic(rec)
	})

	core.AssertNoError(t, err, "result")
	core.AssertSame(t, rec, catcher.Recovered(), "recovered")
}

func TestCatcherRecovered(t *testing.T) {
	var catcher core.Catcher

	// Initially no panic
	recovered := catcher.Recovered()
	core.AssertNil(t, recovered, "initially nil recovered")

	// After panic
	err := catcher.Try(func() error {
		panic("test panic")
	})
	core.AssertNoError(t, err, "result")

	recovered = catcher.Recovered()
	core.AssertMustNotNil(t, recovered, "recovered panic after Try")

	// A string payload comes back as an error carrying it
	payload := core.AssertMustTypeIs[error](t, recovered.Recovered(), "payload type")
	core.AssertEqual(t, "test panic", payload.Error(), "message")
}

func TestCatcherConcurrent(t *testing.T) {
	var catcher core.Catcher

	// Each goroutine hands back what Try returned
	done := make(chan error, 2)

	// Both goroutines panic
	go func() {
		done <- catcher.Try(func() error {
			panic("first panic")
		})
	}()

	go func() {
		done <- catcher.Try(func() error {
			panic("second panic")
		})
	}()

	// Wait for both goroutines to complete
	core.AssertNoError(t, <-done, "result")
	core.AssertNoError(t, <-done, "result")

	recovered := catcher.Recovered()
	core.AssertMustNotNil(t, recovered, "concurrent recovered panic")

	// Whichever panic was stored, it was one of the two
	payload := core.AssertMustTypeIs[error](t, recovered.Recovered(), "payload type")
	msg := payload.Error()
	core.AssertTrue(t, core.SliceContains(core.S("first panic", "second panic"), msg),
		"%q stored", msg)
}

// callerRecovered is a caller's own type implementing Recovered, which
// AsRecovered passes through as it does a *PanicError.
type callerRecovered struct {
	payload any
}

func (r callerRecovered) Error() string  { return fmt.Sprint(r.payload) }
func (r callerRecovered) Recovered() any { return r.payload }

// TestCatcherFirstPanicWins states that the first panic caught survives:
// a later one, whatever type of Recovered it arrives as, does not replace
// it.
func TestCatcherFirstPanicWins(t *testing.T) {
	var catcher core.Catcher

	first := core.NewPanicError(0, "first")
	_ = catcher.Try(func() error { panic(first) })
	core.AssertSame(t, first, catcher.Recovered(), "first panic")

	later := callerRecovered{payload: "later"}
	core.AssertNoPanic(t, func() {
		_ = catcher.Try(func() error { panic(later) })
	}, "later panic")
	core.AssertSame(t, first, catcher.Recovered(), "first panic kept")
}

// catcherAbortTestCase states what Catcher.Try does with what fn does
// to the test through MockT: an abort is not a panic, so it passes
// through to MockT.Run and cuts the body short after Try, and the
// Catcher records nothing either way.
type catcherAbortTestCase struct {
	fn         func(core.T)
	name       string
	wantErrors int
	wantLogs   int

	wantAborted bool
	wantFailed  bool
	wantSkipped bool
}

func (tc catcherAbortTestCase) Name() string {
	return tc.name
}

func (tc catcherAbortTestCase) Test(t *testing.T) {
	var catcher core.Catcher
	var continued bool
	mock := &core.MockT{}
	ok := mock.Run(tc.name, func(mt core.T) {
		_ = catcher.Try(func() error {
			tc.fn(mt)
			return nil
		})
		continued = true
	})

	core.AssertEqual(t, !tc.wantFailed, ok, "passed")
	core.AssertEqual(t, tc.wantFailed, mock.Failed(), "failed")
	core.AssertEqual(t, tc.wantSkipped, mock.Skipped(), "skipped")
	core.AssertEqual(t, !tc.wantAborted, continued, "continued")
	core.AssertEqual(t, tc.wantErrors, mock.NumErrors(), "errors")
	core.AssertEqual(t, tc.wantLogs, mock.NumLogs(), "logs")
	core.AssertNil(t, catcher.Recovered(), "recovered")
}

// newCatcherAbortTestCase is a row whose abort fails the test and cuts
// it short, recording wantErrors on the way.
func newCatcherAbortTestCase(name string, abort func(core.T),
	wantErrors int) catcherAbortTestCase {
	return catcherAbortTestCase{
		fn:          abort,
		name:        name,
		wantErrors:  wantErrors,
		wantLogs:    0,
		wantAborted: true,
		wantFailed:  true,
		wantSkipped: false,
	}
}

// newCatcherAbortTestCaseContinues is a row whose function fails the
// test without cutting it short, recording wantErrors on the way.
func newCatcherAbortTestCaseContinues(name string, fn func(core.T),
	wantErrors int) catcherAbortTestCase {
	return catcherAbortTestCase{
		fn:          fn,
		name:        name,
		wantErrors:  wantErrors,
		wantLogs:    0,
		wantAborted: false,
		wantFailed:  true,
		wantSkipped: false,
	}
}

// newCatcherAbortTestCaseSkips is a row whose abort skips the test,
// recording wantLogs on the way.
func newCatcherAbortTestCaseSkips(name string, abort func(core.T),
	wantLogs int) catcherAbortTestCase {
	return catcherAbortTestCase{
		fn:          abort,
		name:        name,
		wantErrors:  0,
		wantLogs:    wantLogs,
		wantAborted: true,
		wantFailed:  false,
		wantSkipped: true,
	}
}

// newCatcherAbortTestCaseFailsSkips is a row whose abort fails the test
// and then skips it, recording wantErrors and wantLogs on the way.
func newCatcherAbortTestCaseFailsSkips(name string, abort func(core.T),
	wantErrors, wantLogs int) catcherAbortTestCase {
	return catcherAbortTestCase{
		fn:          abort,
		name:        name,
		wantErrors:  wantErrors,
		wantLogs:    wantLogs,
		wantAborted: true,
		wantFailed:  true,
		wantSkipped: true,
	}
}

var catcherAbortTestCases = core.S(
	newCatcherAbortTestCaseContinues("Fail", func(mt core.T) { mt.Fail() }, 0),
	newCatcherAbortTestCase("FailNow", func(mt core.T) { mt.FailNow() }, 0),
	newCatcherAbortTestCase("Fatal", func(mt core.T) { mt.Fatal("fatal") }, 1),
	newCatcherAbortTestCaseSkips("SkipNow", func(mt core.T) { mt.SkipNow() }, 0),
	newCatcherAbortTestCaseSkips("Skip", func(mt core.T) { mt.Skip("skip") }, 1),
	newCatcherAbortTestCaseFailsSkips("Fail then SkipNow",
		func(mt core.T) { mt.Fail(); mt.SkipNow() }, 0, 0),
)

func TestCatcherAbort(t *testing.T) {
	core.RunTestCases(t, catcherAbortTestCases)
}

// TestCatcherDoAbort states that Catcher.Do reaches fn through Try, so an
// abort inside it passes on to MockT.Run as well, and the Catcher records
// nothing.
func TestCatcherDoAbort(t *testing.T) {
	var catcher core.Catcher
	var continued bool
	mock := &core.MockT{}
	ok := mock.Run("Do", func(mt core.T) {
		_ = catcher.Do(func() error {
			mt.FailNow()
			return nil
		})
		continued = true
	})

	core.AssertFalse(t, ok, "passed")
	core.AssertTrue(t, mock.Failed(), "failed")
	core.AssertFalse(t, continued, "continued")
	core.AssertEqual(t, 0, mock.NumErrors(), "errors")
	core.AssertEqual(t, 0, mock.NumLogs(), "logs")
	core.AssertNil(t, catcher.Recovered(), "recovered")
}

// TestCatchAbort states that Catch reaches fn through a Catcher, so an
// abort inside it passes on to MockT.Run as well.
func TestCatchAbort(t *testing.T) {
	var continued bool
	mock := &core.MockT{}
	ok := mock.Run("Catch", func(mt core.T) {
		_ = core.Catch(func() error {
			mt.FailNow()
			return nil
		})
		continued = true
	})

	core.AssertFalse(t, ok, "passed")
	core.AssertTrue(t, mock.Failed(), "failed")
	core.AssertFalse(t, continued, "continued")
	core.AssertEqual(t, 0, mock.NumErrors(), "errors")
	core.AssertEqual(t, 0, mock.NumLogs(), "logs")
}

// catchTestCase states what Catch reports for a function that returns an
// error, nil included, or panics with a payload: the error itself, or a
// Recovered carrying the payload, with a string converted to an error of
// the same text.
type catchTestCase struct {
	payload any
	err     error
	name    string

	wantPanic     bool
	wantConverted bool
}

// newCatchTestCase declares a row whose function returns err.
func newCatchTestCase(name string, err error) catchTestCase {
	return catchTestCase{
		payload:       nil,
		err:           err,
		name:          name,
		wantPanic:     false,
		wantConverted: false,
	}
}

// newCatchTestCasePanic declares a row whose function panics with
// payload, which comes back as it is.
func newCatchTestCasePanic(name string, payload any) catchTestCase {
	if payload == nil {
		panic("catchTestCase: a panic row states its payload")
	}

	return catchTestCase{
		payload:       payload,
		err:           nil,
		name:          name,
		wantPanic:     true,
		wantConverted: false,
	}
}

// newCatchTestCasePanicString declares a row whose function panics with
// a string, which comes back as an error carrying that same text.
func newCatchTestCasePanicString(name, payload string) catchTestCase {
	return catchTestCase{
		payload:       payload,
		err:           nil,
		name:          name,
		wantPanic:     true,
		wantConverted: true,
	}
}

func catchTestCases() []catchTestCase {
	return []catchTestCase{
		newCatchTestCase("successful function", nil),
		newCatchTestCase("function returns error", core.ErrSentinelForTest),
		newCatchTestCasePanicString("function panics with string",
			"test panic"),
		newCatchTestCasePanic("function panics with named string",
			namedString("test panic")),
		newCatchTestCasePanic("function panics with error", core.ErrSentinelForTest),
		newCatchTestCasePanic("function panics with int", 42),
		newCatchTestCasePanic("function panics with float", 3.14),
	}
}

func (tc catchTestCase) Name() string {
	return tc.name
}

// fn is the function the row hands Catch.
func (tc catchTestCase) fn() error {
	if tc.wantPanic {
		panic(tc.payload)
	}
	return tc.err
}

func (tc catchTestCase) Test(t *testing.T) {
	err := core.Catch(tc.fn)
	if !tc.wantPanic {
		core.AssertSame(t, tc.err, err, "error")
		return
	}

	rec := core.AssertMustTypeIs[core.Recovered](t, err, "result")

	got := rec.Recovered()
	if tc.wantConverted {
		payload := core.AssertMustTypeIs[error](t, got, "payload type")
		got = payload.Error()
	}

	core.AssertEqual(t, tc.payload, got, "payload")
}

func TestCatch(t *testing.T) {
	core.RunTestCases(t, catchTestCases())
}

func TestCatchNil(t *testing.T) {
	core.AssertNoError(t, core.Catch(nil), "result")
}

// TestCatchPassThrough states that Catch hands back a payload that is
// already Recovered rather than wrapping it a second time.
func TestCatchPassThrough(t *testing.T) {
	var rec core.Recovered = core.NewPanicError(0, core.ErrSentinelForTest)

	err := core.Catch(func() error {
		panic(rec)
	})

	core.AssertSame(t, rec, err, "result")
}

var _ core.TestCase = catchStackTestCase{}

// catchStackTestCase states where the stack of a panic Catch recovers
// starts: at the function that panicked, past the runtime's frames.
type catchStackTestCase struct {
	fn       func() error
	name     string
	wantFunc string
}

func newCatchStackTestCase(name string, fn func() error,
	wantFunc string) catchStackTestCase {
	return catchStackTestCase{
		fn:       fn,
		name:     name,
		wantFunc: wantFunc,
	}
}

func (tc catchStackTestCase) Name() string {
	return tc.name
}

func (tc catchStackTestCase) Test(t *testing.T) {
	_ = assertTopFrameIs(t, core.Catch(tc.fn), tc.wantFunc, 2)
}

// panicMapAssign writes to m, which a nil m turns into a panic the
// runtime raises.
func panicMapAssign(m map[string]int) error {
	m["key"] = 1
	return nil
}

func catchStackTestCases() []catchStackTestCase {
	return core.S(
		newCatchStackTestCase("plain panic", core.PanicPlainForTest, "PanicPlainForTest"),
		newCatchStackTestCase("runtime panic",
			func() error { return panicMapAssign(nil) }, "panicMapAssign"),
	)
}

func TestCatchStack(t *testing.T) {
	core.RunTestCases(t, catchStackTestCases())
}

// callMust calls Must and returns what came back: the value, or the
// recovered panic as an error.
func callMust[V any](value V, err error) (got V, recovered error) {
	defer func() {
		if e := core.AsRecovered(recover()); e != nil {
			recovered = e
		}
	}()

	got = core.Must(value, err)
	return got, nil
}

// mustTestCase states what Must does with a value and an error: a nil
// error returns the value untouched, and any other is raised as a panic
// behind ErrUnreachable. The value's type is the row's type parameter.
type mustTestCase[V any] struct {
	err   error
	value V
	name  string

	wantPanic bool
}

func newMustTestCase[V any](name string, value V) core.TestCase {
	return mustTestCase[V]{
		err:       nil,
		value:     value,
		name:      name,
		wantPanic: false,
	}
}

// newMustTestCasePanic declares a row whose error makes Must panic, with
// that error in the chain of what it raises.
func newMustTestCasePanic[V any](name string, value V, err error) core.TestCase {
	if err == nil {
		panic("mustTestCase: a panic row states the error it panics with")
	}

	return mustTestCase[V]{
		err:       err,
		value:     value,
		name:      name,
		wantPanic: true,
	}
}

func (tc mustTestCase[V]) Name() string {
	return tc.name
}

func (tc mustTestCase[V]) Test(t *testing.T) {
	got, recovered := callMust(tc.value, tc.err)
	if !tc.wantPanic {
		core.AssertNoError(t, recovered, "no panic")
		core.AssertEqual(t, tc.value, got, "value")
		return
	}

	panicErr := core.AssertMustTypeIs[*core.PanicError](t, recovered, "panic")
	core.AssertErrorIs(t, panicErr, core.ErrUnreachable, "ErrUnreachable in chain")
	core.AssertErrorIs(t, panicErr, tc.err, "error in chain")
	core.AssertTopFrame(t, panicErr, "callMust", "top frame")
}

func mustTestCases() []core.TestCase {
	var nilPtr *int
	slice, named := core.S(1, 2, 3), newNameStruct()

	return []core.TestCase{
		newMustTestCase("string", testHello),
		newMustTestCase("int", 42),
		newMustTestCase("bool", true),
		newMustTestCase("slice", slice),
		newMustTestCase("nil pointer", nilPtr),
		newMustTestCase("struct", named),

		newMustTestCasePanic("string with error", testHello, core.ErrSentinelForTest),
		newMustTestCasePanic("int with error", 42, core.ErrSentinelForTest),
		newMustTestCasePanic("bool with error", true, core.ErrSentinelForTest),
		newMustTestCasePanic("slice with error", slice, core.ErrSentinelForTest),
		newMustTestCasePanic("nil pointer with error", nilPtr, core.ErrSentinelForTest),
		newMustTestCasePanic("struct with error", named, core.ErrSentinelForTest),
	}
}

func TestMust(t *testing.T) {
	core.RunTestCases(t, mustTestCases())
}

// maybeTestCase states that Maybe returns its value without panicking
// whatever the error is, so the rows differ only in the value's type and
// whether an error was there to be ignored.
type maybeTestCase[V any] struct {
	err   error
	value V
	name  string
}

func newMaybeTestCase[V any](name string, value V, err error) core.TestCase {
	return maybeTestCase[V]{
		err:   err,
		value: value,
		name:  name,
	}
}

func (tc maybeTestCase[V]) Name() string {
	return tc.name
}

func (tc maybeTestCase[V]) Test(t *testing.T) {
	var got V
	err := core.Catch(func() error {
		got = core.Maybe(tc.value, tc.err)
		return nil
	})
	core.AssertNoError(t, err, "no panic")
	core.AssertEqual(t, tc.value, got, "value")
}

func maybeTestCases() []core.TestCase {
	var nilPtr *int
	slice, named := core.S(1, 2, 3), newNameStruct()

	return []core.TestCase{
		newMaybeTestCase("string with nil error", testHello, nil),
		newMaybeTestCase("string with error", testHello, core.ErrSentinelForTest),
		newMaybeTestCase("int with nil error", 42, nil),
		newMaybeTestCase("int with error", 42, core.ErrSentinelForTest),
		newMaybeTestCase("bool with nil error", true, nil),
		newMaybeTestCase("bool with error", true, core.ErrSentinelForTest),
		newMaybeTestCase("slice with nil error", slice, nil),
		newMaybeTestCase("slice with error", slice, core.ErrSentinelForTest),
		newMaybeTestCase("nil pointer with nil error", nilPtr, nil),
		newMaybeTestCase("nil pointer with error", nilPtr, core.ErrSentinelForTest),
		newMaybeTestCase("struct with nil error", named, nil),
		newMaybeTestCase("struct with error", named, core.ErrSentinelForTest),
	}
}

func TestMaybe(t *testing.T) {
	core.RunTestCases(t, maybeTestCases())
}

// callMustOK calls MustOK and returns what came back: the value, or the
// recovered panic as an error.
func callMustOK[V any](value V, ok bool) (got V, recovered error) {
	defer func() {
		if e := core.AsRecovered(recover()); e != nil {
			recovered = e
		}
	}()

	got = core.MustOK(value, ok)
	return got, nil
}

// mustOKTestCase states what MustOK does with a value and a flag: ok
// returns the value untouched, and not ok is raised as a panic behind
// ErrUnreachable. The value's type is the row's type parameter.
type mustOKTestCase[V any] struct {
	value V
	name  string
	ok    bool

	wantPanic bool
}

func newMustOKTestCase[V any](name string, value V) core.TestCase {
	return mustOKTestCase[V]{
		value:     value,
		name:      name,
		ok:        true,
		wantPanic: false,
	}
}

// newMustOKTestCasePanic declares a row whose flag makes MustOK panic.
func newMustOKTestCasePanic[V any](name string, value V) core.TestCase {
	return mustOKTestCase[V]{
		value:     value,
		name:      name,
		ok:        false,
		wantPanic: true,
	}
}

func (tc mustOKTestCase[V]) Name() string {
	return tc.name
}

func (tc mustOKTestCase[V]) Test(t *testing.T) {
	got, recovered := callMustOK(tc.value, tc.ok)
	if !tc.wantPanic {
		core.AssertNoError(t, recovered, "no panic")
		core.AssertEqual(t, tc.value, got, "value")
		return
	}

	panicErr := core.AssertMustTypeIs[*core.PanicError](t, recovered, "panic")
	core.AssertErrorIs(t, panicErr, core.ErrUnreachable, "ErrUnreachable in chain")
	core.AssertContains(t, panicErr.Error(), "operation failed", "reason")
	core.AssertTopFrame(t, panicErr, "callMustOK", "top frame")
}

func mustOKTestCases() []core.TestCase {
	var nilPtr *int
	slice, named := core.S(1, 2, 3), newNameStruct()

	return []core.TestCase{
		newMustOKTestCase("string", testHello),
		newMustOKTestCase("int", 42),
		newMustOKTestCase("bool", true),
		newMustOKTestCase("slice", slice),
		newMustOKTestCase("nil pointer", nilPtr),
		newMustOKTestCase("struct", named),

		newMustOKTestCasePanic("string not ok", testHello),
		newMustOKTestCasePanic("int not ok", 42),
		newMustOKTestCasePanic("bool not ok", false),
		newMustOKTestCasePanic("slice not ok", slice),
		newMustOKTestCasePanic("nil pointer not ok", nilPtr),
		newMustOKTestCasePanic("struct not ok", named),
	}
}

func TestMustOK(t *testing.T) {
	core.RunTestCases(t, mustOKTestCases())
}

// maybeOKTestCase states that MaybeOK returns its value without panicking
// whatever ok says, so the rows differ only in the value's type and the
// flag being ignored.
type maybeOKTestCase[V any] struct {
	value V
	name  string
	ok    bool
}

func newMaybeOKTestCase[V any](name string, value V, ok bool) core.TestCase {
	return maybeOKTestCase[V]{
		value: value,
		name:  name,
		ok:    ok,
	}
}

func (tc maybeOKTestCase[V]) Name() string {
	return tc.name
}

func (tc maybeOKTestCase[V]) Test(t *testing.T) {
	var got V
	err := core.Catch(func() error {
		got = core.MaybeOK(tc.value, tc.ok)
		return nil
	})
	core.AssertNoError(t, err, "no panic")
	core.AssertEqual(t, tc.value, got, "value")
}

func maybeOKTestCases() []core.TestCase {
	var nilPtr *int
	slice, named := core.S(1, 2, 3), newNameStruct()

	return []core.TestCase{
		newMaybeOKTestCase("string with true", testHello, true),
		newMaybeOKTestCase("string with false", testHello, false),
		newMaybeOKTestCase("int with true", 42, true),
		newMaybeOKTestCase("int with false", 42, false),
		newMaybeOKTestCase("bool with true", true, true),
		newMaybeOKTestCase("bool with false", true, false),
		newMaybeOKTestCase("slice with true", slice, true),
		newMaybeOKTestCase("slice with false", slice, false),
		newMaybeOKTestCase("nil pointer with true", nilPtr, true),
		newMaybeOKTestCase("nil pointer with false", nilPtr, false),
		newMaybeOKTestCase("struct with true", named, true),
		newMaybeOKTestCase("struct with false", named, false),
	}
}

func TestMaybeOK(t *testing.T) {
	core.RunTestCases(t, maybeOKTestCases())
}

// callMustT calls MustT and returns what came back: the value, or the
// recovered panic as an error.
func callMustT[T any](input any) (got T, recovered error) {
	defer func() {
		if e := core.AsRecovered(recover()); e != nil {
			recovered = e
		}
	}()

	got = core.MustT[T](input)
	return got, nil
}

// mustTTestCase states what MustT does for one target type: an input
// already holding the target type comes back as that type, and any other
// is raised as a panic behind ErrUnreachable, for a reason naming both
// types, the target named even when it is an interface and the zero
// result has no dynamic type to print. The target is the row's type
// parameter.
type mustTTestCase[T any] struct {
	input  any
	want   T
	name   string
	reason string

	wantPanic bool
}

func newMustTTestCase[T any](name string, input any, want T) core.TestCase {
	return mustTTestCase[T]{
		input:     input,
		want:      want,
		name:      name,
		reason:    "",
		wantPanic: false,
	}
}

// newMustTTestCasePanic declares a row whose input makes MustT panic,
// and the reason the panic gives.
func newMustTTestCasePanic[T any](name string, input any, reason string) core.TestCase {
	if reason == "" {
		panic("mustTTestCase: a panic row states the reason it panics with")
	}

	var zero T

	return mustTTestCase[T]{
		input:     input,
		want:      zero,
		name:      name,
		reason:    reason,
		wantPanic: true,
	}
}

func (tc mustTTestCase[T]) Name() string {
	return tc.name
}

func (tc mustTTestCase[T]) Test(t *testing.T) {
	got, recovered := callMustT[T](tc.input)
	if !tc.wantPanic {
		core.AssertNoError(t, recovered, "no panic")
		core.AssertEqual(t, tc.want, got, "value")
		return
	}

	panicErr := core.AssertMustTypeIs[*core.PanicError](t, recovered, "panic")
	core.AssertErrorIs(t, panicErr, core.ErrUnreachable, "ErrUnreachable in chain")
	core.AssertContains(t, panicErr.Error(), tc.reason, "reason")
	core.AssertTopFrame(t, panicErr, "callMustT", "top frame")
}

// mustTValueTestCases are the rows where the input holds the target
// type. The zero value is a result there, not the mark of a failure.
func mustTValueTestCases() []core.TestCase {
	stringer := newMockStringer("test")

	return []core.TestCase{
		newMustTTestCase[string]("string to string", testHello, testHello),
		newMustTTestCase[string]("empty string to string", "", ""),
		newMustTTestCase[int]("int to int", 42, 42),
		newMustTTestCase[int]("zero to int", 0, 0),
		newMustTTestCase[float64]("float64 to float64", 3.14, 3.14),
		newMustTTestCase[error]("error to error", core.ErrSentinelForTest, core.ErrSentinelForTest),
		newMustTTestCase[fmt.Stringer]("stringer to fmt.Stringer",
			stringer, stringer),
	}
}

// mustTPanicTestCases are the rows where it does not.
func mustTPanicTestCases() []core.TestCase {
	return []core.TestCase{
		newMustTTestCasePanic[string]("int to string", 42,
			"failed to convert int to string"),
		newMustTTestCasePanic[int]("string to int", testHello,
			"failed to convert string to int"),
		newMustTTestCasePanic[error]("string to error", "not an error",
			"failed to convert string to error"),
		newMustTTestCasePanic[fmt.Stringer]("int to fmt.Stringer", 42,
			"failed to convert int to fmt.Stringer"),
		newMustTTestCasePanic[string]("any slice to string", []any{},
			"failed to convert []any to string"),
		newMustTTestCasePanic[string]("nil to string", nil,
			"failed to convert <nil> to string"),
		newMustTTestCasePanic[int]("nil to int", nil,
			"failed to convert <nil> to int"),
		newMustTTestCasePanic[error]("nil to error", nil,
			"failed to convert <nil> to error"),
		newMustTTestCasePanic[fmt.Stringer]("nil to fmt.Stringer", nil,
			"failed to convert <nil> to fmt.Stringer"),
	}
}

func TestMustT(t *testing.T) {
	core.RunTestCases(t, mustTValueTestCases())
	core.RunTestCases(t, mustTPanicTestCases())
}

// TestMustTAllocs states that a value passed to MustT stays on the
// caller's stack.
func TestMustTAllocs(t *testing.T) {
	v := [2]uint64{1, 2}

	var got [2]uint64
	allocs := testing.AllocsPerRun(100, func() { got = core.MustT[[2]uint64](v) })
	core.AssertEqual(t, v, got, "value")
	core.AssertEqual(t, 0.0, allocs, "allocations")
}

// maybeTTestCase states what MaybeT returns for one target type: the
// input when it already holds a T, the zero value when it does not, and
// never a panic. The target is the row's type parameter.
type maybeTTestCase[T any] struct {
	input any
	want  T
	name  string
}

func newMaybeTTestCase[T any](name string, input any, want T) core.TestCase {
	return maybeTTestCase[T]{
		input: input,
		want:  want,
		name:  name,
	}
}

func (tc maybeTTestCase[T]) Name() string {
	return tc.name
}

func (tc maybeTTestCase[T]) Test(t *testing.T) {
	core.AssertEqual(t, tc.want, core.MaybeT[T](tc.input), "value")
}

func maybeTTestCases() []core.TestCase {
	testErr := errors.New("test")
	stringer := newMockStringer("test")

	return []core.TestCase{
		// the input already holds the target type
		newMaybeTTestCase[string]("string to string", "hello", "hello"),
		newMaybeTTestCase[string]("empty string to string", "", ""),
		newMaybeTTestCase[int]("int to int", 42, 42),
		newMaybeTTestCase[int]("zero to int", 0, 0),
		newMaybeTTestCase[error]("error to error", testErr, testErr),
		newMaybeTTestCase[fmt.Stringer]("stringer to fmt.Stringer", stringer,
			stringer),

		// it does not, so the zero value comes back
		newMaybeTTestCase[string]("int to string", 42, ""),
		newMaybeTTestCase[int]("string to int", "hello", 0),
		newMaybeTTestCase[error]("string to error", "not an error", nil),
		newMaybeTTestCase[fmt.Stringer]("int to fmt.Stringer", 42, nil),
		newMaybeTTestCase[string]("nil to string", nil, ""),
		newMaybeTTestCase[int]("nil to int", nil, 0),
		newMaybeTTestCase[error]("nil to error", nil, nil),
		newMaybeTTestCase[fmt.Stringer]("nil to fmt.Stringer", nil, nil),
	}
}

func TestMaybeT(t *testing.T) {
	core.RunTestCases(t, maybeTTestCases())
}

// newNameStruct returns the anonymous struct the Must and Maybe tables
// pass as their struct value.
func newNameStruct() struct{ Name string } {
	return struct{ Name string }{Name: "test"}
}

// Benchmarks
//
// These take a failed Must apart one step at a time. Catch on its own
// sets the floor. A plain panic makes AsRecovered wrap the payload, and
// Panic builds the PanicError at the panic site instead; either way one
// stack trace is captured. Must adds ErrUnreachable and its annotation on
// top of that capture. Every panic carries the same error.

var (
	errBenchPanic = errors.New("benchmark panic")
	// errBenchNil stays nil. Being a variable, it keeps the compiler from
	// folding Must's check away as it would a literal nil.
	errBenchNil error
)

func BenchmarkMust(b *testing.B) {
	for b.Loop() {
		_ = core.Must(42, errBenchNil)
	}
}

func BenchmarkCatch(b *testing.B) {
	for b.Loop() {
		_ = core.Catch(benchReturnNil)
	}
}

func BenchmarkCatchPanic(b *testing.B) {
	for b.Loop() {
		_ = core.Catch(benchPanic)
	}
}

func BenchmarkCatchPanicError(b *testing.B) {
	for b.Loop() {
		_ = core.Catch(benchPanicError)
	}
}

func BenchmarkCatchMust(b *testing.B) {
	for b.Loop() {
		_ = core.Catch(benchMustFail)
	}
}

func benchReturnNil() error { return nil }

func benchPanic() error { panic(errBenchPanic) }

func benchPanicError() error {
	core.Panic(errBenchPanic)
	return nil
}

func benchMustFail() error {
	_ = core.Must(42, errBenchPanic)
	return nil
}
