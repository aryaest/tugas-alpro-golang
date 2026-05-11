package main

import "fmt"

func main() {
	var panjang, lebar, luas int

	fmt.Scan(&panjang, &lebar)
	luas = luasPersegiPanjang(panjang, lebar)
	fmt.Println(luas)
}

func luasPersegiPanjang(p, l int) int {
	return p * l
}
