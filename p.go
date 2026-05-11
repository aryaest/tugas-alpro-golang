package main

import "fmt"

func main() {
	var day int
	fmt.Scan(&day)

	switch day {
	case 1, 3, 5:
		fmt.Println("Odd weekday")
	case 2, 4:
		fmt.Println("Even weekday")
	case 6, 7:
		fmt.Println("Weekend")
	case 0:
		fmt.Println("Invalid day of day number")
	}
}
