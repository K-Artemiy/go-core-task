package main

import (
	"fmt"
	"sync"
)

func merge[T any](chs ...<-chan T) <-chan T {
	out := make(chan T)

	go func() {
		var wg sync.WaitGroup
		wg.Add(len(chs))

		for _, ch := range chs {
			go func(chLocal <-chan T) {
				defer wg.Done()
				for v := range chLocal {
					out <- v
				}
			}(ch)
		}

		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	ch1 := make(chan int)
	ch2 := make(chan int)
	ch3 := make(chan int)

	go func() {
		defer close(ch1)
		for i := 0; i < 3; i++ {
			ch1 <- i
		}
	}()

	go func() {
		defer close(ch2)
		for i := 100; i < 103; i++ {
			ch2 <- i
		}
	}()

	go func() {
		defer close(ch3)
		for i := 1000; i < 1003; i++ {
			ch3 <- i
		}
	}()

	merged := merge(ch1, ch2, ch3)
	for v := range merged {
		fmt.Println("merged:", v)
	}
}
