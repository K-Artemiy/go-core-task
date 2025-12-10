package main

import (
	"fmt"
)

func startPipeline(in <-chan uint8, out chan<- float64) {
	go func() {
		defer close(out)

		for v := range in {
			f := float64(v)
			out <- f * f * f
		}
	}()
}

func main() {
	in := make(chan uint8)
	out := make(chan float64)

	startPipeline(in, out)

	go func() {
		defer close(in)
		for _, v := range []uint8{1, 2, 3, 4, 5} {
			in <- v
		}
	}()

	for res := range out {
		fmt.Println("Результат:", res)
	}
}
