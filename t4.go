//go:build ignore

package main

import (
	"context"
	"fmt"
)

func fibProducer() (<-chan int, context.CancelFunc) {
	out := make(chan int)
	ctx, cancel := context.WithCancel(context.Background())

	go func() {
		a, b := 0, 1
		for {
			select {
			case <-ctx.Done():
				return
			case out <- a:
				a, b = b, a+b
			}
		}
	}()

	return out, cancel
}

func main() {
	out, cancel := fibProducer()

	for range 10 {
		fmt.Println(<-out)
	}

	cancel()
}
