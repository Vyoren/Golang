package main

import "fmt"

func main() {
	var angka, digit, total int
	fmt.Scan(&angka)
	for angka > 0 {
		digit = angka % 10
		angka = angka / 10
		total = total + digit
		fmt.Print(digit, " ")
	}
	fmt.Println()
	fmt.Println(total)
}
