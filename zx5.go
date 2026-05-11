package main

import "fmt"

func main() {
	var a, n, i, jumlah int
	fmt.Scan(&n)
	jumlah = 0

	for i = 1; i <= n; i++ {
		fmt.Scan(&a)
		jumlah = jumlah + a
		fmt.Println(jumlah)
	}
}
