package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestAddAndGet(t *testing.T) {
	m := NewStringIntMap()

	m.Add("a", 10)
	m.Add("b", 20)

	v, ok := m.Get("a")
	require.True(t, ok)
	require.Equal(t, 10, v)

	v, ok = m.Get("b")
	require.True(t, ok)
	require.Equal(t, 20, v)

	_, ok = m.Get("c")
	require.False(t, ok)
}

func TestExists(t *testing.T) {
	m := NewStringIntMap()
	require.False(t, m.Exists("key"))

	m.Add("key", 1)
	require.True(t, m.Exists("key"))
}

func TestRemove(t *testing.T) {
	m := NewStringIntMap()

	m.Add("key", 123)
	require.True(t, m.Exists("key"))

	m.Remove("key")
	require.False(t, m.Exists("key"))

	m.Remove("key")
}

func TestCopy(t *testing.T) {
	m := NewStringIntMap()
	m.Add("a", 1)
	m.Add("b", 2)

	cp := m.Copy()

	require.Equal(t, 2, len(cp))
	require.Equal(t, 1, cp["a"])
	require.Equal(t, 2, cp["b"])

	m.Remove("a")

	require.Equal(t, 2, len(cp))
	require.Equal(t, 1, cp["a"])
	require.Equal(t, 2, cp["b"])
}
