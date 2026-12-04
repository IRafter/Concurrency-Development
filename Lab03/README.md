# Lab 3 – Barriers and Parallel Fibonacci

## 1. Project Licence

This project is licensed under the GNU General Public License, version 3 or later (GPL-3.0-or-later).

## 2. Authors

- Original template: Dr. Joseph Kehoe
- Modified by: Isabel Rafter
- Student Number: C00303465
- Module: Concurrent Development

## 3. Installation and Running

Ensure that Go is installed on your machine.

From the project root, run:

```powershell
go mod download
go run ./Lab03/SimpleBarrier
go run ./Lab03/Rendezvous
go run ./Lab03/FibAndParallelFib
```

## 4. Required Libraries and Environment

- Go 1.27.2
- JetBrains GoLand
- Windows
- golang.org/x/sync/semaphore

## 5. TO DO

All three exercises have been implemented and successfully executed.

The SimpleBarrier implementation is designed for single use and does not reset automatically.

No further modifications are currently planned.

## 6. Project Files

- `SimpleBarrier/barrier.go`: Implements a barrier using a mutex, a shared arrival counter and a semaphore.
- `Rendezvous/Rendezvous.go`: Demonstrates synchronisation between goroutines.
- `FibAndParallelFib/main.go`: Demonstrates sequential and parallel Fibonacci calculations.
- `SimpleBarrier/LICENSE`: Contains the GPL licence.
- `README.md`: Provides project documentation and execution instructions.

## 7. Implementation and Testing

### Simple Barrier

The program launches ten goroutines. Each goroutine completes Part A before arriving at the barrier.

A mutex protects the shared arrival counter. When the final goroutine arrives, the semaphore releases the waiting goroutines, allowing them to proceed to Part B.

The program was executed multiple times to verify that all ten goroutines completed Part A before any goroutine began Part B.

The order of execution varied between runs, but the barrier consistently maintained the required separation between the two phases.

### Rendezvous

This exercise demonstrates synchronisation between goroutines, ensuring that all participants reach a specified point before continuing execution.

The program was successfully executed, and the ordering of the two phases was verified.

### Fibonacci and Parallel Fibonacci

This exercise explores sequential and parallel approaches to recursive Fibonacci calculations.

The number of iterations was limited to avoid excessive goroutine creation. The program was successfully executed.

## GitHub Repository

https://github.com/IRafter/Concurrency-Development