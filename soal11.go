package main

import "fmt"

func main() {
	var i int
	var member byte
	var diskon int
	var total int
	var hargaitem int

	fmt.Scanf("%d %c", &i, &member)

	diskon = 0
	hargaitem = 10000

	switch member {
	case 'A':
		if i < 5 {
			diskon = 10
		} else if i <= 10 {
			diskon = 20
		} else {
			diskon = 30
		}
	case 'B':
		if i < 5 {
			diskon = 5
		} else if i <= 10 {
			diskon = 10
		} else {
			diskon = 15
		}
	case 'C':
		if i < 5 {
			diskon = 0
		} else if i <= 10 {
			diskon = 5
		} else {
			diskon = 10
		}
	default:
		if i > 10 {
			diskon = 5
		}
	}

	total = i * hargaitem
	total = total - (total * diskon / 100)

	fmt.Println("Rp", total)
}
