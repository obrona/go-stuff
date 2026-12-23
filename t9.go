// go:build ignore

package main

import (
	"fmt"
	"sync"
)

// try to make a read write lock with first come first serve priority.
// compile with -race.

type Waiter struct {
	side string // either "r" or "w"
	ch   chan int
}

type RWLock struct {
	mu *sync.Mutex
	q  []Waiter

	readers_inside int
	writers_inside int
}

func NewRWLock() *RWLock {
	return &RWLock{
		mu:             &sync.Mutex{},
		q:              []Waiter{},
		readers_inside: 0,
		writers_inside: 0,
	}
}

func (lk *RWLock) next_phase() {
	if len(lk.q) == 0 {
		return
	}

	if lk.q[0].side == "r" {
		for len(lk.q) > 0 && lk.q[0].side == "r" {
			front := lk.q[0]
			lk.q = lk.q[1:]
			lk.readers_inside++
			close(front.ch)
		}
	} else if lk.q[0].side == "w" {
		front := lk.q[0]
		lk.q = lk.q[1:]
		lk.writers_inside++
		close(front.ch)
	}
}

func (lk *RWLock) RLock() {
	lk.mu.Lock()

	if lk.readers_inside == 0 && lk.writers_inside == 0 {
		lk.readers_inside++
		lk.mu.Unlock()
		return
	} else if lk.readers_inside > 0 && len(lk.q) == 0 {
		if len(lk.q) == 0 {
			lk.readers_inside++
			lk.mu.Unlock()
			return
		}
	} else {
		c := make(chan int, 1)
		lk.q = append(lk.q, Waiter{"r", c})
		lk.mu.Unlock()
		<-c
	}
}

func (lk *RWLock) RUnlock() {
	lk.mu.Lock()
	defer lk.mu.Unlock()

	lk.readers_inside--
	if lk.readers_inside == 0 {
		lk.next_phase()
	}
}

func (lk *RWLock) WLock() {
	lk.mu.Lock()

	if lk.readers_inside == 0 && lk.writers_inside == 0 {
		lk.writers_inside++
		lk.mu.Unlock()
		return
	} else {
		c := make(chan int, 1)
		lk.q = append(lk.q, Waiter{"w", c})
		lk.mu.Unlock()
		<-c
	}
}

func (lk *RWLock) WUnlock() {
	lk.mu.Lock()
	defer lk.mu.Unlock()

	lk.writers_inside--
	lk.next_phase()
}

func test() {
	cnt := 0
	var wg sync.WaitGroup
	rwlock := NewRWLock()

	for range 5 {
		wg.Go(func() {
			for range 10000 {
				rwlock.WLock()
				cnt++
				rwlock.WUnlock()
			}

		})
	}

	for range 10 {
		wg.Go(func() {
			for range 10000 {
				rwlock.RLock()
				c := cnt
				c++
				rwlock.RUnlock()
			}
		})
	}

	wg.Wait()
	fmt.Printf("%d", cnt)
}

func main() {
	test()
}
