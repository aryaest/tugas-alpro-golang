package main

import "fmt"

func main() {
	var i, n, total int

	fmt.Scan(&n)
	for i = 0; i < 5; i++ {
		total = total + i

		if n%2 == 1 {
			fmt.Println(total)
		}
	}
}
