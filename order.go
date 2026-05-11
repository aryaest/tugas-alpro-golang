package main

import "fmt"

func main() {
	var n, i int
	var huruf rune

	fmt.Scan(&n)

	huruf = 'A'

	for i = 1; i <= n; i++ {
		fmt.Printf("%c\n", huruf)
		huruf = huruf + 1
	}
}
