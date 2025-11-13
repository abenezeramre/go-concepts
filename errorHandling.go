package main

import (
	"errors"
	"fmt"
)

// divide performs division and returns an error if the divisor is zero.
func divide(a, b float64) (float64, error) {
	if b == 0 {
		return 0, errors.New("cannot divide by zero")
	}
	return a / b, nil
}

// DemonstrateErrors shows how to handle errors in Go.
func DemonstrateErrors() {
	fmt.Println("--- Demonstrating Error Handling ---")

	// Successful division
	result, err := divide(10, 2)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 2 =", result)
	}

	// Division by zero
	result, err = divide(10, 0)
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("10 / 0 =", result)
	}
}
