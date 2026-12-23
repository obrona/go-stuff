//go:build ignore

package main

import (
	"fmt"
	"sync"
)

type Barrier struct {
	mu           *sync.Mutex
	cond_outside *sync.Cond
	cond_inside  *sync.Cond
	cnt          int
	front_gate   bool // false means open, true means closed
	back_gate    bool
	num_procs    int
}

func NewBarrier(n int) *Barrier {
	if n < 2 {
		panic("num of threads need to be >= 2")
	}

	mu := &sync.Mutex{}
	cond_outside := sync.NewCond(mu)
	cond_inside := sync.NewCond(mu)
	return &Barrier{
		mu,
		cond_outside,
		cond_inside,
		n,
		false,
		true,
		n,
	}
}

func (b *Barrier) arrive_and_wait() {
	b.mu.Lock()
	defer b.mu.Unlock()

	for b.front_gate {
		b.cond_outside.Wait()
	}

	if b.cnt == 1 {
		b.front_gate = true
		b.back_gate = false
		b.cond_inside.Broadcast()
	} else {
		b.cnt--
		for b.back_gate {
			b.cond_inside.Wait()
		}
		b.cnt++
	}

	if b.cnt == b.num_procs {
		b.back_gate = true
		b.front_gate = false
		b.cond_outside.Broadcast()
	}

}

func test() {
	store := make([]int, 6)
	bar := NewBarrier(6)
	var wg sync.WaitGroup

	for i := range 6 {
		wg.Go(func() {
			for k := range 100000 {
				store[(i+k)%6]++
				bar.arrive_and_wait()
			}
		})
	}

	wg.Wait()
	for _, v := range store {
		fmt.Printf("%d ", v)
	}
}

func main() {
	test()
}
