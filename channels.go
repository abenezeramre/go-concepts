package main

import "fmt"

// DemonstrateChannels shows how to use channels for communication.
func DemonstrateChannels() {
	fmt.Println("--- Demonstrating Channels ---")

	// Create a new channel of strings.
	messages := make(chan string)

	// Start a new goroutine that sends a message to the channel.
	go func() { messages <- "ping" }()

	// Wait for and receive the message from the channel.
	msg := <-messages
	fmt.Println(msg)
}
