package main

import "fmt"
 
func hitung(a, b, e int, c *int) {
	*c = a + b + e
	fmt.Println("Hasil: ")
}

func main() {
	var bil1, bil2, bil3, hasil int
	fmt.Scan(&bil1, &bil2, &bil3)
	hitung(bil1, bil2, bil3, &hasil)
	fmt.Println(hasil)
}
