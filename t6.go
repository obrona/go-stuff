//go:build ignore

package main

import (
	"fmt"
	"sync"
)

func MakeStage(inputCh <-chan int, f func(int) int) <-chan int {
	out := make(chan int)
	wg := sync.WaitGroup{}

	for range 4 {
		wg.Go(func() {
			for input := range inputCh {
				out <- f(input)
			}
		})
	}

	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

func main() {
	f0 := func(x int) int { return x + 1 }
	f1 := func(x int) int { return 2 * x }

	input := make(chan int)
	out0 := MakeStage(input, f0)
	out1 := MakeStage(out0, f1)

	go func() {
		for i := range 100 {
			input <- i
		}
		close(input)
	}()

	for x := range out1 {
		fmt.Println(x)
	}

}
