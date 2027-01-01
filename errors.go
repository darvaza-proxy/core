package core

import (
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/url"
	"os"
	"slices"
)

var (
	// ErrNotImplemented indicates a gap: an operation that could be
	// implemented but isn't.
	ErrNotImplemented = errors.New("not implemented")
	// ErrTODO indicates a gap that is meant to be closed soon. It wraps
	// ErrNotImplemented, so errors.Is matches it as one.
	ErrTODO = Wrap(ErrNotImplemented, "TODO")
	// ErrExists indicates something already exists
	ErrExists = errors.New("already exists")
	// ErrNotExists indicates something doesn't exist
	ErrNotExists = errors.New("does not exist")
	// ErrInvalid indicates an argument isn't valid. It's an alias of
	// [fs.ErrInvalid] so errors.Is matches across the boundary.
	ErrInvalid = fs.ErrInvalid
	// ErrUnsupported indicates an operation that can't reasonably be
	// implemented for the target, not a gap: a caller can fall back,
	// where ErrNotImplemented and ErrTODO report a gap in the code. It's
	// an alias of [errors.ErrUnsupported] so errors.Is matches across
	// the boundary. Wrap it with context rather than returning it bare.
	ErrUnsupported = errors.ErrUnsupported
	// ErrUnknown indicates something isn't recognized
	ErrUnknown = errors.New("unknown")
	// ErrNilReceiver indicates a method was called over a nil instance
	ErrNilReceiver = errors.New("nil receiver")
	// ErrUnreachable indicates something impossible happened
	ErrUnreachable = errors.New("unreachable")
)

var (
	_ Unwrappable = (*WrappedError)(nil)
	_ Unwrappable = (*PermanentError)(nil)
	_ net.Error   = (*PermanentError)(nil)
)

// Unwrappable represents an error that can be Unwrap() to get the cause
type Unwrappable interface {
	Error() string
	Unwrap() error
}

// Wrap annotates an error with a single string.
func Wrap(err error, msg string) error {
	return doWrap(err, false, "%s", msg)
}

// Wrapf annotates an error with a formatted string.
func Wrapf(err error, format string, args ...any) error {
	return doWrap(err, false, format, args...)
}

// QuietWrap replaces the text of the error it's wrapping.
func QuietWrap(err error, format string, args ...any) error {
	return doWrap(err, true, format, args...)
}

func doWrap(err error, quiet bool, format string, args ...any) error {
	var note string

	switch {
	case err == nil:
		return nil
	case len(args) > 0:
		note = fmt.Sprintf(format, args...)
	default:
		note = format
	}

	if note == "" {
		return err
	}

	return &WrappedError{
		cause: err,
		note:  note,
		quiet: quiet,
	}
}

// WrappedError is an annotated error that can be Unwrapped
type WrappedError struct {
	cause error
	note  string
	quiet bool
}

func (w *WrappedError) Error() string {
	switch {
	case w == nil:
		return ""
	case w.cause == nil, w.quiet:
		return w.note
	}

	s := w.cause.Error()
	if s == "" {
		return w.note
	}

	return fmt.Sprintf("%s: %s", w.note, s)
}

func (w *WrappedError) Unwrap() error {
	if w == nil {
		return nil
	}
	return w.cause
}

// TemporaryError is an error wrapper that satisfies IsTimeout()
// and IsTemporary()
type TemporaryError struct {
	cause   error
	timeout bool
}

func (w *TemporaryError) Error() string {
	var cause string

	switch {
	case w == nil:
		return ""
	case w.cause != nil:
		cause = w.cause.Error()
	default:
	}

	switch {
	case !w.timeout:
		return cause
	case cause == "":
		return "time-out"
	default:
		return fmt.Sprintf("%s: %s", "time-out", cause)
	}
}

// IsTemporary tells this error is temporary.
func (*TemporaryError) IsTemporary() bool { return true }

// IsTimeout tells if this error is a time-out or not.
func (w *TemporaryError) IsTimeout() bool {
	if w != nil {
		return w.timeout
	}
	return false
}

// Temporary tells this error is temporary.
func (*TemporaryError) Temporary() bool { return true }

