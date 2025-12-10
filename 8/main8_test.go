package main

import (
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestWaitGroup_WaitsForAll(t *testing.T) {
	wg := NewWaitGroup(5)

	var counter int32

	for i := 0; i < 3; i++ {
		wg.Add()
		go func() {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
			atomic.AddInt32(&counter, 1)
		}()
	}

	wg.Wait()

	require.Equal(t, int32(3), atomic.LoadInt32(&counter))
}

func TestWaitGroup_MaxSlots(t *testing.T) {
	wg := NewWaitGroup(2)

	wg.Add()
	wg.Add()

	done := make(chan struct{})

	go func() {
		wg.Add()
		close(done)
	}()

	select {
	case <-done:
		t.Fatal("Add should be blocked when all slots are taken")
	case <-time.After(50 * time.Millisecond):
	}

	wg.Done()
	select {
	case <-done:
	case <-time.After(50 * time.Millisecond):
		t.Fatal("Add should proceed after Done frees a slot")
	}
}
