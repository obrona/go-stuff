//go:build ignore

// worker pool with a load balancer: each request goes to the least-loaded worker

package main

import (
	"container/heap"
	"context"
	"errors"
	"fmt"
	"sync"
)

var ErrPoolClosed = errors.New("worker pool is shut down")

type Request struct {
	fn func() any
	c  chan any // buffered(1) so a worker never blocks if the caller walked away
}

type Worker struct {
	input   chan *Request // buffered: this worker's queue
	done    chan *Worker  // shared with the pool: "I finished one request"
	pending int           // queued + in-progress requests (only touched by manager)
	idx     int           // position in the heap (maintained by Swap/Push)
}

func (w *Worker) work() {
	for req := range w.input { // exits once input is closed AND drained
		req.c <- req.fn()
		w.done <- w
	}
}

// WorkerHeap is a min-heap of workers ordered by pending count.
type WorkerHeap []*Worker

func (h WorkerHeap) Len() int           { return len(h) }
func (h WorkerHeap) Less(i, j int) bool { return h[i].pending < h[j].pending }
func (h WorkerHeap) Swap(i, j int) {
	h[i], h[j] = h[j], h[i]
	h[i].idx = i
	h[j].idx = j
}

func (h *WorkerHeap) Push(x any) {
	w := x.(*Worker)
	w.idx = len(*h)
	*h = append(*h, w)
}

func (h *WorkerHeap) Pop() any {
	old := *h
	n := len(old)
	w := old[n-1]
	old[n-1] = nil
	w.idx = -1
	*h = old[:n-1]
	return w
}

type WorkerPool struct {
	ctx        context.Context
	cancel     context.CancelFunc
	wg         sync.WaitGroup
	workers    WorkerHeap
	input      chan *Request
	daemonDone chan int
	done       chan *Worker

	numWorkers      int
	maxPendingTasks int
}

func NewWorkerPool() *WorkerPool {
	numWorkers := 10
	maxPendingTasks := 5

	ctx, cancel := context.WithCancel(context.Background())
	wp := &WorkerPool{
		ctx:        ctx,
		cancel:     cancel,
		wg:         sync.WaitGroup{},
		workers:    WorkerHeap{},
		input:      make(chan *Request),
		daemonDone: make(chan int),
		done:       make(chan *Worker),

		numWorkers:      numWorkers,
		maxPendingTasks: maxPendingTasks,
	}

	// spawn the workers
	for range numWorkers {
		worker := &Worker{
			input:   make(chan *Request, maxPendingTasks),
			done:    wp.done,
			pending: 0,
			idx:     len(wp.workers),
		}

		heap.Push(&wp.workers, worker)

		wp.wg.Go(worker.work) // Go does Add(1) and Done() for us
	}

	go wp.run()

	return wp
}

// the worker pool daemon thread runs this.
// it cannot block when sending an input into a worker
func (wp *WorkerPool) run() {
	defer close(wp.daemonDone)
	for {
		// if all workers are full, input will be nil and no new tasks will be submitted.
		// so Submit(fn) will block.
		// sending to a nil channel is blocking so in a select statemen it will skip
		var input chan *Request
		if wp.workers[0].pending < wp.maxPendingTasks {
			input = wp.input
		}

		select {
		case req := <-input:
			w := wp.workers[0]
			w.pending++
			w.input <- req
			heap.Fix(&wp.workers, 0)

		case w := <-wp.done:
			w.pending--
			heap.Fix(&wp.workers, w.idx)

		case <-wp.ctx.Done():
			return

			// no need for default. for a worker to accept, run() must receive from done channel 1st
			// if you are concerned about not being able to accept jobs when input is assigned to nil.
		}
	}
}

// if worker pool is not shutdown, will block until daemon thread is ready to push the task
// to a avvailable worker.
func (wp *WorkerPool) Submit(fn func() any) (<-chan any, error) {
	c := make(chan any, 1)
	req := &Request{fn, c}
	select {
	case wp.input <- req:
		return c, nil
	case <-wp.ctx.Done():
		return nil, ErrPoolClosed
	}
}

// when this function returns, the worker pool daemon thread and all worker threads have exited.
func (wp *WorkerPool) Shutdown() {
	wp.cancel() // don't close wp.input: a concurrent/later Submit would panic sending on it
	<-wp.daemonDone

	outstanding := 0
	for _, w := range wp.workers {
		close(w.input)
		if w.pending > 0 {
			outstanding += w.pending
		}
	}

	// safe to mutate worker w as daemon thread for worker pool has exited.
	for range outstanding {
		w := <-wp.done
		w.pending--
		heap.Fix(&wp.workers, w.idx)
	}

	wp.wg.Wait()
}

func main() {
	wp := NewWorkerPool()
	for i := range 1000 {
		c, err := wp.Submit(func() any {
			//time.Sleep(1 * time.Millisecond)
			return i
		})

		if err != nil {
			fmt.Println("submit: ", err)
		}

		res := (<-c).(int)
		fmt.Println("result is ", res)
	}

	wp.Shutdown()

	_, err := wp.Submit(func() any { return 69 })
	fmt.Println(err)

}
