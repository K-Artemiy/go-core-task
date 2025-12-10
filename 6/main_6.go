package main

import (
	"fmt"
	"math/rand"
)

func randomGenerator() <-chan int {
	ch := make(chan int)

	go func() {
		for {
			n := rand.Intn(100)
			ch <- n
		}
	}()

	return ch
}

func main() {
	ch := randomGenerator()

	for range 10 {
		n := <-ch
		fmt.Println("got:", n)
	}
}
