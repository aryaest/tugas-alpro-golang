package main

import (
	"fmt"
	"strings"
)

func main() {
	var input string
	fmt.Scan(&input)

	huruf := strings.ToUpper(input)

	if len(huruf) > 1 || (huruf < "A" || huruf > "Z") {
		fmt.Println("Input tidak valid")
		return
	}

	switch huruf {
	case "A", "I", "U", "E", "O":
		fmt.Println("Huruf Vokal")

	default:
		fmt.Println("Huruf Konsonan")
	}
}
