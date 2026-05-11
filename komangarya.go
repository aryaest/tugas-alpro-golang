package main

import (
	"bufio"
	"fmt"
	"os"
)

func main() {
	var kata string
	var i int
	var scanner *bufio.Scanner

	fmt.Print("Masukan nama Lengkap: ")
	scanner = bufio.NewScanner(os.Stdin)
	
	scanner.Scan()
	
	kata = scanner.Text()

	fmt.Println("--- Hasil Konversi ---")

	for i = 0; i < len(kata); i++ {
		var karakter = kata[i]

		if karakter >= 'A' && karakter <= 'Z' {
			karakter = karakter + 32

		} else if karakter >= 'a' && karakter <= 'z' {
			karakter = karakter - 32
		}

		fmt.Printf("%c", karakter)
	}
	fmt.Println()
}
