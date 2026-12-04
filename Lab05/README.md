# Lab 5 – Dining Philosophers

## Description

An implementation of the Dining Philosophers problem using goroutines and buffered channels.

Resource ordering prevents circular waiting by ensuring philosophers acquire the lower-numbered fork first.

## Authors

- Original author: Joseph Kehoe
- Modified by: Isabel Rafter (C00303465)

## Licence

This project is licensed under the GNU General Public License, version 3 or later (GPL-3.0-or-later).

## Installation and Execution

Run from the project root:

`go run ./Lab05/DiningPhilosophers`

## Requirements

- Go 1.27.2
- No external libraries required.

## Files

- `DiningPhilosophers/main.go` – Dining Philosophers implementation.
- `README.md` – Project documentation.

## Testing

Successfully tested with five philosophers completing three thinking and eating cycles each.

## TODO

No further modifications currently planned.
## GitHub Repository
https://github.com/IRafter/Concurrency-Development
