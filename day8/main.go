package main

import (
	"fmt"
	"math"
)

type Shape interface {
	Area() float64
	Name() string
}

type Rectangle struct {
	Width  float64
	Height float64
}

func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

func (r Rectangle) Name() string {
	return "Прямоугольник"
}

type Circle struct {
	Radius float64
}

func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

func (c Circle) Name() string {
	return "Круг"
}

func main() {
	shapes := []Shape{Rectangle{Width: 10, Height: 5}, Circle{Radius: 7}}

	for _, v := range shapes {
		fmt.Printf("%s, площадь: %.2f\n", v.Name(), v.Area())
	}
}
