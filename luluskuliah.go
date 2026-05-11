package main

import "fmt"

func main() {
	var n, i, lulus, tidakLulus int
	var nilai float64

	fmt.Scan(&n)
	lulus = 0
	tidakLulus = 0

	for i = 1; i <= n; i++ {
		fmt.Scan(&nilai)

		if nilai >= 60 {
			lulus = lulus + 1
		} else {
			tidakLulus = tidakLulus + 1
		}
	}

	fmt.Printf("Lulus: %d\n", lulus)
	fmt.Printf("Tidak Lulus: %d\n", tidakLulus)
}
 