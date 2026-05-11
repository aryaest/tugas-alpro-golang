package main

import "fmt"

func PushUp(n int) {
	if n == 1 {
		fmt.Println("Ayo Semangat!")
	}

	if n == 2 {
		fmt.Println("Terus Berjuang!")
	}

	if n == 3 {
		fmt.Println("Sedikit lagi, luar biasa!")

	} else if n == 0 {
		fmt.Println("Tidak apa, coba lagi!")

	} else if n <= 5 {
		fmt.Println("Hebat!")

	} else {
		fmt.Println("Luar biasa, kamu melampaui batas!")
	}
}

func main() {
	var repetisi int

	fmt.Scan(&repetisi)

	PushUp(repetisi)
}
