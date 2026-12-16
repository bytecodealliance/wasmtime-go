package wasmtime

// #include <wasmtime.h>
import "C"
import "runtime"

// SetWasmComponentModel configures whether the wasm component model proposal is
// enabled.
func (cfg *Config) SetWasmComponentModel(enabled bool) {
	C.wasmtime_config_wasm_component_model_set(cfg.ptr(), C.bool(enabled))
	runtime.KeepAlive(cfg)
}

// SetConcurrencySupport configures whether support for concurrent execution of
// WebAssembly is enabled for stores using this configuration.
func (cfg *Config) SetConcurrencySupport(enabled bool) {
	C.wasmtime_config_concurrency_support_set(cfg.ptr(), C.bool(enabled))
	runtime.KeepAlive(cfg)
}

// SetWasmComponentModelAsync configures whether component-model async
// support is enabled, required to call an async-lifted component
// function (ComponentFunc.CallAsync) rather than trapping with
// "cannot synchronously call an async function".
func (cfg *Config) SetWasmComponentModelAsync(enabled bool) {
	C.wasmtime_config_wasm_component_model_async_set(cfg.ptr(), C.bool(enabled))
	runtime.KeepAlive(cfg)
}
