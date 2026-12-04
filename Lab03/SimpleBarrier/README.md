# Lab 3 – Barrier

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
```

## 4. Required Libraries and Environment

- Go 1.27.2
- JetBrains GoLand
- Windows
- golang.org/x/sync/semaphore

## 5. TO DO

The required single-use barrier has been implemented and tested. There are no known outstanding functional issues.

The barrier is designed for single use and does not reset automatically.

## 6. Project Files

- `barrier.go`: Implements a barrier using a mutex, a shared arrival counter and a semaphore.
- `README.md`: Provides project documentation and execution instructions.

## 7. Implementation and Testing

The program launches ten goroutines. Each goroutine completes Part A before arriving at the barrier.

A mutex protects the shared arrival counter. When the final goroutine arrives, the semaphore releases the waiting goroutines, allowing them to proceed to Part B.

The program was executed multiple times to verify that all ten goroutines completed Part A before any goroutine began Part B.

The order of execution varied between runs, but the barrier consistently maintained the required separation between the two phases.