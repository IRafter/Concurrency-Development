// Dining Philosophers Template Code
// Author: Joseph Kehoe
// Created: 21/10/24
//GPL Licence
// MISSING:
// 1. Readme
// 2. Full licence info.
// 3. Comments
// 4. It can Deadlock!
// Modified by: Isabel Rafter
// Student ID: C00303465

package main

import (
	"fmt"
	"math/rand/v2"
	"sync"
	"time"
)

// Simulates a philosopher thinking for a random duration.
func think(index int) {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Phil: ", index, "was thinking")
}

// Simulates a philosopher eating for a random duration.
func eat(index int) {
	var X time.Duration
	X = time.Duration(rand.IntN(5))
	time.Sleep(X * time.Second) //wait random time amount
	fmt.Println("Phil: ", index, "was eating")
}

func getForks(index int, forks map[int]chan bool) {
	left := index
	right := (index + 1) % 5

	// Acquire the lower-numbered fork first
	// to prevent circular waiting and deadlock.
	if left < right {
		forks[left] <- true
		forks[right] <- true
	} else {
		forks[right] <- true
		forks[left] <- true
	}
}

// Releases both forks after the philosopher finishes eating.
func putForks(index int, forks map[int]chan bool) {
	<-forks[index]
	<-forks[(index+1)%5]
}

func doPhilStuff(index int, wg *sync.WaitGroup, forks map[int]chan bool) {
	defer wg.Done()

	// Each philosopher completes three cycles.
	for cycle := 0; cycle < 3; cycle++ {
		think(index)
		getForks(index, forks)
		eat(index)
		putForks(index, forks)
	}
}

func main() {
	var wg sync.WaitGroup
	philCount := 5
	wg.Add(philCount)

	forks := make(map[int]chan bool)
	for k := range philCount {
		forks[k] = make(chan bool, 1)
	} //set up forks
	for N := range philCount {
		go doPhilStuff(N, &wg, forks)
	} //start philosophers
	wg.Wait() // Wait until all five philosopher goroutines finish.

} //main
