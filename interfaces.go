package main

import (
	"fmt"
	"math"
)

// Shape is an interface that defines a contract for shapes.
// Any type that has an `area() float64` method implements this interface.
type Shape interface {
	area() float64
}

// Circle struct
type Circle struct {
	radius float64
}

// Rectangle struct
type Rectangle struct {
	width, height float64
}

// Circle's implementation of the area method.
func (c Circle) area() float64 {
	return math.Pi * c.radius * c.radius
}

// Rectangle's implementation of the area method.
func (r Rectangle) area() float64 {
	return r.width * r.height
}

// printArea takes any Shape and prints its area.
func printArea(s Shape) {
	fmt.Printf("Area of shape: %0.2f\n", s.area())
}

// DemonstrateInterfaces shows how to use interfaces in Go.
func DemonstrateInterfaces() {
	fmt.Println("--- Demonstrating Interfaces ---")
	c := Circle{radius: 5}
	r := Rectangle{width: 3, height: 4}

	printArea(c)
	printArea(r)
}
