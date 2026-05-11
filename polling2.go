package main

import "fmt"

func main() {
	var a, b, i int
	var result bool
	fmt.Scan(&a)

	i = 0
	result = false
	fmt.Scan(&b)
	for b != 0 {
		i++

		if b == a {
			fmt.Print(i)
			result = true
			break
		}
		fmt.Scan(&b)
	}
	if result == false {
		fmt.Print("TIDAK ADA")
	}
}
