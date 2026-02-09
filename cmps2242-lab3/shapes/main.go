package main

import "fmt"

func main() {
	rect := Rectangle{Width: 10, Height: 5}
	circ := Circle{Radius: 3}
	tri := Triangle{Base: 6, Height: 4}

	fmt.Printf("Rectangle: W=%.2f H=%.2f | Area=%.2f | Perimeter=%.2f\n",
		rect.Width, rect.Height, rect.Area(), rect.Perimeter())

	fmt.Printf("Circle: R=%.2f | Area=%.2f | Perimeter=%.2f\n",
		circ.Radius, circ.Area(), circ.Perimeter())

	fmt.Printf("Triangle: Base=%.2f Height=%.2f | Area=%.2f | Perimeter=%.2f\n",
		tri.Base, tri.Height, tri.Area(), tri.Perimeter())

	fmt.Println("\nScaling Circle by factor 2...")
	circ.Scale(2)

	fmt.Printf("Circle (scaled): R=%.2f | Area=%.2f | Perimeter=%.2f\n",
		circ.Radius, circ.Area(), circ.Perimeter())
}
