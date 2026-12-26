package main

import "fmt"

func main() {
	var n int

	fmt.Scan(&n)

	for {
		fmt.Println(n)
		n--

		if n == 0 {
			break
		}
	}

	fmt.Println("Selesai!")
}
