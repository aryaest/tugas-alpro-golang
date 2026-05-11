package main

import "fmt"

func main() {
	var kar rune
	var count, count2 int
	fmt.Scanf("%c", &kar)
	count = 0
	count2 = 0
	for kar != '.' {
		if kar == 'A' || kar == 'a' || kar == 'I' || kar == 'i' || kar == 'U' || kar == 'u' || kar == 'E' || kar == 'e' || kar == 'O' || kar == 'o' {
			count = count + 1
		} else if kar >= 65 && kar <= 90 || kar >= 97 && kar <= 122 {
			count2 = count2 + 1
		}
		fmt.Scanf("%c", &kar)
	}
	fmt.Println("Banyaknya huruf vokal :", count)
	fmt.Println("Banyaknya huruf konsonan :", count2)
}
