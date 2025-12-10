package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestSliceExample(t *testing.T) {
	input := []int{1, 2, 3, 4, 5, 6}
	evens := sliceExample(input)

	require.Equal(t, []int{2, 4, 6}, evens)
}

func TestAddElements(t *testing.T) {
	input := []int{1, 2, 3}
	res := addElements(input, 10)

	require.Equal(t, []int{1, 2, 3, 10}, res)
	require.Equal(t, []int{1, 2, 3}, input)
}

func TestCopySlice_IndependenceCopy(t *testing.T) {
	orig := []int{1, 2, 3}
	cp := copySlice(orig)

	require.Equal(t, orig, cp)

	orig[0] = 100
	require.Equal(t, []int{1, 2, 3}, cp)
}

func TestCopySlice_Nil(t *testing.T) {
	var orig []int
	cp := copySlice(orig)
	require.Nil(t, cp)
}

func TestRemoveElement_ValidIndex(t *testing.T) {
	input := []int{10, 20, 30, 40}
	res := removeElement(input, 1)

	require.Equal(t, []int{10, 30, 40}, res)
}

func TestRemoveElement_InvalidIndex(t *testing.T) {
	input := []int{10, 20, 30}

	resNeg := removeElement(input, -1)
	resBig := removeElement(input, 3)

	require.Equal(t, input, resNeg)
	require.Equal(t, input, resBig)
}