// Timeout tells if this error is a time-out or not.
func (w *TemporaryError) Timeout() bool { return w.IsTimeout() }

// NewTimeoutError returns an error that returns true
// to IsTimeout() and IsTemporary()
func NewTimeoutError(err error) error {
	return &TemporaryError{
		cause:   err,
		timeout: true,
	}
}

// NewTemporaryError returns an error that returns false
// to IsTimeout() and true to IsTemporary()
func NewTemporaryError(err error) error {
	return &TemporaryError{
		cause: err,
	}
}

// PermanentError is an error wrapper that reports neither a temporary
// error nor a timeout, whatever the error it wraps reports. Its
// Temporary, IsTemporary, Timeout and IsTimeout methods answer false,
// so [CheckIsTemporary] and [CheckIsTimeout] give a known false for it,
// and [IsTemporary] and [IsTimeout] look no further down its chain.
// errors.Is and errors.As still reach the wrapped error through Unwrap.
type PermanentError struct {
	cause error
}

// Error returns the wrapped error's text.
func (w *PermanentError) Error() string {
	if w == nil || w.cause == nil {
		return ""
	}
	return w.cause.Error()
}

// Unwrap returns the wrapped error.
func (w *PermanentError) Unwrap() error {
	if w == nil {
		return nil
	}
	return w.cause
}

// IsTemporary reports false, whatever the wrapped error reports.
func (*PermanentError) IsTemporary() bool { return false }

// IsTimeout reports false, whatever the wrapped error reports.
func (*PermanentError) IsTimeout() bool { return false }

// Temporary reports false, whatever the wrapped error reports.
func (*PermanentError) Temporary() bool { return false }

// Timeout reports false, whatever the wrapped error reports.
func (*PermanentError) Timeout() bool { return false }

// NewPermanentError wraps err as a PermanentError, and returns nil for
// a nil err.
func NewPermanentError(err error) error {
	if err == nil {
		return nil
	}
	return &PermanentError{cause: err}
}

// CoalesceError returns the first non-nil error argument.
// error isn't compatible with Coalesce's comparable generic
// type.
func CoalesceError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

// Unwrap returns the errors err wraps, one layer deep, without nil
// entries. The result can be the error's own slice, so writing into it
// can change the error.
func Unwrap(err error) []error {
	errs, one := doUnwrap(err)
	switch {
	case one != nil:
		return []error{one}
	case slices.Contains(errs, nil):
		errs = SliceCopyFn(errs, notNilError)
	default:
		// a slice without nil entries, or none
	}

	if len(errs) == 0 {
		return nil
	}
	return slices.Clip(errs)
}

// doUnwrap returns the layer err wraps, as its method gives it.
func doUnwrap(err error) (errs []error, one error) {
	switch w := err.(type) {
	case interface {
		Unwrap() []error
	}:
		return w.Unwrap(), nil
	case interface {
		Errors() []error
	}:
		return w.Errors(), nil
	case interface {
		Unwrap() error
	}:
		return nil, w.Unwrap()
	default:
		// nil, or an error that wraps nothing
		return nil, nil
	}
}

// IsError recursively checks if the given error is in the given list,
// or just non-nil if no options to check are given. An error matches
// a target by identity or via the error's own Is(error) bool method —
// the same per-node test [errors.Is] applies — never the target's.
// Recursion covers Unwrap() error, Unwrap() []error and
// Errors() []error layers.
func IsError(err error, errs ...error) bool {
	switch {
	case err == nil:
		return false
	case len(errs) == 0:
		return true
	default:
		// the closure does not outlive the call, so it needs a copy
		// only to leave out nil targets
		if slices.Contains(errs, nil) {
			errs = SliceCopyFn(errs, notNilError)
		}
		return IsErrorFn(doNewCheckErrorIsIn(errs), err)
	}
}

// IsErrorFn recursively checks if any of the given errors satisfies
// the specified check function, testing the errors themselves before
// descending into their unwrapped layers.
func IsErrorFn(check func(error) bool, errs ...error) bool {
	switch {
	case check == nil, len(errs) == 0:
		return false
	case checkIsErrorFnShallow(check, errs):
		return true
	case checkIsErrorFnUnwrapped(check, errs):
		return true
	default:
		return false
	}
}

