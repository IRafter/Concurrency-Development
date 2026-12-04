// Producer-Consumer Lab
// Original C++ template: Joseph Kehoe
// Go implementation: Isabel Rafter
// Student ID: C00303465
// SPDX-License-Identifier: GPL-3.0-or-later

package main

import (
	"fmt"
	"sync"
)

const numThreads = 100
const bufferSize = 20
const numLoops = 10

// Event represents an item created by a producer.
type Event struct {
	ID int
}

// Consume processes an event.
func (e Event) consume() {
	fmt.Println("Consumed event:", e.ID)
}

// Producer creates events and adds them to the buffer.
func producer(id int, buffer chan Event, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < numLoops; i++ {
		event := Event{ID: id*numLoops + i}
		buffer <- event
		fmt.Println("Produced event:", event.ID)
	}
}

// Consumer retrieves and processes events from the buffer.
func consumer(buffer chan Event, wg *sync.WaitGroup) {
	defer wg.Done()

	for i := 0; i < numLoops; i++ {
		event := <-buffer
		event.consume()
	}
}

func main() {
	var wg sync.WaitGroup

	// Buffered channel acts as a thread-safe shared buffer.
	buffer := make(chan Event, bufferSize)

	wg.Add(numThreads)

	// Start 50 producers and 50 consumers.
	for i := 0; i < numThreads/2; i++ {
		go producer(i, buffer, &wg)
		go consumer(buffer, &wg)
	}

	// Wait for all goroutines to finish.
	wg.Wait()
	close(buffer)

	fmt.Println("All producers and consumers finished.")
	fmt.Println("Events remaining in buffer:", len(buffer))
}
