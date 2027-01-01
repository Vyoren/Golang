package main

import "fmt"

func main() {
	var angka, total int

	for {
		fmt.Scan(&angka)

		if angka == 0 {
			break
		}

		total += angka
	}

	fmt.Println("Total:", total)
}
