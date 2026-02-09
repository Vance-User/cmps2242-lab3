package main

import "math"

// Rectangle with Width and Height
type Rectangle struct {
	Width  float64
	Height float64
}

// Area returns width * height
func (r Rectangle) Area() float64 {
	return r.Width * r.Height
}

// Perimeter returns 2*(width+height)
func (r Rectangle) Perimeter() float64 {
	return 2 * (r.Width + r.Height)
}

// Scale modifies rectangle dimensions (pointer receiver)
func (r *Rectangle) Scale(factor float64) {
	r.Width *= factor
	r.Height *= factor
}

// Circle with Radius
type Circle struct {
	Radius float64
}

// Area returns π * r^2
func (c Circle) Area() float64 {
	return math.Pi * c.Radius * c.Radius
}

// Perimeter returns 2πr
func (c Circle) Perimeter() float64 {
	return 2 * math.Pi * c.Radius
}

// Scale modifies circle radius (pointer receiver)
func (c *Circle) Scale(factor float64) {
	c.Radius *= factor
}

// Triangle with Base and Height
type Triangle struct {
	Base   float64
	Height float64
}

// Area returns 1/2 * base * height
func (t Triangle) Area() float64 {
	return 0.5 * t.Base * t.Height
}

// Perimeter assumes equilateral: 3 * base
func (t Triangle) Perimeter() float64 {
	return 3 * t.Base
}

// Scale modifies triangle dimensions (pointer receiver)
func (t *Triangle) Scale(factor float64) {
	t.Base *= factor
	t.Height *= factor
}
