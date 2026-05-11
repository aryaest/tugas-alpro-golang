package main

import "fmt"

func main() {
	var n, i, lulus, tidaklulus int
	var nilai float64

	fmt.Scan(&n)
	lulus = 0
	tidaklulus = 0

	for i = 1; i <= n; i++ {
		fmt.Scan(&nilai)

		if nilai >= 60 {
			lulus = lulus + 1
		} else {
			tidaklulus = tidaklulus + 1
		}
	}
	fmt.Printf("Lulus: %d\n", lulus)
	fmt.Printf("Tidak Lulus: %d\n", tidaklulus)
}
