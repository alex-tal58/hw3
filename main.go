package main

import "fmt"

func main() {
	var grid, space int
	fmt.Println("Введите высоту доски:")
	fmt.Scan(&grid)
	fmt.Println("Введите ширину доски:")
	fmt.Scan(&space)

	for g := 0; g < grid; g++ {
		for s := 0; s < space; s++ {
			if (g+s)%2 == 0 {
				fmt.Print("#")
			} else {
				fmt.Print(" ")
			}
		}
		fmt.Println()
	}
}
