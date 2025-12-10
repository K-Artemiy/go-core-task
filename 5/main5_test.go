package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestIntersect_FromTask(t *testing.T) {
	a := []int{65, 3, 58, 678, 64}
	b := []int{64, 2, 3, 43}

	has, vals := intersect(a, b)

	require.True(t, has)
	require.ElementsMatch(t, []int{64, 3}, vals)
}

func TestIntersect_NoIntersection(t *testing.T) {
	a := []int{1, 2, 3}
	b := []int{4, 5, 6}

	has, vals := intersect(a, b)

	require.False(t, has)
	require.Empty(t, vals)
}

func TestIntersect_WithDuplicates(t *testing.T) {
	a := []int{1, 2, 2, 3, 3}
	b := []int{2, 3, 3, 4}

	has, vals := intersect(a, b)

	require.True(t, has)
	require.ElementsMatch(t, []int{2, 3}, vals)
}

func TestIntersect_EmptySlice(t *testing.T) {
	a := []int{}
	b := []int{1, 2, 3}

	has, vals := intersect(a, b)
	require.False(t, has)
	require.Empty(t, vals)
}
