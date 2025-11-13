package main

import (
	"fmt"
	"time"
)

func say(s string) {
	for i := 0; i < 3; i++ {
		time.Sleep(100 * time.Millisecond)
		fmt.Println(s)
	}
}

// DemonstrateGoroutines shows how to use goroutines for concurrency.
func DemonstrateGoroutines() {
	fmt.Println("--- Demonstrating Goroutines ---")
	go say("world") // Start a new goroutine
	say("hello")   // Run in the main goroutine
}
