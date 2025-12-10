package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestDiffSlices_FromTask(t *testing.T) {
	slice1 := []string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"}
	slice2 := []string{"banana", "date", "fig"}

	res := diffSlices(slice1, slice2)

	require.Equal(t, []string{"apple", "cherry", "43", "lead", "gno1"}, res)
}

func TestDiffSlices_EmptySecond(t *testing.T) {
	first := []string{"a", "b", "c"}
	second := []string{}

	res := diffSlices(first, second)

	require.Equal(t, first, res)
	require.NotSame(t, &first[0], &res[0]) // на всякий случай убеждаемся, что это копия
}

func TestDiffSlices_EmptyFirst(t *testing.T) {
	first := []string{}
	second := []string{"x", "y"}

	res := diffSlices(first, second)

	require.Nil(t, res)
}

func TestDiffSlices_DuplicatesInFirst(t *testing.T) {
	first := []string{"a", "b", "a", "c"}
	second := []string{"a"}

	res := diffSlices(first, second)

	require.Equal(t, []string{"b", "c"}, res)
}
