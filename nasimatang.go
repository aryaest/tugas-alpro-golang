package main

import "fmt"

func main() {
	var beras, air, ricecooker, hasil string
	fmt.Scan(&beras, &air, &ricecooker)

	ricecooker = beras
	ricecooker = ricecooker + air
	hasil = "Nasi matang dari" + ricecooker
	fmt.Println(hasil)
}
