// Name: Isabel Rafter
// Student Number: C00303465
// Module: Concurrent Development
// Lab 3: Rendezvous Go Code

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

//Global variables shared between functions --A BAD IDEA

func WorkWithRendezvous(wg *sync.WaitGroup, barrier *sync.WaitGroup, Num int) bool {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Part A", Num)
	//Rendezvous here
	// Signal that this goroutine has completed Part A
	barrier.Done()

	// Wait until all goroutines have completed Part A
	barrier.Wait()

	fmt.Println("PartB", Num)
	wg.Done()
	return true
}

func main() {
	var wg sync.WaitGroup
	var barrier sync.WaitGroup
	threadCount := 5

	// Register all five goroutines with the barrier
	barrier.Add(threadCount)

	wg.Add(threadCount)
	for N := range threadCount {
		go WorkWithRendezvous(&wg, &barrier, N)
	}
	wg.Wait() // Wait until all five goroutines have finished

}
