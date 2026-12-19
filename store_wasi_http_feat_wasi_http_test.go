package wasmtime

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStoreSetWasiHttp(t *testing.T) {
	engine := newComponentEngine()
	store := NewStore(engine)
	defer store.Close()

	store.SetWasi(NewWasiConfig())
	store.SetWasiHttp()

	component := newComponent(t, engine, `(component)`)
	defer component.Close()
	linker := NewComponentLinker(engine)
	defer linker.Close()

	instance, err := linker.Instantiate(store, component)
	require.NoError(t, err)
	require.NotNil(t, instance)
}
