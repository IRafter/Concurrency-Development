// Modified by: Isabel Rafter - C00303465
// Description:
// A reusable two-phase barrier implemented using
// an atomic counter and two unbuffered channels.
//
// Modifications:
// 1. Replaced the mutex with atomic.Int64.
// 2. Introduced a second synchronisation channel.
// 3. Added three rounds to demonstrate barrier reuse.
//
// Testing:
// Successfully executed three rounds with ten goroutines.
// Race detector check unavailable because CGO is disabled.
//Barrier.go Template Code
//Copyright (C) 2024 Dr. Joseph Kehoe

// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <http://www.gnu.org/licenses/>.

//--------------------------------------------
// Author: Joseph Kehoe (Joseph.Kehoe@setu.ie)
// Created on 30/9/2024
// Modified by:
// Description:
// A simple barrier implemented using mutex and unbuffered channel
// Issues:
// None I hope
//1. Change mutex to atomic variable
//2. Make it a reusable barrier
//--------------------------------------------

package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"time"
)

// Place a barrier in this function --use Mutex's and Semaphores
func doStuff(goNum int, arrived *atomic.Int64, max int, wg *sync.WaitGroup, theChan chan bool, resetChan chan bool) bool {
	for round := 1; round <= 3; round++ {
		time.Sleep(time.Second)
		fmt.Println("Round", round, "Part A", goNum)
		//we wait here until everyone has completed part A
		if arrived.Add(1) == int64(max) {
			// Last to arrive signals all waiting goroutines
			for i := 0; i < max-1; i++ {
				theChan <- true
			}
		} else {
			// Wait until signalled
			<-theChan
		} //end of if-else
		// Second phase: wait until everyone has passed the first barrier
		// Second phase: wait until all goroutines have left
		// the first barrier
		if arrived.Add(-1) == 0 {
			for i := 0; i < max-1; i++ {
				resetChan <- true
			}
		} else {
			<-resetChan
		}
		fmt.Println("Round", round, "Part B", goNum)
	}
	wg.Done()
	return true
} //end-doStuff

func main() {
	totalRoutines := 10
	var arrived atomic.Int64
	var wg sync.WaitGroup
	wg.Add(totalRoutines)
	//we will need some of these
	theChan := make(chan bool) //use unbuffered channel in place of semaphore
	resetChan := make(chan bool)
	for i := range totalRoutines { //create the go Routines here
		go doStuff(i, &arrived, totalRoutines, &wg, theChan, resetChan)
	}
	wg.Wait() //wait for everyone to finish before exiting
} //end-main
