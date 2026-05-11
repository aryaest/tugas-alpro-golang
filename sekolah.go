package main

import "fmt"

const NMAX int = 1001
type tabMurid [NMAX]string

/**
 * I.S. array kosong dan n bilangan bulat
 * F.S. arrays berisi nama siswa dengan banyak data n, dari inputan user
 */
func inputNamaMurid(murid *tabMurid, n int) {
	var i int
	
	for i = 0; i < n; i++ {
		fmt.Scan(&murid[i])
	}
}

// sebuah fungsi untuk mencari nama dengan mengembalikan index
func getIndexMurid(murid tabMurid, n int, target string) int {
	var at, mid, left, right int
	var found bool
	
	at = -1
	left = 0
	right = n
	found = false
	
	for (left <= right) && !found {
		mid = left + ((right - left) / 2)
		
		if murid[mid] == target {
			at = mid + 1
			found = true
		} else if murid[mid] < target {
			left = mid + 1
		} else {
			right = mid - 1
		}
	}
		
	return at
}

func main() {
	var n, foundAt int
	var murid tabMurid
	var target string
	
	fmt.Scan(&n)
	inputNamaMurid(&murid, n)
	fmt.Scan(&target)
	
	foundAt = getIndexMurid(murid, n, target)
	
	if foundAt == -1 {
		fmt.Println("Murid tidak terdaftar")
	} else {
		fmt.Printf("Murid terdaftar dan berada di urutan absen ke-%d\n", foundAt)
	}
}