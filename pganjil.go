package main

import "fmt"

func main() {
	var i, n, angka, total int

	fmt.Scan(&n)

	total = 0

	for i = 0; i < n; i++ {
		fmt.Scan(&angka)

		if angka%2 != 0 {
			total = total + 1
		}
	}
	fmt.Println(total)
}
