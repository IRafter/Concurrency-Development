# Lab 2 – Synchronisation in Go

## Description

This lab explores concurrent programming and synchronisation techniques in Go.

## Exercises

- Mutex – Protects a shared counter using mutual exclusion.
- Atomic – Uses atomic operations to safely update a shared counter.
- Signals – Uses channels to synchronise goroutines.
- Semaphore – Uses a buffered channel to limit concurrent access.
- SemaphoreInGo – Uses a weighted semaphore to control concurrency when calculating Collatz sequences.

## Installation and Execution

Run each exercise from its respective directory using `go run .`.

## Requirements

- Go 1.27.2
- golang.org/x/sync/semaphore

Install dependencies from the project root using `go mod download`.

## Authors

- Original lab materials: Joseph Kehoe
- Completed by: Isabel Rafter (C00303465)

## Licence

Refer to the applicable project licence and original source code notices.

## Testing

All five exercises were successfully executed.

## TODO

No further modifications currently planned.
## GitHub Repository
https://github.com/IRafter/Concurrency-Development
