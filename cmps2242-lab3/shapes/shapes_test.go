package main

import (
	"math"
	"testing"
)

func almostEqual(a, b, tol float64) bool {
	return math.Abs(a-b) <= tol
}

func TestRectangleArea(t *testing.T) {
	r := Rectangle{Width: 10, Height: 5}
	if !almostEqual(r.Area(), 50, 1e-9) {
		t.Errorf("Rectangle.Area() got %v, want %v", r.Area(), 50)
	}
}

func TestRectanglePerimeter(t *testing.T) {
	r := Rectangle{Width: 10, Height: 5}
	if !almostEqual(r.Perimeter(), 30, 1e-9) {
		t.Errorf("Rectangle.Perimeter() got %v, want %v", r.Perimeter(), 30)
	}
}

func TestRectangleScale(t *testing.T) {
	r := Rectangle{Width: 10, Height: 5}
	r.Scale(2)
	if !almostEqual(r.Width, 20, 1e-9) || !almostEqual(r.Height, 10, 1e-9) {
		t.Errorf("Rectangle.Scale() got W=%v H=%v, want W=20 H=10", r.Width, r.Height)
	}
}

func TestCircleArea(t *testing.T) {
	c := Circle{Radius: 3}
	want := math.Pi * 9
	if !almostEqual(c.Area(), want, 1e-9) {
		t.Errorf("Circle.Area() got %v, want %v", c.Area(), want)
	}
}

func TestCirclePerimeter(t *testing.T) {
	c := Circle{Radius: 3}
	want := 2 * math.Pi * 3
	if !almostEqual(c.Perimeter(), want, 1e-9) {
		t.Errorf("Circle.Perimeter() got %v, want %v", c.Perimeter(), want)
	}
}

func TestCircleScale(t *testing.T) {
	c := Circle{Radius: 3}
	c.Scale(2)
	if !almostEqual(c.Radius, 6, 1e-9) {
		t.Errorf("Circle.Scale() got %v, want %v", c.Radius, 6)
	}
}

func TestTriangleArea(t *testing.T) {
	tr := Triangle{Base: 6, Height: 4}
	if !almostEqual(tr.Area(), 12, 1e-9) {
		t.Errorf("Triangle.Area() got %v, want %v", tr.Area(), 12)
	}
}

func TestTrianglePerimeter(t *testing.T) {
	tr := Triangle{Base: 6}
	if !almostEqual(tr.Perimeter(), 18, 1e-9) {
		t.Errorf("Triangle.Perimeter() got %v, want %v", tr.Perimeter(), 18)
	}
}

func TestTriangleScale(t *testing.T) {
	tr := Triangle{Base: 6, Height: 4}
	tr.Scale(2)
	if !almostEqual(tr.Base, 12, 1e-9) || !almostEqual(tr.Height, 8, 1e-9) {
		t.Errorf("Triangle.Scale() got Base=%v Height=%v, want Base=12 Height=8", tr.Base, tr.Height)
	}
}
