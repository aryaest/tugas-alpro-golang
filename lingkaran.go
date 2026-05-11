package main

import (
	"fmt"
)

func main() {
	var r float64
	var luasLingkaran, kelilingLingkaran float64
	const phi float64 = 3.14
	fmt.Print("Masukkan nilai jari-jari (r): ")
	fmt.Scan(&r)
	luasLingkaran = phi * r * r
	kelilingLingkaran = 2 * phi * r

	fmt.Printf("Luas Lingkaran: %.2f\n", luasLingkaran)
	fmt.Printf("Keliling Lingkaran: %.2f\n", kelilingLingkaran)
}
