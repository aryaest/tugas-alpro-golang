package main

import "fmt"

func main() {
	var jenisKendaraan string
	var lamaParkir int
	fmt.Scan(&jenisKendaraan, &lamaParkir)

	if jenisKendaraan == "motor" {
		fmt.Println(2000 + (lamaParkir-1)*500)
	} else {
		fmt.Println(3000 + (lamaParkir-1)*500)
	}
}
