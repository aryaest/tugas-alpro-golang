package main

import "fmt"

func CalculateSquare(n *int) {
	*n = (*n) * (*n)
}

func main() {
	var num int

	num = 5

	CalculateSquare(&num)

	fmt.Println(num)
}
