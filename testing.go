package main

import "fmt"

func main() {
	a := false
	b := true

	// Ekspresi ini akan bernilai true karena 'a' adalah true
	if a || b {
		fmt.Println("Setidaknya salah satu bernilai true")
	}

	c := false
	d := false

	// Ekspresi ini akan bernilai false karena 'c' dan 'd' keduanya false
	if c || d {
		fmt.Println("Ini tidak akan dicetak")
	}

}
