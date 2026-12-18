//go:build wasmtime_component_model

package wasmtime

/*
#include <wasmtime.h>
#include <stdlib.h>

static inline wasmtime_component_val_t *go_component_val_at_async(void *p, size_t i) {
  return &((wasmtime_component_val_t *)p)[i];
}
static inline void go_component_val_shallow_copy_async(void *p, size_t i, const wasmtime_component_val_t *v) {
  ((wasmtime_component_val_t *)p)[i] = *v;
}
*/
import "C"

import (
	"fmt"
	"runtime"
)

// CallAsync invokes an async-lifted component function, running its
// wasmtime_call_future_t to completion in a Tokio runtime. Config.SetWasmComponentModelAsync
// must be enabled on the Engine this function's Store belongs to, or
// this returns the same "cannot synchronously call an async function"
// error Call itself does - CallAsync does not imply that config on its
// own.
//
// Returned values are owned and must be closed by the caller, same as
// Call's.
func (f *ComponentFunc) CallAsync(store Storelike, args []*ComponentVal) ([]*ComponentVal, error) {
	typeInfo := f.Type(store)
	if typeInfo == nil || typeInfo._ptr == nil {
		return nil, fmt.Errorf("component function type unavailable")
	}
	defer typeInfo.Close()
	resultCount := 0
	if typeInfo.HasResult() {
		resultCount = 1
	}

	argsMem := componentValArray(len(args))
	if argsMem != nil {
		defer C.free(argsMem)
	}
	for i, arg := range args {
		C.go_component_val_shallow_copy_async(argsMem, C.size_t(i), arg.ptr())
	}
	resultsMem := componentValArray(resultCount)
	if resultsMem != nil {
		defer C.free(resultsMem)
	}

	var cErr *C.wasmtime_error_t
	future := C.wasmtime_component_func_call_async(
		&f.val, store.Context(),
		(*C.wasmtime_component_val_t)(argsMem), C.size_t(len(args)),
		(*C.wasmtime_component_val_t)(resultsMem), C.size_t(resultCount),
		&cErr,
	)
	runtime.KeepAlive(f)
	runtime.KeepAlive(store)
	runtime.KeepAlive(args)
	if cErr != nil {
		return nil, mkError(cErr)
	}
	if future == nil {
		return nil, fmt.Errorf("wasmtime_component_func_call_async returned neither a future nor an error")
	}
	defer C.wasmtime_call_future_delete(future)

	// wasi:http host functions must run inside a Tokio runtime; polling the
	// future directly panics with "there is no reactor running".
	C.wasi_run_in_tokio(future)
	// See the matching comment in CallConcurrent: f/store/args must stay
	// reachable until wasi_run_in_tokio above returns, not just up to the
	// call that creates future.
	runtime.KeepAlive(f)
	runtime.KeepAlive(store)
	runtime.KeepAlive(args)
	if cErr != nil {
		return nil, mkError(cErr)
	}

	results := make([]*ComponentVal, resultCount)
	for i := range results {
		results[i] = ownComponentVal(*C.go_component_val_at_async(resultsMem, C.size_t(i)))
	}
	return results, nil
}

// CallConcurrent calls f and waits for its results, using
// StartCallConcurrent and FinishCallConcurrent.
//
// Unlike CallAsync, wasmtime does not trap with an async-deadlock error when
// its event loop has no work left while the call is pending. Use it when a
// host import can leave work in flight on a background thread that wasmtime
// does not track, such as the default wasi-http outbound request handler.
//
// Returned values are owned and must be closed by the caller, same as
// Call's.
func (f *ComponentFunc) CallConcurrent(store Storelike, args []*ComponentVal) ([]*ComponentVal, error) {
	typeInfo := f.Type(store)
	if typeInfo == nil || typeInfo._ptr == nil {
		return nil, fmt.Errorf("component function type unavailable")
	}
	defer typeInfo.Close()
	resultCount := 0
	if typeInfo.HasResult() {
		resultCount = 1
	}

	call, err := f.StartCallConcurrent(store, args, resultCount)
	if err != nil {
		return nil, err
	}
	return f.FinishCallConcurrent(store, call)
}

// ComponentFuncCallConcurrent is a call started by
// ComponentFunc.StartCallConcurrent and completed by
// ComponentFunc.FinishCallConcurrent.
type ComponentFuncCallConcurrent struct {
	_ptr        *C.wasmtime_component_func_call_concurrent_t
	resultCount int
}

func (c *ComponentFuncCallConcurrent) ptr() *C.wasmtime_component_func_call_concurrent_t {
	if c == nil || c._ptr == nil {
		panic("component concurrent call has been closed or finished")
	}
	return c._ptr
}

// Close deletes a call that FinishCallConcurrent has not consumed. It is a
// no-op if the call was already finished or closed.
func (c *ComponentFuncCallConcurrent) Close() {
	if c != nil && c._ptr != nil {
		runtime.SetFinalizer(c, nil)
		C.wasmtime_component_func_call_concurrent_delete(c._ptr)
		c._ptr = nil
	}
}

