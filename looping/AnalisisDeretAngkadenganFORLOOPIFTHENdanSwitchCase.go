package main

import "fmt"

func main() {
	var m int
	fmt.Scan(&m)

	for i := 1; i <= m; i++ {
		if i%15 == 0 {
			fmt.Printf("%d -> Kelipatan 15\n", i)
		} else {
			switch i % 3 {
			case 0:
				fmt.Printf("%d -> Kelipatan 3\n", i)
			case 1:
				fmt.Printf("%d -> Sisa 1\n", i)
			default:
				fmt.Printf("%d -> Sisa 2\n", i)
			}
		}
	}
}
