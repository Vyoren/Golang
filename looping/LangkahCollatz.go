package main

import "fmt"

func main() {
	var n, langkah int
	fmt.Scan(&n)
	langkah = 0
	for n != 1 {
		if n%2 == 0 {
			n = n / 2
		} else if n%2 != 0 {
			n = n*3 + 1

		}
		langkah++
	}
	fmt.Println(langkah)
}
