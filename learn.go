package main

import "fmt"

func main() {
	var i int = 1
	for {
		fmt.Println("Hello")
		i++
		if i > 5 {
			break
		}
	}
}
