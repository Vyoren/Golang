package main

import "fmt"

func main() {
	var n, temp, digit, total, balik int
	fmt.Scan(&n)
	temp = n
	for temp > 0 {
		digit = temp % 10
		temp = temp / 10
		total = total + digit
		balik = balik*10 + digit

	}
	fmt.Println(total, balik)
}
