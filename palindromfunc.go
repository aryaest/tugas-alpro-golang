package main

import "fmt"

func cekPalindrom(kata string) bool {
	var i, j int

	i = 0
	j = len(kata) - 1

	for i < j {
		if kata[i] != kata[j] {
			return false
		}
		i = i + 1
		j = j - 1
	}
	return true
}

func main() {
	var n, i int
	var kata string

	fmt.Scan(&n)

	for i = 0; i < n; i++ {
		fmt.Scan(&kata)

		fmt.Println(cekPalindrom(kata))
	}
}
