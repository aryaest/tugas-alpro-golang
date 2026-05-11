package main

import "fmt"

func luasPersegiPanjang(panjang, lebar int) int {
	return panjang * lebar
}

func main() {
	var p1, l1, p2, l2, p3, l3 int

	fmt.Print("Masukkan P1 dan L1: ")
	fmt.Scan(&p1, &l1)

	fmt.Print("Masukkan P2 dan L2: ")
	fmt.Scan(&p2, &l2)

	fmt.Print("Masukkan P3 dan L3: ")
	fmt.Scan(&p3, &l3)

	// Baru hitung
	fmt.Printf("Luas 1: %d\n", luasPersegiPanjang(p1, l1))
	fmt.Printf("Luas 2: %d\n", luasPersegiPanjang(p2, l2))
	fmt.Printf("Luas 3: %d\n", luasPersegiPanjang(p3, l3))
}
