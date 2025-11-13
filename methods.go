package main

import "fmt"

func DemonstrateMethods() {
	// Create a Circle object
	myCircle := CircleWithMethod{radius: 5}

	// Call the area method on myCircle
	fmt.Printf("Area of the circle: %.2f\n", myCircle.area())
}

// Define a struct
type CircleWithMethod struct {
	radius float64
}

// Define a method for the Circle struct
func (c CircleWithMethod) area() float64 {
	return 3.14 * c.radius * c.radius
}
