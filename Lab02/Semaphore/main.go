// Name: Isabel Rafter
// Student Number: C00303465
// Module: Concurrent Development
// Lab 2: Semaphore using Signals

package main

import (
	"fmt"
	"sync"
	"time"
)

// make struct containing channel
// add init, acquire and release
type semaphore struct {
	theCounter chan struct{}
}

func (sem *semaphore) Init(capacity int) {
	sem.theCounter = make(chan struct{}, capacity)
}

func (sem *semaphore) Acquire() {
	sem.theCounter <- struct{}{}
}

func (sem *semaphore) Release() {
	<-sem.theCounter
}

func main() {
	maxGoroutines := 5
	var sem semaphore
	sem.Init(maxGoroutines)

	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			sem.Acquire()
			defer sem.Release()

			// Simulate a task
			fmt.Printf("Running task %d\n", i)
			time.Sleep(2 * time.Second)
		}(i)
	}
	wg.Wait()
}