// StartCallConcurrent starts a call to f with args, returning a call that
// FinishCallConcurrent completes. resultCount must equal the number of
// results of f's function type. The function copies args, so the caller
// may close them as soon as this returns.
//
// If this returns successfully, the caller must eventually pass the
// returned call to FinishCallConcurrent, or Close it if it never will.
func (f *ComponentFunc) StartCallConcurrent(store Storelike, args []*ComponentVal, resultCount int) (*ComponentFuncCallConcurrent, error) {
	argsMem := componentValArray(len(args))
	if argsMem != nil {
		defer C.free(argsMem)
	}
	for i, arg := range args {
		C.go_component_val_shallow_copy_async(argsMem, C.size_t(i), arg.ptr())
	}

	var callPtr *C.wasmtime_component_func_call_concurrent_t
	cErr := C.wasmtime_component_func_start_call_concurrent(
		&f.val, store.Context(),
		(*C.wasmtime_component_val_t)(argsMem), C.size_t(len(args)), C.size_t(resultCount),
		&callPtr,
	)
	runtime.KeepAlive(f)
	runtime.KeepAlive(store)
	runtime.KeepAlive(args)
	if cErr != nil {
		return nil, mkError(cErr)
	}
	if callPtr == nil {
		return nil, fmt.Errorf("wasmtime_component_func_start_call_concurrent returned neither a call nor an error")
	}

	call := &ComponentFuncCallConcurrent{_ptr: callPtr, resultCount: resultCount}
	runtime.SetFinalizer(call, func(call *ComponentFuncCallConcurrent) { call.Close() })
	return call, nil
}

// FinishCallConcurrent completes a call started by StartCallConcurrent,
// running its wasmtime_call_future_t to completion in a Tokio runtime. It takes ownership of
// call: the caller must not use or Close call again after this returns,
// whether or not it returns an error.
//
// Returned values are owned and must be closed by the caller, same as
// Call's.
func (f *ComponentFunc) FinishCallConcurrent(store Storelike, call *ComponentFuncCallConcurrent) ([]*ComponentVal, error) {
	resultCount := call.resultCount
	callPtr := call.ptr()
	runtime.SetFinalizer(call, nil)
	call._ptr = nil

	resultsMem := componentValArray(resultCount)
	if resultsMem != nil {
		defer C.free(resultsMem)
	}

	var cErr *C.wasmtime_error_t
	future := C.wasmtime_component_func_finish_call_concurrent(
		&f.val, store.Context(), callPtr,
		(*C.wasmtime_component_val_t)(resultsMem), C.size_t(resultCount),
		&cErr,
	)
	runtime.KeepAlive(f)
	runtime.KeepAlive(store)
	if cErr != nil {
		return nil, mkError(cErr)
	}
	if future == nil {
		return nil, fmt.Errorf("wasmtime_component_func_finish_call_concurrent returned neither a future nor an error")
	}
	defer C.wasmtime_call_future_delete(future)

	// wasi:http host functions must run inside a Tokio runtime; polling the
	// future directly panics with "there is no reactor running".
	C.wasi_run_in_tokio(future)
	// f/store must stay reachable until wasi_run_in_tokio above returns, same
	// reason as in CallConcurrent.
	runtime.KeepAlive(f)
	runtime.KeepAlive(store)
	if cErr != nil {
		return nil, mkError(cErr)
	}

	results := make([]*ComponentVal, resultCount)
	for i := range results {
		results[i] = ownComponentVal(*C.go_component_val_at_async(resultsMem, C.size_t(i)))
	}
	return results, nil
}

// InstantiateAsync is the same as ComponentLinker.Instantiate, except
// for a store whose Engine has Config.SetWasmComponentModelAsync
// enabled and a component that itself imports component-model-async
// interfaces (e.g. wasi:http 0.3's client/types) - Instantiate itself
// then fails with "store configuration requires that `*_async`
// functions are used instead", even for a component whose own
// top-level exports are all synchronous.
func (l *ComponentLinker) InstantiateAsync(store Storelike, component *Component) (*ComponentInstance, error) {
	var val C.wasmtime_component_instance_t
	var cErr *C.wasmtime_error_t
	future := C.wasmtime_component_linker_instantiate_async(
		l.ptr(), store.Context(), component.ptr(), &val, &cErr,
	)
	runtime.KeepAlive(l)
	runtime.KeepAlive(store)
	runtime.KeepAlive(component)
	if cErr != nil {
		return nil, mkError(cErr)
	}
	if future == nil {
		return nil, fmt.Errorf("wasmtime_component_linker_instantiate_async returned neither a future nor an error")
	}
	defer C.wasmtime_call_future_delete(future)

	// wasi:http host functions must run inside a Tokio runtime; polling the
	// future directly panics with "there is no reactor running".
	C.wasi_run_in_tokio(future)
	if cErr != nil {
		return nil, mkError(cErr)
	}
	return mkComponentInstance(val), nil
}
