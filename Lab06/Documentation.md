# Lab 6 - Producer-Consumer

## Implementation
Adapted the supplied C++ template into Go.
Used 50 producer goroutines, 50 consumer goroutines
and a buffered channel with a capacity of 20.

## Concepts
Producers block when the buffer is full.
Consumers block when the buffer is empty.
A WaitGroup ensures all goroutines complete.

## Testing
The program successfully terminated with zero
events remaining in the shared buffer.
