package main

import "fmt"

func main() {
	var kata string

	fmt.Scan(&kata)

	fmt.Println(isPalindrom(kata))
}

func isPalindrom(s string) bool {
	if len(s) <= 1 {
		return true
	}
	if s[0] != s[len(s)-1] {
		return false
	}
	return isPalindrom(s[1 : len(s)-1])
}