package main

import "fmt"

func ifelse(n int) {
	if n == 12345 {
		fmt.Println(54321)
	}
}

func main() {
	var input int

	fmt.Scan(&input)

	ifelse(input)
}
