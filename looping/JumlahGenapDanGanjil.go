package main

import "fmt"

func main() {
	var n, i, ganjil, genap int
	fmt.Scan(&n)
	for i = 1; i <= n; i++ {
		if i%2 == 0 {
			genap = genap + i
		} else if i%2 != 0 {
			ganjil = ganjil + i
		}

	}
	fmt.Println("Genap:", genap, "Ganjil:", ganjil)
}
