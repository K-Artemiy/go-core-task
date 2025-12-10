package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestTypesOf(t *testing.T) {
	v := Values{
		IntDecimal: 42,
		IntOctal:   052,
		IntHex:     0x2A,
		Float:      3.14,
		Str:        "Golang",
		Bool:       true,
		Complex:    1 + 2i,
	}

	types := typesOf(v)

	require.Len(t, types, 7)
	require.Contains(t, types, "int")
	require.Contains(t, types, "float64")
	require.Contains(t, types, "string")
	require.Contains(t, types, "bool")
	require.Contains(t, types, "complex64")
}

func TestToString(t *testing.T) {
	v := Values{
		IntDecimal: 42,
		IntOctal:   052,
		IntHex:     0x2A,
		Float:      3.14,
		Str:        "Golang",
		Bool:       true,
		Complex:    1 + 2i,
	}

	s := toString(v)

	require.NotEmpty(t, s)
	require.Contains(t, s, "42")
	require.Contains(t, s, "Golang")
}

func TestToRuneSlice(t *testing.T) {
	s := "абв"
	runes := toRuneSlice(s)

	require.Equal(t, 3, len(runes))
	require.Equal(t, 'а', runes[0])
	require.Equal(t, 'б', runes[1])
	require.Equal(t, 'в', runes[2])
}

func TestAddSalt(t *testing.T) {
	orig := []rune("abcd")
	salt := "go-2024"

	res := addSalt(orig, salt)

	require.True(t, len(res) > len(orig))
	require.Contains(t, string(res), salt)

	for _, r := range orig {
		require.Contains(t, string(res), string(r))
	}
}

func TestHashSHA256(t *testing.T) {
	runes := []rune("test input")

	h1 := hashSHA256(runes)
	h2 := hashSHA256(runes)

	require.Equal(t, h1, h2)
	require.Len(t, h1, 64)
}
