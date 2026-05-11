package main

import "fmt"

func hitungPoin(belanja int) int {
	var poin int

	if belanja < 50000 {
		poin = 0
	} else if belanja >= 50000 && belanja <= 99999 {
		poin = 5
	} else if belanja >= 100000 && belanja <= 199999 {
		poin = 10
	} else {
		poin = 20
	}

	return poin
}

func prosesTransaksi(urutan int, totalPoin int) {
	var belanja, poinBaru int

	fmt.Scan(&belanja)

	if belanja == 0 {
		fmt.Printf("Total Poin: %d\n", totalPoin)
	} else {
		poinBaru = hitungPoin(belanja)

		fmt.Printf("Transaksi %d: Belanja Rp %d, Poin: %d\n", urutan, belanja, poinBaru)

		prosesTransaksi(urutan+1, totalPoin+poinBaru)
	}
}

func main() {
	prosesTransaksi(1, 0)
}