// checkIsErrorFnShallow tests the errors themselves against the
// check function, without unwrapping.
func checkIsErrorFnShallow(check func(error) bool, errs []error) bool {
	for _, e := range errs {
		if e != nil && check(e) {
			return true
		}
	}
	return false
}

// checkIsErrorFnUnwrapped tests the unwrapped layers of each error,
// recursing via IsErrorFn.
func checkIsErrorFnUnwrapped(check func(error) bool, errs []error) bool {
	for _, e := range errs {
		if e != nil && checkIsErrorFnLayer(check, e) {
			return true
		}
	}

	return false
}

// checkIsErrorFnLayer tests the layer e wraps, recursing via IsErrorFn.
func checkIsErrorFnLayer(check func(error) bool, e error) bool {
	errs, one := doUnwrap(e)
	if one != nil {
		return IsErrorFn(check, one)
	}
	return IsErrorFn(check, errs...)
}

// IsErrorFn2 recursively checks if any of the given errors gets a
// certain answer from the check function, testing the errors
// themselves before descending into their unwrapped layers.
// As opposed to IsErrorFn, IsErrorFn2 will stop when it has certainty
// of a false result. A nil check function, or no errors besides nil
// ones, gives a certain false.
func IsErrorFn2(check func(error) (bool, bool), errs ...error) (is, known bool) {
	if check == nil {
		return false, true
	} else if is, known := checkIsErrorFn2Shallow(check, errs); known {
		return is, true
	} else if is, known := checkIsErrorFn2Unwrapped(check, errs); known {
		return is, true
	}

	// unknown
	return false, false
}

// checkIsErrorFn2Shallow tests the errors themselves against the
// check function, without unwrapping, stopping at the first known
// answer. With no error to check, nil ones aside, it gives a certain
// false.
func checkIsErrorFn2Shallow(check func(error) (bool, bool), errs []error) (is, known bool) {
	var checked bool
	for _, e := range errs {
		if e != nil {
			checked = true
			if is, known = check(e); known {
				return is, true
			}
		}
	}

	if !checked {
		// no error to check: a certain false
		return false, true
	}

	// unknown
	return false, false
}

// checkIsErrorFn2Unwrapped tests the unwrapped layers of each error,
// recursing via IsErrorFn2, stopping at the first known answer.
func checkIsErrorFn2Unwrapped(check func(error) (bool, bool), errs []error) (is, known bool) {
	for _, e := range errs {
		if e == nil {
			continue
		}

		if is, known = checkIsErrorFn2Layer(check, e); known {
			return is, true
		}
	}

	// unknown
	return false, false
}

// checkIsErrorFn2Layer tests the layer e wraps, recursing via IsErrorFn2.
// An empty layer, or one of nil errors alone, gives no answer, where
// IsErrorFn2 would give it a certain false.
func checkIsErrorFn2Layer(check func(error) (bool, bool), e error) (is, known bool) {
	errs, one := doUnwrap(e)
	switch {
	case one != nil:
		return IsErrorFn2(check, one)
	case CoalesceError(errs...) == nil:
		// unknown
		return false, false
	default:
		return IsErrorFn2(check, errs...)
	}
}

// IsErrorFn3 recursively checks whether the check function gives a
// certain yes, (true, true), for any of the given errors or the errors
// they wrap, testing each error before descending into the layer it
// wraps. A certain no, (false, true), for an error ends the walk down
// its own chain, and an error without a known answer is descended into.
// As opposed to IsErrorFn2, a certain no from one error does not hide a
// certain yes from another.
func IsErrorFn3(check func(error) (bool, bool), errs ...error) bool {
	if check == nil {
		return false
	}

	for _, e := range errs {
		if e != nil && checkIsErrorFn3(check, e) {
			return true
		}
	}
	return false
}

// checkIsErrorFn3 tests e, descending into the layer it wraps
// when the check gives no known answer.
func checkIsErrorFn3(check func(error) (bool, bool), e error) bool {
	if is, known := check(e); known {
		return is
	}

	errs, one := doUnwrap(e)
	if one != nil {
		return checkIsErrorFn3(check, one)
	}
	return IsErrorFn3(check, errs...)
}

