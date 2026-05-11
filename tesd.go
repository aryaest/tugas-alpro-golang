package main

import "fmt"

func main() {
	var n, i, luas int
	var panjang, lebar int

	fmt.Scan(&n)
	fmt.Scan(&panjang, &lebar)

	for i = 1; i < n; i++ {
		luas = panjang * lebar
		fmt.Println(luas)
	}

	if luas > 100 {
		fmt.Println("Valid")
	} else if luas < 100 {
		fmt.Println("Tidak Valid")
	}

}
