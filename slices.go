package main

import "fmt"

func main() {
	var dataAngka []int
	dataAngka = []int{1, 2, 3, 4, 5, 6}

	fmt.Printf("Isi data: %v\n", dataAngka)
	fmt.Printf("Panjang (len): %d\n", len(dataAngka))
	fmt.Printf("Kapasitas (cap): %d\n", cap(dataAngka))

	dataAngka = append(dataAngka, 20, 21)
	fmt.Printf("Isi data: %v\n", dataAngka)
	fmt.Printf("Panjang (len): %d\n", len(dataAngka))
	fmt.Printf("Kapasitas (cap): %d\n", cap(dataAngka))
}
