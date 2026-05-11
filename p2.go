package main

import "fmt"

func main() {
	var poin, i int
	var lulus bool
	fmt.Scan(&poin)

	i = 1
	for poin < 500 && i < 5 {
		fmt.Scan(&poin)
		i = i + 1
	}
	lulus = poin >= 500 || i == 5 && poin > 0
	fmt.Print(lulus)
}