// NewCheckErrorIsIn builds the [IsErrorFn] predicate for IsError: the
// returned closure reports whether a chain node matches any of the
// targets, by identity or the node's own Is(error) bool method. The
// closure keeps its own copy of the targets, leaving out nil ones.
func NewCheckErrorIsIn(targets []error) func(error) bool {
	return doNewCheckErrorIsIn(SliceCopyFn(targets, notNilError))
}

// doNewCheckErrorIsIn builds the closure [NewCheckErrorIsIn] returns over
// the targets as given, without copying them or leaving out nil ones.
func doNewCheckErrorIsIn(targets []error) func(error) bool {
	if len(targets) == 0 {
		return func(error) bool { return false }
	}

	return func(err error) bool {
		return slices.ContainsFunc(targets, func(target error) bool {
			return errorIs(target, err)
		})
	}
}

// NewCheckErrorIsIn2 is the [IsErrorFn2] counterpart of
// [NewCheckErrorIsIn]: the returned closure reports whether a chain
// node matches any of the targets, and whether that answer is final.
// The closure keeps its own copy of the targets, leaving out nil ones.
// A match is final. A miss is final when every target is nil, or there
// are none, as no deeper node can match either; otherwise IsErrorFn2
// goes on to the wrapped errors.
func NewCheckErrorIsIn2(targets []error) func(error) (bool, bool) {
	targets = SliceCopyFn(targets, notNilError)
	if len(targets) == 0 {
		return func(error) (bool, bool) { return false, true }
	}

	check := doNewCheckErrorIsIn(targets)
	return func(err error) (is, known bool) {
		// a match is final, a miss is not
		is = check(err)
		return is, is
	}
}

// notNilError is a [SliceCopyFn] filter that leaves out nil errors.
//
//revive:disable-next-line:error-return // the order SliceCopyFn requires
func notNilError(_ []error, err error) (error, bool) {
	return err, err != nil
}

// errorIs tests a single node against a target: identity first via
// errorEq, then the node's own Is(error) bool method — the same
// per-node test [errors.Is] applies. Unwrapping is the caller's
// concern.
func errorIs(target, err error) bool {
	if errorEq(target, err) {
		return true
	}

	// try the Is(error) bool interface, if implemented
	e, ok := err.(interface{ Is(error) bool })
	return ok && e.Is(target)
}

// errorEq compares two errors by identity. A panicking comparison, of
// a shared non-comparable dynamic type, gives false — the case
// [errors.Is] sidesteps via reflection.
func errorEq(a, b error) (eq bool) {
	// a panicking comparison leaves the zero false
	defer func() {
		_ = recover()
	}()

	return a == b
}

// isStandardWrapper reports whether err is one of the standard library's
// wrappers whose false, from Timeout or Temporary, may not hold for the
// error they wrap. *net.DNSError answers from flags that are not always
// set. The others ask the wrapped error, and their false may mean only
// that it has no such method.
func isStandardWrapper(err error) bool {
	switch err.(type) {
	case *fs.PathError, *os.SyscallError, *url.Error, *net.OpError, *net.DNSError:
		return true
	default:
		return false
	}
}

// isTemporaryAccept reports whether err is a *net.OpError for an accept
// whose failure leaves the listener working, so accepting again can
// succeed. The net package gives the system call's code in an
// *os.SyscallError; a bare one is read as well.
func isTemporaryAccept(err error) bool {
	e, ok := err.(*net.OpError)
	if !ok || e.Op != "accept" {
		return false
	}

	cause := e.Err
	if se, ok := cause.(*os.SyscallError); ok {
		cause = se.Err
	}
	return isTemporaryAcceptCode(cause)
}

