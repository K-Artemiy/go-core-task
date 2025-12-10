package main

import (
	"fmt"
)

type WaitGroup struct {
	sem chan struct{}
}

func NewWaitGroup(max int) *WaitGroup {
	return &WaitGroup{
		sem: make(chan struct{}, max),
	}
}

func (wg *WaitGroup) Add() {
	wg.sem <- struct{}{}
}

func (wg *WaitGroup) Done() {
	<-wg.sem
}

func (wg *WaitGroup) Wait() {
	for i := 0; i < cap(wg.sem); i++ {
		wg.sem <- struct{}{}
	}

	for i := 0; i < cap(wg.sem); i++ {
		<-wg.sem
	}
}

func main() {
	wg := NewWaitGroup(3)

	for i := range 3 {
		wg.Add()
		go func(id int) {
			defer wg.Done()
			fmt.Println("Горутина:", id)
		}(i)
	}

	wg.Wait()
	fmt.Println("Все горутины закончили своё выполнение")
}
