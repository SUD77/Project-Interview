package practice

// P1. Implement a Shape interface
//
// Define a Shape interface with Area() float64 and Perimeter() float64.
// Implement it for Rectangle and Circle.
// Write a function PrintShapeInfo(s Shape) that prints the area and perimeter.
//
// Hint: use math.Pi for circle calculations.

type Shape interface {
	// TODO: define methods
}

type Rectangle struct {
	Width, Height float64
}

type Circle struct {
	Radius float64
}

// TODO: implement Area() and Perimeter() for Rectangle

// TODO: implement Area() and Perimeter() for Circle

func PrintShapeInfo(s Shape) {
	// TODO: implement
}
