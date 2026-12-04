# Lab 4 – Barrier ADT and Reusable Barrier

## Description

This lab explores the implementation of barriers in Go using abstract data types, atomic variables and channels.

## Files

- `SimpleBarrierADT/main.go` – A simple barrier encapsulated within a struct, using a mutex and an unbuffered channel.
- `ReusableBarrier/barrier.go` – A modified barrier implementation using an atomic counter and two synchronisation channels.

## Modifications

- Replaced the mutex with `atomic.Int64`.
- Introduced a second synchronisation channel to support barrier reuse.
- Added three rounds to demonstrate repeated use of the barrier.

## Running the Programs

Run the following commands from the project root:

```powershell
go run ./Lab04/SimpleBarrierADT
```

```powershell
go run ./Lab04/ReusableBarrier
```

## Testing

The Simple Barrier ADT was successfully tested with five goroutines.

The reusable barrier was successfully tested with ten goroutines over three consecutive rounds. In each round, all goroutines completed Part A before proceeding to Part B.

## Requirements

- Go 1.27.2
- Windows
- No external libraries required.

## Authors

- Original code: Dr. Joseph Kehoe
- Modified by: Isabel Rafter (C00303465)

## Licence

GNU General Public License v3 or later (GPL-3.0-or-later).

## TODO

No further modifications currently planned.
## GitHub Repository
https://github.com/IRafter/Concurrency-Development
