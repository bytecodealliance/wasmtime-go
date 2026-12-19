//go:build wasmtime_component_model

package wasmtime

import (
	"testing"

	"github.com/stretchr/testify/require"
)

const addComponent = `(component
  (core module $m
    (func (export "f") (param $x i32) (param $y i32) (result i32)
      (local.get $x)
      (local.get $y)
      (i32.add)))
  (core instance $i (instantiate $m))
  (func $f (param "x" u32) (param "y" u32) (result u32) (canon lift (core func $i "f")))
  (export "f" (func $f)))`

func newAddFunc(t *testing.T) (*Engine, *Store, *ComponentFunc) {
	t.Helper()
	engine := newComponentEngine()
	component := newComponent(t, engine, addComponent)
	defer component.Close()
	store := NewStore(engine)
	linker := NewComponentLinker(engine)
	defer linker.Close()
	instance, err := linker.Instantiate(store, component)
	require.NoError(t, err)
	f := instance.GetFunc(store, nil, "f")
	require.NotNil(t, f)
	return engine, store, f
}

func TestComponentFuncCallConcurrent(t *testing.T) {
	engine, store, f := newAddFunc(t)
	defer engine.Close()
	defer store.Close()

	x := NewComponentU32(34)
	y := NewComponentU32(35)
	defer closeComponentVals([]*ComponentVal{x, y})

	results, err := f.CallConcurrent(store, []*ComponentVal{x, y})
	require.NoError(t, err)
	defer closeComponentVals(results)
	require.Len(t, results, 1)
	require.Equal(t, uint32(69), results[0].Value())
}

func TestComponentFuncCallConcurrentWrongArgCount(t *testing.T) {
	engine, store, f := newAddFunc(t)
	defer engine.Close()
	defer store.Close()

	x := NewComponentU32(34)
	defer x.Close()

	_, err := f.CallConcurrent(store, []*ComponentVal{x})
	require.Error(t, err)
}

func TestComponentFuncStartAndFinishCallConcurrent(t *testing.T) {
	engine, store, f := newAddFunc(t)
	defer engine.Close()
	defer store.Close()

	x := NewComponentU32(34)
	y := NewComponentU32(35)
	defer closeComponentVals([]*ComponentVal{x, y})

	call, err := f.StartCallConcurrent(store, []*ComponentVal{x, y}, 1)
	require.NoError(t, err)
	require.NotNil(t, call)

	results, err := f.FinishCallConcurrent(store, call)
	require.NoError(t, err)
	defer closeComponentVals(results)
	require.Len(t, results, 1)
	require.Equal(t, uint32(69), results[0].Value())
}

func TestComponentFuncStartCallConcurrentCopiesArgs(t *testing.T) {
	engine, store, f := newAddFunc(t)
	defer engine.Close()
	defer store.Close()

	x := NewComponentU32(1)
	y := NewComponentU32(2)

	call, err := f.StartCallConcurrent(store, []*ComponentVal{x, y}, 1)
	require.NoError(t, err)
	require.NotNil(t, call)
	closeComponentVals([]*ComponentVal{x, y})

	results, err := f.FinishCallConcurrent(store, call)
	require.NoError(t, err)
	defer closeComponentVals(results)
	require.Len(t, results, 1)
	require.Equal(t, uint32(3), results[0].Value())
}

func TestComponentFuncStartCallConcurrentWrongArgCount(t *testing.T) {
	engine, store, f := newAddFunc(t)
	defer engine.Close()
	defer store.Close()

	x := NewComponentU32(34)
	defer x.Close()

	call, err := f.StartCallConcurrent(store, []*ComponentVal{x}, 1)
	require.Error(t, err)
	require.Nil(t, call)
}

func TestComponentFuncDeleteUnfinishedCallConcurrent(t *testing.T) {
	engine, store, f := newAddFunc(t)
	defer engine.Close()
	defer store.Close()

	x := NewComponentU32(34)
	y := NewComponentU32(35)
	defer closeComponentVals([]*ComponentVal{x, y})

	call, err := f.StartCallConcurrent(store, []*ComponentVal{x, y}, 1)
	require.NoError(t, err)
	require.NotNil(t, call)
	call.Close()
}
