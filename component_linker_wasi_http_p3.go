//go:build wasmtime_wasi_http_p3

package wasmtime

// #include <wasmtime.h>
import "C"
import "runtime"

// AddWasiHttpP3 defines wasip3's `wasi:http` (`client`/`types`) in this
// linker - unlike AddWASIP2, which only covers wasip2's stable
// preview2 interfaces, not wasi:http at any version. Call
// Store.SetWasiHttp on the same store before instantiating a component
// that imports wasi:http 0.3, or instantiation fails looking up
// wasi:http's own constructors (e.g. `fields`'s).
//
// Requires the `wasmtime_wasi_http_p3` build tag and a C API that
// provides `wasmtime_component_linker_add_wasi_http_p3`.
func (l *ComponentLinker) AddWasiHttpP3() error {
	err := C.wasmtime_component_linker_add_wasi_http_p3(l.ptr())
	runtime.KeepAlive(l)
	if err != nil {
		return mkError(err)
	}
	return nil
}
