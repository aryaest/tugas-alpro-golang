package main

import "fmt"

func main() {
	var a, b, c, result int
	fmt.Scan(&a, &b, &c)
	switch {
	case c == 1:
		result = a + b
	case c == 2:
		result = a - b
	case c == 3:
		result = a * b
	case c == 4:
		if b == 0 {
			fmt.Println("Tidak terdefinisi")
		} else {
			result = a / b
		}
	case c == 5:
		if b == 0 {
			fmt.Println("Tidak terdefinisi")
		} else {
			result = a % b
		}
	case c == 6:
		if b == 0 {
			fmt.Println("Tidak terdefinisi")
		} else {
			result = a / b
		}
	}
	fmt.Println(result)
}
