package main

import "fmt"

func CalculateSquare(n int) int {
	return n * n * 2
}

func main() {
	var num int

	num = 5
	
	fmt.Println(CalculateSquare(num))

}
