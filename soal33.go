package main

import "fmt"

func main() {
	var i int
	var stop bool
	var hari string
	var tanggal, bulan, tahun int
	var makshari int
	var tambahhari int

	i = 1
	stop = false

	for !stop {
		fmt.Printf("Passport %d: ", i)
		fmt.Scan(&hari)

		if hari == "Exit" {
			stop = true
		} else {
			fmt.Scan(&tanggal, &bulan, &tahun)

			tambahhari = 2
			switch hari {
			case "Jumat":
				tambahhari = 4
			case "Kamis":
				tambahhari = 4
			}
			tanggal = tanggal + tambahhari

			switch bulan {
			case 1, 3, 5, 7, 8, 10, 12:
				makshari = 31
			case 4, 6, 9, 11:
				makshari = 30
			case 2:
				if (tahun%400) == 0 || (tahun%4) == 0 && (tahun%100) != 0 {
					makshari = 29
				} else {
					makshari = 28
				}
			default:
				makshari = 30
			}

			if tanggal > makshari {
				tanggal = tanggal % makshari
				bulan = bulan + 1
			}

			if bulan > 12 {
				bulan = bulan % 12
				tahun = tahun + 1
			}

			fmt.Println("passport bisa diambil pada tanggal", tanggal, "bulan", bulan, "tahun", tahun)
			i = i + 1
		}
	}
}
