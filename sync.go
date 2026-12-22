package core

import (
	"context"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

// SpinLock is a simple CompareAndSwap locking mechanism. Its methods
// panic with [ErrNilReceiver] on a nil receiver.
//
// Deprecated: Use darvaza.org/x/sync/spinlock instead.
type SpinLock uint32

// errInvalidSpinLockUnlock is what Unlock panics with on a SpinLock that
// is not locked.
const errInvalidSpinLockUnlock StringError = "unlock of unlocked SpinLock"

// panicNilSpinLock panics with [ErrNilReceiver], its stack starting at
// the caller of the SpinLock method calling it. It stays out of line so
// that TryLock, which shares it with Lock, is cheap enough to inline
// into its callers.
//
//go:noinline
func panicNilSpinLock() {
	PanicFrom(2, ErrNilReceiver)
}

// panicSpinLockUnlock panics with [ErrNilReceiver] for a nil sl, and
// with errInvalidSpinLockUnlock otherwise, its stack starting at the
// caller of Unlock. It stays out of line so that Unlock is cheap enough
// to inline into its callers.
//
//go:noinline
func panicSpinLockUnlock(sl *SpinLock) {
	var err error = errInvalidSpinLockUnlock
	if sl == nil {
		err = ErrNilReceiver
	}
	PanicFrom(2, err)
}

// TryLock attempts to acquire the lock
func (sl *SpinLock) TryLock() bool {
	if sl == nil {
		panicNilSpinLock()
	}
	return atomic.CompareAndSwapUint32((*uint32)(sl), 0, 1)
}

// Lock blocks until it can acquire the lock
func (sl *SpinLock) Lock() {
	if sl == nil {
		panicNilSpinLock()
	}
	for !atomic.CompareAndSwapUint32((*uint32)(sl), 0, 1) {
		runtime.Gosched() // yield
	}
}

// Unlock releases the lock. It panics if the SpinLock is not locked.
func (sl *SpinLock) Unlock() {
	if sl == nil || !atomic.CompareAndSwapUint32((*uint32)(sl), 1, 0) {
		panicSpinLockUnlock(sl)
	}
}

// WaitGroup is a safer way to run workers
type WaitGroup struct {
	err     atomic.Pointer[error]
	onError func(error) error
	wg      sync.WaitGroup
	mu      sync.Mutex
}

// OnError sets a helper that will be called when
// a worker returns an error or panics
func (wg *WaitGroup) OnError(fn func(error) error) {
	wg.onError = fn
}

// Go spawns a supervised goroutine
func (wg *WaitGroup) Go(fn func() error) {
	wg.GoCatch(fn, nil)
}

// GoCatch spawns a supervised goroutine, and uses a given function
// to intercept the returned error
func (wg *WaitGroup) GoCatch(fn func() error, catch func(error) error) {
	if fn != nil {
		wg.wg.Go(func() {
			wg.run(fn, catch)
		})
	}
}

func (wg *WaitGroup) run(fn func() error, catch func(error) error) {
	var c1, c2 Catcher

	err := c1.Do(fn)
	if err != nil && catch != nil {
		err = c2.Do(func() error {
			return catch(err)
		})
	}

	if err != nil {
		wg.reportError(err)
	}
}

func (wg *WaitGroup) reportError(err error) {
	// Process error through onError if set
	if wg.onError != nil {
		err = wg.onError(err)
	}

	// Store the first non-nil error
	if err != nil {
		// storing the address of a copy made here, rather than of
		// err, keeps an error onError drops off the heap.
		stored := err
		wg.err.CompareAndSwap(nil, &stored)
	}
}

// Wait waits until all workers have finished, and returns
// the first error
func (wg *WaitGroup) Wait() error {
	wg.wg.Wait()
	return wg.Err()
}

// Done returns a channel that gets closed when all workers
// have finished.
func (wg *WaitGroup) Done() <-chan struct{} {
	done := make(chan struct{})
	go func() {
		defer close(done)
		wg.wg.Wait()
	}()
	return done
}

// Err returns the first error
func (wg *WaitGroup) Err() error {
	if p := wg.err.Load(); p != nil {
		return *p
	}
	return nil
}

// ErrGroup handles a group of workers where all are canceled once one fails.
// As it's based on [WaitGroup] it also catches panics.
type ErrGroup struct {
	ctx       context.Context
	Parent    context.Context
	cancel    context.CancelCauseFunc
	onError   func(error)
	wg        WaitGroup
	cancelled atomic.Bool
}

// SetDefaults fills gaps in the config and initializes
// the internal structure.
func (eg *ErrGroup) SetDefaults() {
	if eg.Parent == nil {
		eg.Parent = context.Background()
	}

	if eg.ctx == nil {
		ctx, cancel := context.WithCancelCause(eg.Parent)

		eg.ctx = ctx
		eg.cancel = cancel

		eg.wg.OnError(eg.wgError)
	}
}

func (eg *ErrGroup) init() {
	eg.wg.mu.Lock()
	defer eg.wg.mu.Unlock()

	if eg.ctx == nil {
		// once
		eg.SetDefaults()
	}
}

// OnError sets a helper that will be called when
// a worker returns an error or panics
func (eg *ErrGroup) OnError(fn func(error)) {
	eg.onError = fn
}

// Cancel initiates a shutdown of the group. The returned
// value indicates if it was the first time.
func (eg *ErrGroup) Cancel(cause error) bool {
	eg.init()

	if cause == nil {
		cause = context.Canceled
	}

	return eg.doCancel(cause)
}

func (eg *ErrGroup) doCancel(cause error) bool {
	var first bool

	if eg.cancelled.CompareAndSwap(false, true) {
		// cancel once
		eg.cancel(cause)

		first = true
	}

	// and notify others
	if fn := eg.onError; fn != nil {
		fn(cause)
	}

	return first
}

func (eg *ErrGroup) wgError(err error) error {
	if eg.doCancel(err) {
		// first
		return err
	}
	return nil
}

// Context returns the cancellable context used with the workers
func (eg *ErrGroup) Context() context.Context {
	eg.init()

	return eg.ctx
}

// Cancelled returns a channel marker to know when the Group has
// been cancelled and the shutdown has been initiated.
//
// Cancelled() doesn't indicate all workers have finished, for that
// call [ErrGroup.Wait] or [ErrGroup.Done].
func (eg *ErrGroup) Cancelled() <-chan struct{} {
	eg.init()

	return eg.ctx.Done()
}

// Done returns a channel that gets closed when all workers
// have finished.
func (eg *ErrGroup) Done() <-chan struct{} {
	eg.init()

	return eg.wg.Done()
}

// IsCancelled tells the [ErrGroup] has been cancelled
func (eg *ErrGroup) IsCancelled() bool {
	return eg.cancelled.Load()
}

// Wait waits until all workers in the group have finished.
func (eg *ErrGroup) Wait() error {
	return eg.wg.Wait()
}

// Err returns the error that initiated the group's shutdown.
func (eg *ErrGroup) Err() error {
	// First check if there's an error from workers
	wgErr := eg.wg.Err()
	if wgErr != nil {
		return wgErr
	}

	// If cancelled but no worker error, get the cause from context
	if eg.IsCancelled() && eg.ctx != nil {
		return context.Cause(eg.ctx)
	}

	return nil
}

// Go spawns a worker and an optional shutdown routine to be invoked
// when the [ErrGroup] is cancelled, otherwise the provided context needs
// to be monitored and shutdown called.
func (eg *ErrGroup) Go(run func(context.Context) error, shutdown func() error) {
	// run with default error catcher
	eg.GoCatch(run, nil)

	if shutdown != nil {
		// shutdown
		s2 := func() error {
			<-eg.ctx.Done()
			return shutdown()
		}

		// don't intercept shutdown's return error
		eg.wg.GoCatch(s2, nil)
	}
}

// GoCatch runs a worker on the Group, with a custom error handler.
func (eg *ErrGroup) GoCatch(run func(context.Context) error,
	catch func(context.Context, error) error) {
	//
	var r2 func() error
	var c2 func(error) error

	if run == nil {
		PanicWrap(ErrInvalid, "run function not specified")
	}

	eg.init()

	// wrap runner
	r2 = func() error {
		return run(eg.ctx)
	}

	if catch != nil {
		// wrap catcher
		c2 = func(err error) error {
			return catch(eg.ctx, err)
		}
	} else {
		// use default error catcher
		c2 = eg.defaultErrGroupCatcher
	}

	// always intercepting errors
	eg.wg.GoCatch(r2, c2)
}

func (eg *ErrGroup) defaultErrGroupCatcher(err error) error {
	if err != nil && eg.IsCancelled() {
		err = context.Canceled
	}
	return err
}

// WaitForCond polls predicate every step until it returns true or timeout
// elapses, and reports whether it did. The predicate is evaluated before the
// deadline is checked, so one that is already true is reported true even
// with a zero timeout. A nil predicate, a negative timeout or a step that
// is not positive is reported false without consulting the predicate.
func WaitForCond(cond func() bool, timeout, step time.Duration) bool {
	if cond == nil || timeout < 0 || step <= 0 {
		return false
	}

	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	return WaitForCondContext(ctx, cond, step)
}

// WaitForCondContext polls predicate every step until it returns true or
// ctx is done, and reports whether it did. The predicate is evaluated before
// ctx is checked, so one that is already true is reported true even under a
// context that has already ended, and when ctx ends the predicate is
// evaluated one last time and its answer reported. A nil ctx is taken as
// context.TODO, so the wait then ends only when the predicate holds. A nil
// predicate or a step that is not positive is reported false without
// consulting the predicate.
func WaitForCondContext(ctx context.Context, cond func() bool, step time.Duration) bool {
	if cond == nil || step <= 0 {
		return false
	}
	if ctx == nil {
		ctx = context.TODO()
	}

	return doWaitForCond(ctx, cond, step)
}

// doWaitForCond is the loop behind WaitForCondContext, for arguments it has
// already checked.
func doWaitForCond(ctx context.Context, cond func() bool, step time.Duration) bool {
	ticker := time.NewTicker(step)
	defer ticker.Stop()

	for {
		if cond() {
			return true
		}

		select {
		case <-ctx.Done():
			return cond()
		case <-ticker.C:
		}
	}
}
