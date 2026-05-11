package main

import "fmt"

func main() {
	nilai := [5]int{80, 90, 75, 85, 95}

	fmt.Println("MENGHITUNG RATA-RATA")
	fmt.Println("Nilai-nilai:", nilai)
	fmt.Println()

	// Hitung total
	total := 0
	for i := 0; i < len(nilai); i++ {
		total = total + nilai[i]
	}

	// Hitung rata-rata
	rataRata := total / len(nilai)

	fmt.Println("Total nilai:", total)
	fmt.Println("Jumlah data:", len(nilai))
	fmt.Println("Rata-rata:", rataRata)
}
