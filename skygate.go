package main

import "fmt"

func main() {
	var kendaraan string
	var jam, menit, total int
	fmt.Scan(&kendaraan, &jam, &menit)
	total = 0

	if menit > 0 {
		jam = jam + 1
	}

	if jam > 0 {
		jam = jam - 1
		switch kendaraan {
		case "mobil":
			total = (total + 5000) + (jam * 3500)
		case "motor":
			total = (total + 3500) + (jam * 2000)
		}
	}
	fmt.Printf("IDR %d, -", total)

}
