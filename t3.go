//go:build ignore

package main

import (
	"fmt"
	"sync"
)

var lock = make(chan int, 1)
var cnt = 0

func SafeIncr() {
	lock <- 1
	cnt++
	<-lock
}

func main() {
	add := func(wg *sync.WaitGroup) {
		defer wg.Done()
		for range 100 {
			SafeIncr()
		}
	}

	var wg sync.WaitGroup
	wg.Add(10)
	for range 10 {
		go add(&wg)
	}

	wg.Wait()
	fmt.Println(cnt)
}
