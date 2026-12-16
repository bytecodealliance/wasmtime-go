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

// CallAsync invokes an async-lifted component function, polling its
// wasmtime_call_future_t to completion. Config.SetWasmComponentModelAsync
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

	for !bool(C.wasmtime_call_future_poll(future)) {
		runtime.Gosched()
	}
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

	for !bool(C.wasmtime_call_future_poll(future)) {
		runtime.Gosched()
	}
	if cErr != nil {
		return nil, mkError(cErr)
	}
	return mkComponentInstance(val), nil
}
