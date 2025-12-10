package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestRandomGenerator(t *testing.T) {
	ch := randomGenerator()

	for range 5 {
		select {
		case v := <-ch:
			require.GreaterOrEqual(t, v, 0)
			require.Less(t, v, 100)
		case <-time.After(time.Second):
			t.Fatal("timeout waiting for value from randomGenerator")
		}
	}
}
