package main

import "fmt"

const NMAX int = 1001

type Penduduk struct {
	nama		string
	tahunLahir 	int
	tempatLahir string
}

type tabPenduduk [NMAX]Penduduk

/**
 * I.S. array kosong dan n bilangan bulat
 * F.S. array yang berisi data penduduk dengan banyak data n, yang berasal dari input user
 */
func inputPenduduk(penduduk *tabPenduduk, n int) {
	var i int
	
	for i = 0; i < n; i++ {
		fmt.Scan(&penduduk[i].nama, &penduduk[i].tahunLahir, &penduduk[i].tempatLahir)
	}
}

// sebuah fungsi untuk mendapatkan index penduduk dari tahun lahir
func getIndexPenduduk(penduduk tabPenduduk, n, target int) int {
	var at, mid, left, right int
	var found bool
	
	at = -1
	left = 0
	right = n
	found = false
	
	for (left <= right) && !found {
		mid = left + ((right - left) / 2)
		
		if penduduk[mid].tahunLahir == target {
			found = true
			at = mid
		} else if penduduk[mid].tahunLahir < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
	
	return at
}

func main() {
	var n, foundAt, targetTahunLahir int
	var penduduk tabPenduduk
	
	fmt.Scan(&n)
	inputPenduduk(&penduduk, n)
	fmt.Scan(&targetTahunLahir)
	
	foundAt = getIndexPenduduk(penduduk, n, targetTahunLahir)
	
	if foundAt == -1 {
		fmt.Println("Data Tidak Ditemukan")
	} else {
		fmt.Println(penduduk[foundAt].nama)
		fmt.Println(penduduk[foundAt].tahunLahir)
		fmt.Println(penduduk[foundAt].tempatLahir)
		fmt.Printf("ditemukan di index ke-%d", foundAt)
	}
}