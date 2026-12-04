# Lab 6 – Producer-Consumer

## Description

A Go implementation of the Producer-Consumer problem based on the supplied C++ template.

The program uses 50 producers, 50 consumers and a shared buffered channel with a capacity of 20 events.

## Authors

- Original template: Joseph Kehoe
- Go implementation: Isabel Rafter (C00303465)

## Licence

GNU General Public License, version 3 or later (GPL-3.0-or-later).

## Installation and Execution

Run from the project root:

`go run ./Lab06/ProducerConsumer`

## Requirements

- Go 1.27.2
- No external libraries required.

## Files

- `ProducerConsumer/main.go` – Event creation, production, consumption and synchronisation.
- `README.md` – Project documentation.

## Testing

The program successfully terminated with all producer and consumer goroutines completing and zero events remaining in the buffer.

## TODO

No further modifications currently planned.
## GitHub Repository
https://github.com/IRafter/Concurrency-Development
