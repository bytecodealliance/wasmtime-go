//go:build wasmtime_wasi_http_p3 && wasmtime_component_model

package wasmtime

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func newComponentAsyncEngine() *Engine {
	cfg := NewConfig()
	cfg.SetWasmComponentModel(true)
	cfg.SetConcurrencySupport(true)
	cfg.SetWasmComponentModelAsync(true)
	return NewEngineWithConfig(cfg)
}

func TestComponentLinkerAddWasiHttpP3(t *testing.T) {
	engine := newComponentAsyncEngine()
	store := NewStore(engine)
	defer store.Close()
	store.SetWasi(NewWasiConfig())
	store.SetWasiHttp()

	linker := NewComponentLinker(engine)
	defer linker.Close()
	require.NoError(t, linker.AddWASIP2Async())
	require.NoError(t, linker.AddWasiHttpP3())

	component := newComponent(t, engine, `(component)`)
	defer component.Close()

	instance, err := linker.InstantiateAsync(store, component)
	require.NoError(t, err)
	require.NotNil(t, instance)
}
