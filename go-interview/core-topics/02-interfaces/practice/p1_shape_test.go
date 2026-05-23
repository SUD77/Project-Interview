package practice

import (
	"math"
	"testing"
)

func TestShape(t *testing.T) {
	r := Rectangle{Width: 3, Height: 4}
	if got := r.Area(); got != 12 {
		t.Errorf("Rectangle.Area() = %v, want 12", got)
	}
	if got := r.Perimeter(); got != 14 {
		t.Errorf("Rectangle.Perimeter() = %v, want 14", got)
	}

	c := Circle{Radius: 5}
	wantArea := math.Pi * 25
	if got := c.Area(); math.Abs(got-wantArea) > 1e-9 {
		t.Errorf("Circle.Area() = %v, want %v", got, wantArea)
	}
	wantPerimeter := 2 * math.Pi * 5
	if got := c.Perimeter(); math.Abs(got-wantPerimeter) > 1e-9 {
		t.Errorf("Circle.Perimeter() = %v, want %v", got, wantPerimeter)
	}

	// PrintShapeInfo must accept any Shape without panicking
	var s Shape = Rectangle{Width: 1, Height: 1}
	PrintShapeInfo(s)
}
