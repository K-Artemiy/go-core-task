package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func makeIntChan(vals []int) <-chan int {
	ch := make(chan int)
	go func() {
		defer close(ch)
		for _, v := range vals {
			ch <- v
		}
	}()
	return ch
}

func TestMerge_MergeValues(t *testing.T) {
	ch1 := makeIntChan([]int{1, 2, 3})
	ch2 := makeIntChan([]int{10, 20})
	ch3 := makeIntChan([]int{})

	out := merge(ch1, ch2, ch3)

	var res []int
	for v := range out {
		res = append(res, v)
	}

	require.ElementsMatch(t, []int{1, 2, 3, 10, 20}, res)
}

func TestMerge_NoChannels(t *testing.T) {
	out := merge[int]()

	var res []int
	for v := range out {
		res = append(res, v)
	}
	require.Empty(t, res)
}
