package wasmtime

// #include <wasmtime.h>
import "C"
import "runtime"

// SetWasiHttp initializes the WASI HTTP context for this store. Call
// this (after SetWasi) before instantiating a component that imports
// wasi:http, at any version - wasip2's via ComponentLinker.AddWASIP2's
// sibling `wasmtime_component_linker_add_wasi_http[_async]` (not yet
// wrapped here) or wasip3's via ComponentLinker.AddWasiHttpP3.
func (store *Store) SetWasiHttp() {
	C.wasmtime_context_set_wasi_http(store.Context())
	runtime.KeepAlive(store)
}
