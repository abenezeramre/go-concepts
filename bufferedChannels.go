package main

import (
	"fmt"
	"time"
)

func main() {
	// Create a buffered channel with a capacity of 2
	messages := make(chan string, 2)

	// These sends will not block because the channel has capacity
	messages <- "buffered"
	messages <- "channel"

	// This send would block if the channel capacity was 2 and no receiver was ready
	// messages <- "third"

	fmt.Println("Sent two messages to the buffered channel.")

	// Receives will now happen without blocking the sender
	fmt.Println(<-messages)
	fmt.Println(<-messages)

	// Example with a goroutine and buffered channel
	fmt.Println("\n--- Buffered Channel with Goroutine ---")
	bufferedChan := make(chan int, 3)

	go func() {
		for i := 0; i < 5; i++ {
			fmt.Printf("Goroutine: Sending %d\n", i)
			bufferedChan <- i // This will block after 3 sends until main goroutine receives
		}
		close(bufferedChan)
	}()

	time.Sleep(time.Millisecond * 100) // Give goroutine a moment to start

	for msg := range bufferedChan {
		fmt.Printf("Main: Received %d\n", msg)
		time.Sleep(time.Millisecond * 50) // Simulate some work
	}

	fmt.Println("Finished buffered channel example.")
}