// CheckIsTemporary tests an error for temporary conditions without unwrapping.
// It checks if the error implements Temporary() bool or IsTemporary() bool
// interfaces directly, without traversing wrapped error chains.
//
// The function examines the error in the following priority order:
//   - A *net.OpError for an accept, by the system call's code inside it:
//     temporary when the listener still works, so accepting again can
//     succeed
//   - A syscall.Errno for a shortage of memory, buffers, sockets or open
//     files: temporary, as the shortage can clear
//   - Temporary() bool interface (legacy net.Error style)
//   - IsTemporary() bool interface (modern style)
//   - Falls back to CheckIsTimeout for timeout-based temporary errors
//
// Returns:
//   - is: true if the error indicates a temporary condition
//   - known: true if the error gives an answer, false to leave it to the
//     errors it wraps
//
// For nil errors, returns (false, true) indicating definitively not temporary.
// A false from *url.Error, *net.OpError or *net.DNSError, which may not
// hold for the error they wrap, gives (false, false).
// For errors with neither method, returns result from CheckIsTimeout.
func CheckIsTemporary(err error) (is, known bool) {
	if isTemporaryAccept(err) || isShortageCode(err) {
		return true, true
	}

	switch e := err.(type) {
	case nil:
		return false, true
	case interface {
		Temporary() bool
	}:
		is := e.Temporary()
		return is, is || !isStandardWrapper(err)
	case interface {
		IsTemporary() bool
	}:
		return e.IsTemporary(), true
	default:
		return CheckIsTimeout(err)
	}
}

// IsTemporary tests an error chain for temporary conditions recursively.
// It traverses wrapped error chains using IsErrorFn3.
//
// This function provides comprehensive temporary error detection by:
//   - Checking each error the walk reaches via CheckIsTemporary
//   - Descending into the errors wrapped by one without an answer, as
//     [Unwrap] reads them
//   - Detecting legacy net.Error.Temporary() implementations
//   - Detecting modern IsTemporary() bool implementations
//   - Detecting timeout errors (which are also considered temporary)
//
// Returns true when the walk finds an error CheckIsTemporary counts as
// temporary. A known false from CheckIsTemporary for an error ends the
// walk down its own chain, before the errors it wraps, while the errors
// beside it, as in a joined error, are still checked. Returns false for
// nil errors or chains with no temporary indicators.
//
// Use this function when you need to determine if an operation should be
// retried based on the error's temporary nature.
func IsTemporary(err error) bool {
	return IsErrorFn3(CheckIsTemporary, err)
}

// CheckIsTimeout tests an error for timeout conditions without unwrapping.
// It checks if the error implements Timeout() bool or IsTimeout() bool
// interfaces directly, without traversing wrapped error chains.
//
// The function examines the error in the following priority order:
//   - Timeout() bool interface (legacy net.Error style)
//   - IsTimeout() bool interface (modern style)
//
// Returns:
//   - is: true if the error indicates a timeout condition
//   - known: true if the error gives an answer, false to leave it to the
//     errors it wraps
//
// For nil errors, returns (false, true) indicating definitively not a timeout.
// A false from *fs.PathError, *os.SyscallError, *url.Error, *net.OpError or
// *net.DNSError, which may not hold for the error they wrap, gives
// (false, false).
// For errors with neither method, returns (false, false).
//
// Note that timeout errors are typically also considered temporary conditions,
// but this function specifically tests for timeout semantics only.
func CheckIsTimeout(err error) (is, known bool) {
	switch e := err.(type) {
	case nil:
		return false, true
	case interface {
		Timeout() bool
	}:
		is := e.Timeout()
		return is, is || !isStandardWrapper(err)
	case interface {
		IsTimeout() bool
	}:
		return e.IsTimeout(), true
	default:
		return false, false
	}
}

// IsTimeout tests an error chain for timeout conditions recursively.
// It traverses wrapped error chains using IsErrorFn3.
//
// This function provides comprehensive timeout error detection by:
//   - Checking each error the walk reaches via CheckIsTimeout
//   - Descending into the errors wrapped by one without an answer, as
//     [Unwrap] reads them
//   - Detecting legacy net.Error.Timeout() implementations
//   - Detecting modern IsTimeout() bool implementations
//
// Returns true when the walk finds an error that reports itself a
// timeout. A known false from CheckIsTimeout for an error ends the walk
// down its own chain, before the errors it wraps, while the errors beside
// it, as in a joined error, are still checked. Returns false for nil
// errors or chains with no timeout indicators.
//
// Use this function when you need to distinguish timeout errors from
// other types of temporary errors for specialised retry logic or
// timeout-specific error handling.
func IsTimeout(err error) bool {
	return IsErrorFn3(CheckIsTimeout, err)
}
