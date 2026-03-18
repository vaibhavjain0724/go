package main

import (
	"fmt"
	"math"
)

type Rectangle struct {
	Width  float64
	Height float64
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (rect Rectangle) Perimeter() float64 {
	return 2 * (rect.Height + rect.Width)
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func main() {
	rect := Rectangle{1.0, 1.0}
	fmt.Println(rect.Perimeter())
}
