package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestStartPipeline_CubesNumbers(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	startPipeline(in, out)

	go func() {
		defer close(in)
		for _, v := range []uint8{1, 2, 3} {
			in <- v
		}
	}()

	var results []float64
	for v := range out {
		results = append(results, v)
	}

	require.Equal(t, []float64{1, 8, 27}, results)
}

func TestStartPipeline_EmptyInput(t *testing.T) {
	in := make(chan uint8)
	out := make(chan float64)

	startPipeline(in, out)

	close(in)

	var results []float64
	for v := range out {
		results = append(results, v)
	}

	require.Empty(t, results)
}
