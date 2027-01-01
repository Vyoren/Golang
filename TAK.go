package main

import "fmt"

func main() {
	var TAK float64
	if _, err := fmt.Scan(&TAK); err != nil {
		return
	}

	if TAK < 0 || TAK > 4 {
		fmt.Println("Invalid")
		return
	}

	if TAK < 2.00 {
		fmt.Println("Poor")
	} else if TAK <= 2.75 {
		fmt.Println("Fair")
	} else if TAK <= 3.00 {
		fmt.Println("Sastifactory")
	} else if TAK <= 3.50 {
		fmt.Println("Very Good")
	} else {
		fmt.Println("Excellent")
	}
}
