package main

import "fmt"

func main() {
	var x int
	fmt.Scan(&x)

	for i := 1; i <= x; i++ {
		if x%i == 0 && i%2 != 0 {
			fmt.Print(i, " ")
		}
	}
}
