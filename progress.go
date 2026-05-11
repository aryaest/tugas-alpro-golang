package main

import "fmt"

func main() {
	var runDistance float64
	var gymDuration, pagesRead int
	var totalScore int

	runDistance = 5
	gymDuration = 90
	pagesRead = 20

	fmt.Println("DAILY DISCIPLINE EVALUATION")
	fmt.Printf("Run Distance : %.2f km\n", runDistance)
	fmt.Printf("Gym Session  : %d minutes\n", gymDuration)
	fmt.Printf("Reading      : %d pages\n\n", pagesRead)

	fmt.Println("Checking Progress")

	if runDistance >= 5.0 {
		fmt.Println("[+] Run target achieved! (+35 pts)")
		totalScore = totalScore + 35
	} else {
		fmt.Println("[-] Need more miles. (+10 pts)")
		totalScore = totalScore + 10
	}

	if gymDuration >= 60 {
		fmt.Println("[+] Great workout intensity! (+40 pts)")
		totalScore = totalScore + 40
	} else {
		fmt.Println("[-] Quick workout. (+15 pts)")
		totalScore = totalScore + 15
	}

	if pagesRead >= 15 {
		fmt.Println("[+] Mind feed completed! (+25 pts)")
		totalScore = totalScore + 25
	} else {
		fmt.Println("[-] Read more books. (+10 pts)")
		totalScore = totalScore + 10
	}

	fmt.Printf("FINAL DISCIPLINE SCORE: %d / 100\n", totalScore)

	if totalScore == 100 {
		fmt.Println("STATUS: FLAWLESS. 1% Better Every Day!")
	} else if totalScore >= 75 {
		fmt.Println("STATUS: SOLID. Keep the momentum going.")
	} else {
		fmt.Println("STATUS: LACKING. Discipline equals freedom, do better tomorrow.")
	}
}

