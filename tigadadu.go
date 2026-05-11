package main

import "fmt"

func main() {
	var d1, d2, d3 int
	var jumlahdadu, totalganjil int

	totalganjil = 0

	for {
		fmt.Scan(&d1, &d2, &d3)

		if d1%2 != 0 {
			totalganjil = totalganjil + 1
		}

		if d2%2 != 0 {
			totalganjil = totalganjil + 1
		}

		if d3%2 != 0 {
			totalganjil = totalganjil + 1
		}

		jumlahdadu = d1 + d2 + d3

		if jumlahdadu > 15 {
			break
		}
	}

	fmt.Println(totalganjil)
}
